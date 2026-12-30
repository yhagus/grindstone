package service

import (
	"context"

	v1 "grindstone/api/public/v1"
	"grindstone/internal/biz"
)

// PublicViewService serves published boards and other saved views to readers without an account.
type PublicViewService struct {
	v1.UnimplementedPublicViewServiceServer
	Views biz.PublicViewUsecase
}

func (s *PublicViewService) ReadPublicView(ctx context.Context, in *v1.ReadPublicViewRequest) (*v1.ReadPublicViewResponse, error) {
	view, err := s.Views.View(ctx, in.Token, in.Group, in.GetCursor())
	if err != nil {
		return nil, err
	}
	out := &v1.ReadPublicViewResponse{Name: view.Name, Layout: string(view.Layout), GroupBy: view.GroupBy, Total: int32(view.Total), Items: publicItems(view.Items),
		NextCursor: optional(view.Cursor), Options: &v1.ReadPublicViewResponse_Options{Scale: optional(string(view.Scale)), ColumnWidths: map[string]int32{}}}
	for key, width := range view.ColumnWidths {
		out.Options.ColumnWidths[key] = int32(width)
	}
	for _, c := range view.Columns {
		column := &v1.ReadPublicViewResponse_Column{Key: c.Key, Kind: string(c.Kind)}
		if c.Custom != nil {
			column.Name, column.Currency = &c.Custom.Name, optional(c.Custom.Config.Currency)
			column.IsPercentage = c.Custom.Type == biz.PercentageField
		}
		out.Columns = append(out.Columns, column)
	}
	for _, g := range view.Groups {
		group := &v1.ReadPublicViewResponse_Group{Value: g.Value, Count: int32(g.Count), Items: publicItems(g.Items), NextCursor: optional(g.Cursor)}
		if g.Choice != nil {
			group.Choice = publicChoice(*g.Choice)
		}
		out.Groups = append(out.Groups, group)
	}
	return out, nil
}

func publicItems(items []biz.PublicItem) []*v1.ReadPublicViewResponse_Item {
	views := make([]*v1.ReadPublicViewResponse_Item, len(items))
	for n, i := range items {
		views[n] = &v1.ReadPublicViewResponse_Item{Title: i.Title, Values: map[string]*v1.ReadPublicViewResponse_Value{}}
		for key, value := range i.Values {
			view := &v1.ReadPublicViewResponse_Value{Text: optional(value.Text), Flag: value.Flag}
			for _, c := range value.Choices {
				view.Choices = append(view.Choices, publicChoice(c))
			}
			views[n].Values[key] = view
		}
	}
	return views
}

func publicChoice(c biz.PublicChoice) *v1.ReadPublicViewResponse_Choice {
	return &v1.ReadPublicViewResponse_Choice{Name: c.Name, Color: optional(c.Color), Effect: optional(string(c.Effect))}
}
