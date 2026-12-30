package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

type SearchService struct {
	v1.UnimplementedSearchServiceServer
	Repo biz.SearchRepo
}

func (s *SearchService) SearchWorkspace(ctx context.Context, in *v1.SearchWorkspaceRequest) (*v1.SearchWorkspaceResponse, error) {
	found, total, err := biz.Search(ctx, s.Repo, CurrentActor(ctx), in.WorkspaceId, in.Query, in.RecentIds)
	if err != nil {
		return nil, err
	}
	out := &v1.SearchWorkspaceResponse{Total: int32(total)}
	for _, r := range found {
		out.Results = append(out.Results, &v1.SearchResult{Id: r.ID, Kind: r.Kind, Title: r.Title, Key: r.Key, Snippet: r.Snippet, ProjectId: r.ProjectID, ItemId: r.ItemID, PageId: r.PageID,
			FolderId: r.FolderID, ListId: r.ListID, InMyWork: r.InMyWork, MemberPosition: r.MemberPosition})
	}
	return out, nil
}
