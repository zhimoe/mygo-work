// Package checkpoint persists the git snapshots taken before each task.
package checkpoint

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const limit = 20

// Checkpoint points at a snapshot commit kept by a git ref.
type Checkpoint struct {
	ID     string `json:"id"`
	SHA    string `json:"sha"`
	Ref    string `json:"ref"`
	At     int64  `json:"at"`
	Prompt string `json:"prompt,omitempty"`
}

// Token is a stable, ref-safe identifier for a session in a directory.
func Token(directory, session string) string {
	sum := sha256.Sum256([]byte(directory + "\x00" + session))
	return hex.EncodeToString(sum[:6])
}

type Store struct {
	mu      sync.Mutex
	writeMu sync.Mutex
	path    string
	entries map[string][]Checkpoint
}

func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "checkpoints.json"), entries: make(map[string][]Checkpoint)}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.entries); err != nil {
		return nil, err
	}
	return s, nil
}

// List returns checkpoints newest first.
func (s *Store) List(directory, session string) []Checkpoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := slices.Clone(s.entries[key(directory, session)])
	slices.Reverse(items)
	return items
}

func (s *Store) Get(directory, session, id string) (Checkpoint, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.entries[key(directory, session)] {
		if item.ID == id {
			return item, true
		}
	}
	return Checkpoint{}, false
}

// Delete removes a session's checkpoints and returns them so their refs can
// be deleted too.
func (s *Store) Delete(directory, session string) ([]Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(directory, session)
	items := slices.Clone(s.entries[k])
	if len(items) == 0 {
		return nil, nil
	}
	delete(s.entries, k)
	return items, s.saveLocked()
}

// Add stores a checkpoint and returns the ones that fell out of the retention
// window, oldest first. Their refs should be deleted.
func (s *Store) Add(directory, session string, cp Checkpoint) ([]Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(directory, session)
	items := append(s.entries[k], cp)
	var pruned []Checkpoint
	if len(items) > limit {
		pruned = slices.Clone(items[:len(items)-limit])
		items = items[len(items)-limit:]
	}
	s.entries[k] = items
	return pruned, s.saveLocked()
}

func key(directory, session string) string {
	return Token(directory, session)
}

func (s *Store) saveLocked() error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	f, err := os.CreateTemp(filepath.Dir(s.path), ".checkpoints-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := errors.Join(json.MarshalWrite(f, s.entries), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path)
}
