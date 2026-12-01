package opencode

import (
	"context"
	"strings"

	"mygo-work/internal/agent"
	"mygo-work/internal/search"
)

const searchHitLimit = 100

// Search finds sessions whose title or latest messages match query.
func (p *Process) Search(ctx context.Context, dir string, archived bool, query string) ([]agent.SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	sessions, err := p.Sessions(ctx, dir, archived, "")
	if err != nil {
		return nil, err
	}
	lower := strings.ToLower(query)
	hits := make([]agent.SearchHit, 0, 8)
	for _, session := range sessions {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		history, err := p.History(ctx, session.ID, "")
		if err != nil {
			continue
		}
		snippet, matched := historySnippet(history, query)
		if !matched && !strings.Contains(strings.ToLower(session.Title), lower) {
			continue
		}
		hits = append(hits, agent.SearchHit{Session: session, Snippet: snippet})
		if len(hits) >= searchHitLimit {
			break
		}
	}
	return hits, nil
}

func historySnippet(history agent.History, query string) (string, bool) {
	for _, message := range history.Messages {
		for _, part := range message.Parts {
			if part.Kind != "text" || part.Text == "" {
				continue
			}
			if snippet, ok := search.Snippet(part.Text, query); ok {
				return snippet, true
			}
		}
	}
	return "", false
}
