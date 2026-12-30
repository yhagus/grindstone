package biz

import (
	"context"
	"strings"
)

// SearchResult identifies a destination and only the text that the viewer may read.
type SearchResult struct {
	ID, Kind, Title, Key, Snippet, ProjectID, ItemID, PageID, FolderID, ListID string
	InMyWork                                                                   bool
	MemberPosition                                                             int32
}

// WorkspaceSearch uses the same visibility rules for a query and for recent results.
type WorkspaceSearch struct {
	Query, Identifier string
	Number            int
	RecentIDs         []string
}

// SearchRepo reads matching destinations and the total on one snapshot of the caller's access.
type SearchRepo interface {
	SearchWorkspace(context.Context, Actor, string, WorkspaceSearch) ([]SearchResult, int, error)
}

func Search(ctx context.Context, repo SearchRepo, actor Actor, workspaceID, query string, recent []string) ([]SearchResult, int, error) {
	search := WorkspaceSearch{Query: strings.TrimSpace(query)}
	if search.Query == "" {
		search.RecentIDs = recent
	} else {
		search.Identifier, search.Number, _ = parseItemKey(search.Query)
	}
	return repo.SearchWorkspace(ctx, actor, workspaceID, search)
}
