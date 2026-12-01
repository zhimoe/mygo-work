package pi

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json/v2"
	"os"
	"slices"
	"strings"

	"mygo-work/internal/agent"
	"mygo-work/internal/search"
)

const searchHitLimit = 100

// Search scans the session files of this workspace. It does not start an
// engine process for every session.
func (r *Runtime) Search(_ context.Context, directory string, archived bool, query string) ([]agent.SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	r.mu.Lock()
	entries := make([]sessionRecord, 0, len(r.sessions))
	for _, entry := range r.sessions {
		if entry.Session.Directory == directory && entry.Session.Archived == archived {
			entries = append(entries, entry)
		}
	}
	r.mu.Unlock()
	slices.SortFunc(entries, func(a, b sessionRecord) int {
		return cmp.Compare(b.Session.Updated, a.Session.Updated)
	})
	lower := strings.ToLower(query)
	hits := make([]agent.SearchHit, 0, 8)
	for _, entry := range entries {
		snippet, matched := searchSessionFile(r.path(entry), query)
		if !matched && !strings.Contains(strings.ToLower(entry.Session.Title), lower) {
			continue
		}
		hits = append(hits, agent.SearchHit{Session: entry.Session, Snippet: snippet})
		if len(hits) >= searchHitLimit {
			break
		}
	}
	return hits, nil
}

func searchSessionFile(path, query string) (string, bool) {
	if path == "" {
		return "", false
	}
	file, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), 32<<20)
	for scanner.Scan() {
		var message wireMessage
		if json.Unmarshal(scanner.Bytes(), &message) != nil {
			continue
		}
		if message.Role != "user" && message.Role != "assistant" {
			continue
		}
		for _, part := range message.parts() {
			if part.Type != "text" || part.Text == "" {
				continue
			}
			if snippet, ok := search.Snippet(part.Text, query); ok {
				return snippet, true
			}
		}
	}
	return "", false
}
