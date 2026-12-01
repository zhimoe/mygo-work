package main

import (
	"context"

	"mygo-work/internal/agent"
	"mygo-work/internal/git"
)

// SearchSessions searches session titles and the latest messages.
func (d *Desktop) SearchSessions(ctx context.Context, dir, query string, archived bool) ([]agent.SearchHit, error) {
	runtime, err := d.runtime(dir)
	if err != nil {
		return nil, err
	}
	return runtime.Search(ctx, dir, archived, query)
}

// ListFiles lists workspace files for @ mentions.
func (d *Desktop) ListFiles(ctx context.Context, dir string) ([]string, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return nil, err
	}
	return git.ListFiles(ctx, dir)
}
