package resourcefixture

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/encoding/protojson"

	"grindstone/internal/biz"
	"grindstone/internal/service"
)

// WritePage replaces the content of the page if the caller may edit it.
func (s *Service) WritePage(ctx context.Context, in *WritePageRequest) (*WritePageResponse, error) {
	encoded, err := protojson.Marshal(in.Content)
	if err != nil {
		return nil, err
	}
	var content biz.PageNode
	if err := json.Unmarshal(encoded, &content); err != nil {
		return nil, err
	}
	actor := service.CurrentActor(ctx)
	var saved biz.PageContent
	err = s.Store.WithPageContentTransaction(ctx, func(w biz.PageContentWriter) error {
		workspace, err := biz.LockForChange(ctx, w, actor, in.WorkspaceId)
		if err != nil {
			return err
		}
		page, _, err := biz.RequirePage(ctx, w, actor, workspace.ID, in.Id, biz.EditPage)
		if err != nil {
			return err
		}
		saved, err = s.Contents.Write(ctx, w, page, content)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &WritePageResponse{Revision: int32(saved.Revision)}, nil
}
