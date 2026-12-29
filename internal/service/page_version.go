package service

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// PageVersionService serves the versions of pages.
type PageVersionService struct {
	v1.UnimplementedPageVersionServiceServer
	Versions biz.PageVersionUsecase
}

func (s *PageVersionService) ListPageVersions(ctx context.Context, in *v1.ListPageVersionsRequest) (*v1.ListPageVersionsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	found, total, err := s.Versions.Versions(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPageVersionsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, v := range found {
		out.Items = append(out.Items, pageVersionView(v))
	}
	return out, nil
}

func (s *PageVersionService) CreatePageVersion(ctx context.Context, in *v1.CreatePageVersionRequest) (*v1.PageVersionView, error) {
	return pageVersionReply(s.Versions.Name(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.Name))
}

func (s *PageVersionService) GetPageVersion(ctx context.Context, in *v1.GetPageVersionRequest) (*v1.PageVersionContentView, error) {
	found, err := s.Versions.Version(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.VersionId)
	if err != nil {
		return nil, err
	}
	node, err := pageNodeView(found.Content)
	if err != nil {
		return nil, err
	}
	return &v1.PageVersionContentView{Version: pageVersionView(found.Version), Content: node, Text: found.Content.PlainText(), References: pageReferences(found.References)}, nil
}

func (s *PageVersionService) UpdatePageVersion(ctx context.Context, in *v1.UpdatePageVersionRequest) (*v1.PageVersionView, error) {
	return pageVersionReply(s.Versions.Rename(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.VersionId, in.GetName()))
}

func (s *PageVersionService) DeletePageVersion(ctx context.Context, in *v1.DeletePageVersionRequest) (*v1.DeletePageVersionResponse, error) {
	if err := s.Versions.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.VersionId); err != nil {
		return nil, err
	}
	return &v1.DeletePageVersionResponse{}, nil
}

func (s *PageVersionService) RestorePageVersion(ctx context.Context, in *v1.RestorePageVersionRequest) (*v1.PageVersionView, error) {
	var from *int64
	if in.Revision != nil {
		from = new(int64(*in.Revision))
	}
	return pageVersionReply(s.Versions.Restore(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.VersionId, from))
}

func (s *PageVersionService) ComparePageVersions(ctx context.Context, in *v1.ComparePageVersionsRequest) (*v1.PageComparison, error) {
	found, err := s.Versions.Compare(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.From, in.GetTo())
	if err != nil {
		return nil, err
	}
	blocks, err := blockChangeViews(found.Blocks)
	if err != nil {
		return nil, err
	}
	out := &v1.PageComparison{From: pageVersionView(found.From), ToRevision: int32(found.Revision), Blocks: blocks, Simplified: found.Simplified, References: pageReferences(found.References)}
	if found.To != nil {
		out.To = pageVersionView(*found.To)
	}
	return out, nil
}

func (s *PageVersionService) GetPageVersionSettings(ctx context.Context, in *v1.GetPageVersionSettingsRequest) (*v1.PageVersionSettings, error) {
	days, err := s.Versions.Retention(ctx, Current(ctx).Profile.ID, in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return &v1.PageVersionSettings{RetentionDays: int32(days)}, nil
}

func (s *PageVersionService) UpdatePageVersionSettings(ctx context.Context, in *v1.UpdatePageVersionSettingsRequest) (*v1.PageVersionSettings, error) {
	if err := s.Versions.SetRetention(ctx, CurrentActor(ctx), in.WorkspaceId, int(in.GetRetentionDays())); err != nil {
		return nil, err
	}
	return &v1.PageVersionSettings{RetentionDays: in.GetRetentionDays()}, nil
}

func pageVersionReply(v biz.PageVersion, err error) (*v1.PageVersionView, error) {
	if err != nil {
		return nil, err
	}
	return pageVersionView(v), nil
}

func pageVersionView(v biz.PageVersion) *v1.PageVersionView {
	out := &v1.PageVersionView{Id: v.ID, Revision: int32(v.Revision), Kind: string(v.Kind()), Name: optional(v.Name),
		CreatedAt: timestamppb.New(v.CreatedAt), ExpiresAt: optionalTime(v.ExpiresAt)}
	for _, a := range v.Authors {
		out.Authors = append(out.Authors, &v1.PageVersionView_Author{Id: a.ID, Name: a.Name})
	}
	if v.RestoredFrom != nil {
		out.RestoredFrom = &v1.PageVersionView_RestoredVersion{Id: optional(v.RestoredFrom.ID), CreatedAt: timestamppb.New(v.RestoredFrom.CreatedAt)}
	}
	return out
}

func blockChangeViews(changes []biz.PageBlockChange) ([]*v1.PageBlockChange, error) {
	views := make([]*v1.PageBlockChange, len(changes))
	for i, c := range changes {
		node, former, err := changedNodeViews(c.Node, c.Former)
		if err != nil {
			return nil, err
		}
		children, err := blockChangeViews(c.Children)
		if err != nil {
			return nil, err
		}
		views[i] = &v1.PageBlockChange{Change: string(c.Kind), Node: node, Former: former, Children: children}
		for _, t := range c.Text {
			node, former, err := changedNodeViews(t.Node, t.Former)
			if err != nil {
				return nil, err
			}
			views[i].Text = append(views[i].Text, &v1.PageTextChange{Change: string(t.Kind), Node: node, Former: former})
		}
	}
	return views, nil
}

// changedNodeViews returns the node and what it was before, which is nil when former is.
func changedNodeViews(n biz.PageNode, former *biz.PageNode) (now, before *structpb.Struct, err error) {
	if now, err = pageNodeView(n); err != nil || former == nil {
		return now, nil, err
	}
	before, err = pageNodeView(*former)
	return now, before, err
}
