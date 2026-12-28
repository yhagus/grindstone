package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ModuleService serves the modules of projects.
type ModuleService struct {
	v1.UnimplementedModuleServiceServer
	Modules biz.ModuleUsecase
}

func (s *ModuleService) ListModules(ctx context.Context, in *v1.ListModulesRequest) (*v1.Modules, error) {
	found, err := s.Modules.Modules(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.GetArchived())
	if err != nil {
		return nil, err
	}
	out := &v1.Modules{}
	for _, m := range found {
		out.Items = append(out.Items, moduleView(m))
	}
	return out, nil
}

func (s *ModuleService) CreateModule(ctx context.Context, in *v1.CreateModuleRequest) (*v1.ModuleView, error) {
	n := biz.NewModule{Name: in.Name, Description: in.GetDescription(), LeadID: in.LeadId, MemberIDs: in.MemberIds.GetValues(),
		Status: biz.ModuleStatus(in.GetStatus()), StartDate: in.GetStartDate(), DueDate: in.GetDueDate()}
	if in.Links != nil {
		n.Links = *moduleLinks(in.Links)
	}
	return moduleReply(s.Modules.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, n))
}

func (s *ModuleService) GetModule(ctx context.Context, in *v1.GetModuleRequest) (*v1.ModuleView, error) {
	return moduleReply(s.Modules.Module(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId))
}

func (s *ModuleService) UpdateModule(ctx context.Context, in *v1.UpdateModuleRequest) (*v1.ModuleView, error) {
	return moduleReply(s.Modules.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, biz.ModulePatch{From: in.UpdatedAt.AsTime(),
		Name: in.Name, Description: in.Description, LeadID: in.LeadId, MemberIDs: listOf(in.MemberIds), Status: (*biz.ModuleStatus)(in.Status),
		StartDate: in.StartDate, DueDate: in.DueDate, Links: moduleLinks(in.Links)}))
}

func (s *ModuleService) DeleteModule(ctx context.Context, in *v1.DeleteModuleRequest) (*v1.DeleteModuleResponse, error) {
	if err := s.Modules.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId); err != nil {
		return nil, err
	}
	return &v1.DeleteModuleResponse{}, nil
}

func (s *ModuleService) ArchiveModule(ctx context.Context, in *v1.ArchiveModuleRequest) (*v1.ModuleView, error) {
	return moduleReply(s.Modules.Archive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, in.UpdatedAt.AsTime()))
}

func (s *ModuleService) UnarchiveModule(ctx context.Context, in *v1.UnarchiveModuleRequest) (*v1.ModuleView, error) {
	return moduleReply(s.Modules.Unarchive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, in.UpdatedAt.AsTime()))
}

func (s *ModuleService) ListModuleItems(ctx context.Context, in *v1.ListModuleItemsRequest) (*v1.ListModuleItemsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Modules.Items(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	return &v1.ListModuleItemsResponse{Items: listedWorkItems(items), Page: page, Limit: limit, Total: int32(total)}, nil
}

func (s *ModuleService) AddModuleItems(ctx context.Context, in *v1.AddModuleItemsRequest) (*v1.ModuleView, error) {
	return moduleReply(s.Modules.AddItems(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, in.ItemIds))
}

func (s *ModuleService) RemoveModuleItem(ctx context.Context, in *v1.RemoveModuleItemRequest) (*v1.RemoveModuleItemResponse, error) {
	if err := s.Modules.RemoveItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.ModuleId, in.ItemId); err != nil {
		return nil, err
	}
	return &v1.RemoveModuleItemResponse{}, nil
}

// moduleLinks returns nil for links that the request leaves out.
func moduleLinks(in *v1.ModuleLinks) *[]biz.ModuleLink {
	if in == nil {
		return nil
	}
	links := make([]biz.ModuleLink, len(in.Values))
	for i, l := range in.Values {
		links[i] = biz.ModuleLink{Title: l.Title, URL: l.Url}
	}
	return &links
}

func moduleReply(m biz.ReachedModule, err error) (*v1.ModuleView, error) {
	if err != nil {
		return nil, err
	}
	return moduleView(m), nil
}

func moduleView(m biz.ReachedModule) *v1.ModuleView {
	view := &v1.ModuleView{Id: m.ID, Name: m.Name, Status: string(m.Status), StartDate: m.StartDate, DueDate: m.DueDate, IsLimited: m.Limited,
		Progress: itemProgressView(m.Progress), CreatedAt: timestamppb.New(m.CreatedAt), UpdatedAt: timestamppb.New(m.UpdatedAt)}
	if m.Lead.ID != "" {
		view.Lead = &v1.WorkItemView_Person{Id: m.Lead.ID, Name: m.Lead.Name}
	}
	if m.ArchivedAt != nil {
		view.ArchivedAt = timestamppb.New(*m.ArchivedAt)
	}
	if m.Limited {
		return view
	}
	view.Description, view.Members, view.Links = &m.Description, &v1.ModuleView_Members{}, &v1.ModuleView_Links{}
	for _, member := range m.Members {
		view.Members.Values = append(view.Members.Values, &v1.WorkItemView_Person{Id: member.ID, Name: member.Name})
	}
	for _, l := range m.Links {
		view.Links.Values = append(view.Links.Values, &v1.ModuleLink{Title: l.Title, Url: l.URL})
	}
	return view
}
