package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// TreeService serves the folders and lists of projects.
type TreeService struct {
	v1.UnimplementedTreeServiceServer
	Tree biz.TreeUsecase
}

func (s *TreeService) GetTree(ctx context.Context, in *v1.GetTreeRequest) (*v1.Tree, error) {
	tree, err := s.Tree.Tree(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.Tree{}
	for _, p := range tree.Projects {
		out.Projects = append(out.Projects, treeProject(p))
	}
	for _, n := range tree.Nodes {
		out.Nodes = append(out.Nodes, treeNode(n))
	}
	for _, p := range tree.Pages {
		out.Pages = append(out.Pages, treePage(p))
	}
	return out, nil
}

func (s *TreeService) ListProjectLists(ctx context.Context, in *v1.ListProjectListsRequest) (*v1.ListProjectListsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Tree.Lists(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListProjectListsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, n := range items {
		out.Items = append(out.Items, nodeView(n))
	}
	return out, nil
}

func (s *TreeService) CreateFolder(ctx context.Context, in *v1.CreateFolderRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId,
		biz.NewNode{Kind: biz.FolderNode, Name: in.Name, Icon: in.GetIcon(), ParentID: in.GetParentId()}))
}

func (s *TreeService) CreateList(ctx context.Context, in *v1.CreateListRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId,
		biz.NewNode{Kind: biz.ListNode, Name: in.Name, Icon: in.GetIcon(), ParentID: in.GetParentId(), WorkflowID: in.GetWorkflowId()}))
}

func (s *TreeService) GetFolder(ctx context.Context, in *v1.GetFolderRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Node(ctx, CurrentActor(ctx), in.WorkspaceId, biz.FolderNode, in.FolderId))
}

func (s *TreeService) GetList(ctx context.Context, in *v1.GetListRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Node(ctx, CurrentActor(ctx), in.WorkspaceId, biz.ListNode, in.ListId))
}

func (s *TreeService) GetListWorkflow(ctx context.Context, in *v1.GetListWorkflowRequest) (*v1.ListWorkflowView, error) {
	effective, err := s.Tree.Workflow(ctx, CurrentActor(ctx), in.WorkspaceId, in.ListId)
	if err != nil {
		return nil, err
	}
	return listWorkflowView(effective), nil
}

func (s *TreeService) GetListWorkflowImpact(ctx context.Context, in *v1.GetListWorkflowImpactRequest) (*v1.WorkflowImpact, error) {
	return impactReply(s.Tree.WorkflowImpact(ctx, CurrentActor(ctx), in.WorkspaceId, in.ListId, in.GetWorkflowId()))
}

func (s *TreeService) UpdateFolder(ctx context.Context, in *v1.UpdateFolderRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Update(ctx, CurrentActor(ctx), in.WorkspaceId, biz.FolderNode, in.FolderId,
		biz.NodePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Icon: in.Icon}))
}

func (s *TreeService) UpdateList(ctx context.Context, in *v1.UpdateListRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Update(ctx, CurrentActor(ctx), in.WorkspaceId, biz.ListNode, in.ListId,
		biz.NodePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Icon: in.Icon, WorkflowID: in.WorkflowId,
			WorkflowSwitch: workflowSwitch(in.ImpactRevision, in.StatusReplacements)}))
}

func (s *TreeService) MoveFolder(ctx context.Context, in *v1.MoveFolderRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Move(ctx, CurrentActor(ctx), in.WorkspaceId, biz.FolderNode, in.FolderId,
		biz.NodePlace{From: in.UpdatedAt.AsTime(), ParentID: in.GetParentId(), BeforeID: in.GetBeforeId()}))
}

func (s *TreeService) MoveList(ctx context.Context, in *v1.MoveListRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Move(ctx, CurrentActor(ctx), in.WorkspaceId, biz.ListNode, in.ListId,
		biz.NodePlace{From: in.UpdatedAt.AsTime(), ParentID: in.GetParentId(), BeforeID: in.GetBeforeId()}))
}

func (s *TreeService) RestrictFolder(ctx context.Context, in *v1.RestrictFolderRequest) (*v1.NodeView, error) {
	return nodeReply(s.Tree.Restrict(ctx, CurrentActor(ctx), in.WorkspaceId, in.FolderId,
		biz.FolderRestriction{From: in.UpdatedAt.AsTime(), Restricted: in.GetRestricted()}))
}

func nodeReply(n biz.ReachedNode, err error) (*v1.NodeView, error) {
	if err != nil {
		return nil, err
	}
	return nodeView(n), nil
}

func nodeView(n biz.ReachedNode) *v1.NodeView {
	out := &v1.NodeView{Id: n.ID, Kind: string(n.Kind), ProjectId: n.ProjectID, ParentId: n.ParentID, Name: n.Name, Icon: n.Icon,
		Permissions: n.Permissions, CreatedAt: timestamppb.New(n.CreatedAt), UpdatedAt: timestamppb.New(n.UpdatedAt)}
	if n.Kind == biz.FolderNode {
		out.Restricted = &n.Restricted
	} else {
		out.WorkflowId = &n.WorkflowID
	}
	for _, a := range n.Ancestors {
		ancestor := &v1.NodeView_Ancestor{Id: a.ID, Kind: string(a.Kind), PathOnly: a.PathOnly}
		if !a.PathOnly {
			ancestor.Name = &a.Name
			if a.Kind == biz.ProjectScope {
				ancestor.Identifier = &a.Identifier
			}
		}
		out.Ancestors = append(out.Ancestors, ancestor)
	}
	return out
}

func treeProject(p biz.TreeProject) *v1.Tree_Project {
	if p.PathOnly && !p.Limited {
		return &v1.Tree_Project{Id: p.ID, PathOnly: true}
	}
	visibility := p.Visibility()
	out := &v1.Tree_Project{Id: p.ID, PathOnly: p.PathOnly, Name: &p.Name, Identifier: &p.Identifier, Icon: &p.Icon, Visibility: &visibility, UpdatedAt: timestamppb.New(p.UpdatedAt),
		Permissions: p.Permissions, Features: featureViews(p.ReachedProject)}
	if !p.Limited {
		out.ListCount = new(int32(p.Lists))
	}
	if p.ArchivedAt != nil {
		out.ArchivedAt = timestamppb.New(*p.ArchivedAt)
	}
	return out
}

func treeNode(n biz.TreeNode) *v1.Tree_Node {
	out := &v1.Tree_Node{Id: n.ID, Kind: string(n.Kind), ProjectId: n.ProjectID, ParentId: n.ParentID, PathOnly: n.PathOnly}
	if n.PathOnly {
		return out
	}
	out.Name, out.Icon, out.UpdatedAt, out.Permissions = &n.Name, &n.Icon, timestamppb.New(n.UpdatedAt), n.Permissions
	if n.Kind == biz.FolderNode {
		count := int32(n.Lists)
		out.Restricted, out.ListCount = &n.Restricted, &count
	} else {
		out.WorkflowId = &n.WorkflowID
	}
	return out
}

func treePage(p biz.TreePage) *v1.Tree_Page {
	inside := p.Place()
	out := &v1.Tree_Page{Id: p.ID, ProjectId: p.ProjectID, ParentKind: string(inside.Kind), ParentId: inside.ID, PathOnly: p.PathOnly}
	if p.PathOnly {
		return out
	}
	visibility := string(p.Visibility)
	out.Title, out.Icon, out.Visibility, out.UpdatedAt, out.Permissions = &p.Title, &p.Icon, &visibility, timestamppb.New(p.UpdatedAt), p.Rights
	return out
}
