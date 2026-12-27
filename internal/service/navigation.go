package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// NavigationService serves the caller's own navigation of a workspace.
type NavigationService struct {
	v1.UnimplementedNavigationServiceServer
	Navigations biz.NavigationUsecase
}

func (s *NavigationService) GetNavigation(ctx context.Context, in *v1.GetNavigationRequest) (*v1.Navigation, error) {
	n, err := s.Navigations.Navigation(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return navigation(n), nil
}

func (s *NavigationService) UpdateNavigation(ctx context.Context, in *v1.UpdateNavigationRequest) (*v1.Navigation, error) {
	patch := biz.NavigationPatch{Collapsed: in.Collapsed, CollapsedGroups: names(in.CollapsedGroups),
		HiddenSections: names(in.HiddenSections), SectionOrder: names(in.SectionOrder)}
	if in.SidebarWidth != nil {
		width := int(*in.SidebarWidth)
		patch.SidebarWidth = &width
	}
	if in.Favorites != nil {
		favorites := []biz.Favorite{}
		for _, f := range in.Favorites.Values {
			favorites = append(favorites, biz.Favorite{Type: biz.FavoriteType(f.Type), ID: f.Id})
		}
		patch.Favorites = &favorites
	}
	if in.ExpandedBranches != nil {
		patch.ExpandedBranches = &in.ExpandedBranches.Values
	}
	n, err := s.Navigations.Update(ctx, CurrentActor(ctx), in.WorkspaceId, patch)
	if err != nil {
		return nil, err
	}
	return navigation(n), nil
}

// names returns the list to store, nil when the request leaves it as it is.
func names(in *v1.NavigationNames) *[]string {
	if in == nil {
		return nil
	}
	list := append([]string{}, in.Values...)
	return &list
}

func navigation(n biz.WorkspaceNavigation) *v1.Navigation {
	out := &v1.Navigation{SidebarWidth: int32(n.SidebarWidth), Collapsed: n.Collapsed,
		CollapsedGroups: n.CollapsedGroups, HiddenSections: n.HiddenSections, SectionOrder: n.SectionOrder, ExpandedBranches: n.ExpandedBranches}
	for _, f := range n.Favorites {
		out.Favorites = append(out.Favorites, &v1.Favorite{Type: string(f.Type), Id: f.ID})
	}
	return out
}
