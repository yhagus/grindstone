package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// AutomationService serves the automation rules of a workspace.
type AutomationService struct {
	v1.UnimplementedAutomationServiceServer
	Rules biz.AutomationUsecase
}

// defaultMatches is how many work items a preview returns without a limit.
const defaultMatches = 20

func (s *AutomationService) ListAutomationRules(ctx context.Context, in *v1.ListAutomationRulesRequest) (*v1.ListAutomationRulesResponse, error) {
	rules, err := s.Rules.Rules(ctx, CurrentActor(ctx), in.WorkspaceId, automationPlace(in))
	if err != nil {
		return nil, err
	}
	out := &v1.ListAutomationRulesResponse{}
	for _, r := range rules {
		out.Items = append(out.Items, automationRuleView(r))
	}
	return out, nil
}

func (s *AutomationService) CreateAutomationRule(ctx context.Context, in *v1.CreateAutomationRuleRequest) (*v1.AutomationRule, error) {
	return automationRuleReply(s.Rules.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.NewRule{Place: automationPlace(in), Name: in.Name, Enabled: in.GetEnabled(),
		Definition: ruleDefinition(in.Definition), Grants: workspaceGrants(in.Grants), Exclusions: automationBranches(in.Exclusions)}))
}

func (s *AutomationService) GetAutomationRule(ctx context.Context, in *v1.GetAutomationRuleRequest) (*v1.AutomationRule, error) {
	return automationRuleReply(s.Rules.Rule(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId))
}

func (s *AutomationService) UpdateAutomationRule(ctx context.Context, in *v1.UpdateAutomationRuleRequest) (*v1.AutomationRule, error) {
	patch := biz.RulePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Enabled: in.Enabled}
	if in.Definition != nil {
		patch.Definition = new(ruleDefinition(in.Definition))
	}
	if in.Grants != nil {
		patch.Grants = new(workspaceGrants(in.Grants))
	}
	return automationRuleReply(s.Rules.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId, patch))
}

func (s *AutomationService) DeleteAutomationRule(ctx context.Context, in *v1.DeleteAutomationRuleRequest) (*v1.DeleteAutomationRuleResponse, error) {
	if err := s.Rules.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId); err != nil {
		return nil, err
	}
	return &v1.DeleteAutomationRuleResponse{}, nil
}

func (s *AutomationService) ExcludeFromAutomationRule(ctx context.Context, in *v1.ExcludeFromAutomationRuleRequest) (*v1.AutomationRule, error) {
	return automationRuleReply(s.Rules.Exclude(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId, automationPlace(in), true))
}

func (s *AutomationService) IncludeInAutomationRule(ctx context.Context, in *v1.IncludeInAutomationRuleRequest) (*v1.AutomationRule, error) {
	return automationRuleReply(s.Rules.Exclude(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId, automationPlace(in), false))
}

func (s *AutomationService) PreviewAutomationRule(ctx context.Context, in *v1.PreviewAutomationRuleRequest) (*v1.AutomationMatches, error) {
	draft := biz.RuleDraft{Place: automationPlace(in), TimeZone: in.TimeZone, Grants: workspaceGrants(in.Grants), Exclusions: automationBranches(in.Exclusions)}
	if in.Filter != nil {
		draft.Filter = new(workItemExpression(in.Filter))
	}
	return automationMatchesReply(s.Rules.PreviewDraft(ctx, CurrentActor(ctx), in.WorkspaceId, draft, matchLimit(in.Limit)))
}

func (s *AutomationService) ListAutomationMatches(ctx context.Context, in *v1.ListAutomationMatchesRequest) (*v1.AutomationMatches, error) {
	return automationMatchesReply(s.Rules.PreviewRule(ctx, CurrentActor(ctx), in.WorkspaceId, in.RuleId, matchLimit(in.Limit)))
}

func (s *AutomationService) PreviewAutomationEvent(ctx context.Context, in *v1.PreviewAutomationEventRequest) (*v1.PreviewAutomationEventResponse, error) {
	event := biz.RuleEvent{Kind: biz.TriggerKind(in.Event.Kind), FromStatusID: in.Event.GetFromStatusId(), ToStatusID: in.Event.GetToStatusId(), Field: in.Event.GetField()}
	foreseen, err := s.Rules.PreviewEvent(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, event)
	if err != nil {
		return nil, err
	}
	out := &v1.PreviewAutomationEventResponse{}
	for _, r := range foreseen {
		out.Items = append(out.Items, &v1.PreviewAutomationEventResponse_Outcome{Rule: automationRuleView(r.ReachedRule), Outcome: string(r.Outcome)})
	}
	return out, nil
}

func matchLimit(limit *int32) int {
	if limit == nil {
		return defaultMatches
	}
	return int(*limit)
}

// automationPlace returns the place that a message names.
func automationPlace(in interface {
	GetProjectId() string
	GetFolderId() string
	GetListId() string
}) biz.ViewPlace {
	return biz.ViewPlace{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId()}
}

func automationBranches(in []*v1.AutomationBranch) []biz.ViewPlace {
	branches := make([]biz.ViewPlace, len(in))
	for i, b := range in {
		branches[i] = automationPlace(b)
	}
	return branches
}

func ruleDefinition(in *v1.AutomationDefinition) biz.RuleDefinition {
	t := in.Trigger
	out := biz.RuleDefinition{TimeZone: in.TimeZone,
		Trigger: biz.RuleTrigger{Kind: biz.TriggerKind(t.Kind), FromStatusID: t.GetFromStatusId(), ToStatusID: t.GetToStatusId(), Field: t.GetField()}}
	if in.Filter != nil {
		out.Filter = new(workItemExpression(in.Filter))
	}
	for _, a := range in.Actions {
		action := biz.RuleAction{Kind: biz.ActionKind(a.Kind), UserIDs: a.UserIds, Text: a.GetText()}
		if a.Days != nil {
			action.Days = new(int(*a.Days))
		}
		out.Actions = append(out.Actions, action)
	}
	return out
}

func ruleDefinitionView(d biz.RuleDefinition) *v1.AutomationDefinition {
	out := &v1.AutomationDefinition{TimeZone: d.TimeZone}
	if d.Trigger.Kind != "" {
		out.Trigger = &v1.AutomationEvent{Kind: string(d.Trigger.Kind), FromStatusId: optional(d.Trigger.FromStatusID), ToStatusId: optional(d.Trigger.ToStatusID), Field: optional(d.Trigger.Field)}
	}
	if d.Filter != nil {
		out.Filter = workItemExpressionView(*d.Filter)
	}
	for _, a := range d.Actions {
		action := &v1.AutomationAction{Kind: string(a.Kind), UserIds: a.UserIDs, Text: optional(a.Text)}
		if a.Days != nil {
			action.Days = new(int32(*a.Days))
		}
		out.Actions = append(out.Actions, action)
	}
	return out
}

func automationRuleReply(r biz.ReachedRule, err error) (*v1.AutomationRule, error) {
	if err != nil {
		return nil, err
	}
	return automationRuleView(r), nil
}

func automationPlaceView(p biz.RulePlace) *v1.AutomationRule_Place {
	return &v1.AutomationRule_Place{Kind: string(p.Kind), Id: optional(p.ID), Name: optional(p.Name)}
}

func automationRuleView(r biz.ReachedRule) *v1.AutomationRule {
	out := &v1.AutomationRule{Id: r.ID, IsHidden: r.Hidden, Name: r.Name, Place: automationPlaceView(r.Place), Enabled: r.Enabled, IsExcluded: r.Excluded}
	if r.Hidden {
		return out
	}
	out.Definition, out.HiddenExclusions, out.CanEdit, out.UpdatedAt = ruleDefinitionView(r.Definition), int32(r.HiddenExclusions), r.Editable, timestamppb.New(r.UpdatedAt)
	out.Withheld, out.Problems = queryParts(r.Withheld), problemPositions(r.Problems)
	for _, g := range r.Grants {
		out.Grants = append(out.Grants, &v1.WorkspaceGrant{Permission: g.Permission, Condition: string(g.Condition), Target: g.Target})
	}
	for _, e := range r.Exclusions {
		out.Exclusions = append(out.Exclusions, automationPlaceView(e))
	}
	return out
}

func queryParts(parts []biz.QueryPart) []string {
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = string(p)
	}
	return names
}

func problemPositions(problems biz.RefusedQuery) []string {
	positions := make([]string, len(problems))
	for i, p := range problems {
		positions[i] = p.Position()
	}
	return positions
}

func automationMatchesReply(m biz.RuleMatches, err error) (*v1.AutomationMatches, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.AutomationMatches{Total: int32(m.Total), Withheld: queryParts(m.Withheld), Problems: problemPositions(m.Problems)}
	for _, i := range m.Items {
		out.Items = append(out.Items, &v1.AutomationMatches_Item{Id: i.ID, Key: i.Key, Title: i.Title})
	}
	return out, nil
}
