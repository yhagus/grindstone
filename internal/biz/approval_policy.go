package biz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
)

// ApprovalPolicy is the approval that a transition requires.
type ApprovalPolicy struct {
	// Steps are those of every request for the transition. Whoever asks cannot choose others.
	Steps []ApprovalStep
	// Material are the fields whose change ends an approval.
	Material []MaterialField
}

// MaterialField is a field of a work item that counts for an approval.
type MaterialField struct {
	// Kind is RequiredField for one of materialFields and RequiredCustomField for a CustomField.
	Kind RequirementKind
	Key  string
	// Name is that of a custom field when the policy was stored, and empty for any other.
	Name string
	// Hidden is as in Requirement.
	Hidden bool
}

// materialFields are the standard fields that can be material: those that a form for the work item
// edits. Its cycles, modules, parent, relationships and files have operations of their own, in which
// other work items or places decide, and a review is not about them.
var materialFields = []string{titleField, DescriptionField, TypeItemField, PriorityItemField, EstimateField, LabelsField, AssigneesField, PrimaryField, StartDateField, DueDateField, ReviewLinkItemField}

// approval returns the policy of t, or nil when it requires no approval.
func (t Transition) approval() *ApprovalPolicy {
	i := slices.IndexFunc(t.Requirements, func(r Requirement) bool { return r.Kind == RequiredApproval })
	if i < 0 {
		return nil
	}
	return t.Requirements[i].Approval
}

// approvalDigest returns what tells the policy of t from any other, also from the same one of another
// transition. It is empty for a transition that requires no approval. Names do not count, nor does the
// order of reviewers and fields.
func (t Transition) approvalDigest() (string, error) {
	p := t.approval()
	if p == nil {
		return "", nil
	}
	type step struct {
		Threshold    int
		Users, Roles []string
	}
	steps, material := make([]step, len(p.Steps)), make([]string, len(p.Material))
	for i, s := range p.Steps {
		steps[i] = step{s.Threshold, canonicalIDs(referenceIDs(s.Reviewers)), canonicalIDs(referenceIDs(s.Roles))}
	}
	for i, f := range p.Material {
		material[i] = f.Key
	}
	slices.Sort(material)
	return digestOf([]any{t.ID, steps, material})
}

func digestOf(value any) (string, error) {
	document, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(document)
	return hex.EncodeToString(sum[:]), nil
}

// materialValue returns what i has in the field with key as it counts for a review: references by
// their IDs, so that another name of a label or a person is no change of the work item.
func (i WorkItem) materialValue(key string) any {
	if n := slices.IndexFunc(itemFieldValues, func(f itemFieldValue) bool { return f.key == key }); n >= 0 {
		switch value := itemFieldValues[n].value(i).(type) {
		case NamedReference:
			return value.ID
		case []NamedReference:
			return canonicalIDs(referenceIDs(value))
		default:
			return value
		}
	}
	v, _ := i.customValue(key)
	if ids, several := v.Value.([]string); several {
		return canonicalIDs(ids)
	}
	return v.Value
}

// materialDigests returns a digest of what i has in each of the fields with keys. They stand for the
// values, which nobody can read from them in a place that says nothing about who may view a field.
func (i WorkItem) materialDigests(keys []string) (map[string]string, error) {
	digests := map[string]string{}
	for _, key := range keys {
		// The work item and the key make equal values of other work items and fields differ.
		digest, err := digestOf([]any{i.ID, key, i.materialValue(key)})
		if err != nil {
			return nil, err
		}
		digests[key] = digest
	}
	return digests, nil
}

func (p ApprovalPolicy) materialKeys() []string {
	keys := make([]string, len(p.Material))
	for i, f := range p.Material {
		keys[i] = f.Key
	}
	return keys
}

// changedMaterial returns the keys of the material fields in which i differs from what the reviewers of s
// saw, in their order.
func (s ApprovalSubmission) changedMaterial(i WorkItem) ([]string, error) {
	var keys, changed []string
	for key := range s.Material {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	now, err := i.materialDigests(keys)
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		if now[key] != s.Material[key] {
			changed = append(changed, key)
		}
	}
	return changed, nil
}

// validate returns a RefusedQuery with everything that is wrong with p whatever the workspace has.
func (p ApprovalPolicy) validate() error {
	var refused RefusedQuery
	if len(p.Steps) == 0 {
		refused = append(refused, QueryProblem{ApprovalPart, string(ApprovalStepsPart), StepsMissing})
	}
	for i, f := range p.Material {
		fits := f.Kind == RequiredCustomField && fieldTarget.MatchString(f.Key) || f.Kind == RequiredField && slices.Contains(materialFields, f.Key)
		if !fits {
			refused = append(refused, materialProblem(i))
		}
	}
	if len(refused) > 0 {
		return refused
	}
	return nil
}

func materialProblem(position int) QueryProblem {
	return QueryProblem{ApprovalPart, below("materialFields", below(strconv.Itoa(position), "key")), UnknownMaterialField}
}

// policyReader reads what a policy can name.
type policyReader interface {
	// StaffMembers is as in staffReader.
	StaffMembers(ctx context.Context, workspaceID, query string) ([]Member, error)
	// AllWorkspaceRoles is as in transitionGrantReader.
	AllWorkspaceRoles(ctx context.Context, workspaceID string) ([]WorkspaceRole, error)
}

// defined returns p with the names of its custom fields, which are among fields. It returns a RefusedQuery
// for a field, a person with an enabled Staff identity and a role that the workspace does not have, and for
// a step with fewer people than approvals. Who holds a role is not asked: that differs from place to
// place and from day to day.
func (p ApprovalPolicy) defined(ctx context.Context, r policyReader, workspaceID string, fields []CustomField) (*ApprovalPolicy, error) {
	people, err := r.StaffMembers(ctx, workspaceID, "")
	if err != nil {
		return nil, err
	}
	roles, err := r.AllWorkspaceRoles(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	var refused RefusedQuery
	p.Material = slices.Clone(p.Material)
	for i, f := range p.Material {
		if f.Kind != RequiredCustomField {
			continue
		}
		n := slices.IndexFunc(fields, func(c CustomField) bool { return c.Key == f.Key })
		if n < 0 {
			refused = append(refused, materialProblem(i))
			continue
		}
		p.Material[i].Name = fields[n].Name
	}
	for i, step := range p.Steps {
		refuse := func(member string, failure Failure) {
			refused = append(refused, QueryProblem{ApprovalPart, below(string(ApprovalStepsPart), below(strconv.Itoa(i), member)), failure})
		}
		for n, reviewer := range step.Reviewers {
			if !slices.ContainsFunc(people, func(m Member) bool { return m.UserID == reviewer.ID }) {
				refuse(below("userIds", strconv.Itoa(n)), PolicyReviewerIneligible)
			}
		}
		for n, role := range step.Roles {
			if !slices.ContainsFunc(roles, func(r WorkspaceRole) bool { return r.ID == role.ID }) {
				refuse(below("roleIds", strconv.Itoa(n)), PolicyRoleUnknown)
			}
		}
		if len(step.Roles) == 0 && len(step.Reviewers) < step.Threshold {
			refuse("threshold", ThresholdOutOfReach)
		}
	}
	if len(refused) > 0 {
		return nil, refused
	}
	return &p, nil
}

// details describes p for the audit trail.
func (p ApprovalPolicy) details() map[string]any {
	steps := make([]map[string]any, len(p.Steps))
	for i, s := range p.Steps {
		steps[i] = map[string]any{"threshold": s.Threshold, "user_ids": append([]string{}, referenceIDs(s.Reviewers)...), "role_ids": append([]string{}, referenceIDs(s.Roles)...)}
	}
	return map[string]any{"steps": steps, "material_fields": p.materialKeys()}
}

// ApprovalStanding says how far a work item meets the approval that a transition requires.
type ApprovalStanding string

const (
	// ApprovalMissing is also that of an approval that a transition used up, and of a withdrawn request.
	ApprovalMissing  ApprovalStanding = "missing"
	ApprovalPending  ApprovalStanding = "pending"
	ApprovalRefused  ApprovalStanding = "rejected"
	ApprovalOutdated ApprovalStanding = "invalidated"
	ApprovalMet      ApprovalStanding = "met"
)

// approvalStanding judges the approval that t requires for i, which can be the state that a change is
// about to store. It returns the request that meets the requirement, if one does. Nothing else decides
// whether an approval is valid.
func approvalStanding(ctx context.Context, r approvalReader, t Transition, i WorkItem) (ApprovalStanding, *ApprovalRequest, error) {
	policy, err := t.approvalDigest()
	if err != nil {
		return "", nil, err
	}
	requests, err := r.TransitionApprovals(ctx, i, t, policy)
	if err != nil {
		return "", nil, err
	}
	standing, at := ApprovalMissing, time.Time{}
	pending := false
	for n, request := range requests {
		latest, found := request.Latest, ApprovalMissing
		switch latest.State {
		case SubmissionPending:
			pending = pending || latest.Policy == policy
			found = ApprovalOutdated
		case SubmissionApproved:
			if latest.UsedAt != nil {
				break
			}
			changed, err := latest.changedMaterial(i)
			if err != nil {
				return "", nil, err
			}
			if latest.Policy == policy && len(changed) == 0 {
				return ApprovalMet, &requests[n], nil
			}
			found = ApprovalOutdated
		case SubmissionRejected:
			found = ApprovalRefused
		case SubmissionInvalidated:
			found = ApprovalOutdated
		}
		if latest.SubmittedAt.After(at) {
			standing, at = found, latest.SubmittedAt
		}
	}
	if pending {
		standing = ApprovalPending
	}
	return standing, nil, nil
}

// InvalidationReason says why a submission is SubmissionInvalidated.
type InvalidationReason string

const (
	// MaterialChange is a change of a material field, by whatever operation.
	MaterialChange InvalidationReason = "material_change"
	// PolicyChange is another ApprovalPolicy of the transition, or its first or last one.
	PolicyChange InvalidationReason = "policy_change"
	// TransitionGone is about a transition that the work item can take no more: it was deleted, or the list of
	// the work item has another workflow.
	TransitionGone InvalidationReason = "transition_gone"
)

// ApprovalInvalidation is what ended a submission besides its reviewers.
type ApprovalInvalidation struct {
	Reason InvalidationReason
	// Fields are the keys of the changed fields for a MaterialChange.
	Fields []string
}

// StandingQuery chooses requests whose latest submission is pending, or approved for the policy of its
// transition and not used up. Members that are nil or empty choose all.
type StandingQuery struct {
	ItemIDs     []string
	ProjectID   string
	Transitions []Transition
	// Fields are keys of which one has to be material to the submission.
	Fields []string
}

// approvalKeeper ends approvals that hold no longer. Call its methods with the workspace locked.
type approvalKeeper interface {
	activityWriter
	OutboxWriter
	// StandingApprovals returns the requests that q chooses in the workspace, also those about work items in
	// the Trash. Their latest submissions lack the steps and decisions, and Current is not set.
	StandingApprovals(ctx context.Context, workspaceID string, q StandingQuery) ([]ApprovalRequest, error)
	// CloseApprovals stores how the latest submission of each of requests ended, which was pending or
	// approved.
	CloseApprovals(ctx context.Context, requests ...ApprovalRequest) error
	// DetailedWorkItems is as in movedItemReader.
	DetailedWorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
}

// reviewApprovals ends the approvals that a change of material fields made invalid, in the transaction of
// the change. q chooses those that it can concern. Every operation that writes a field of a work item
// or brings one back from the Trash has to come here, which it does through recordActivities unless the
// history does not tell the change.
func reviewApprovals(ctx context.Context, w approvalKeeper, outbox *Outbox, workspaceID string, actor Actor, q StandingQuery) error {
	standing, err := w.StandingApprovals(ctx, workspaceID, q)
	if err != nil {
		return err
	}
	standing = slices.DeleteFunc(standing, func(r ApprovalRequest) bool { return r.Latest.Policy == "" })
	if len(standing) == 0 {
		return nil
	}
	var changed []string
	for _, r := range standing {
		changed = append(changed, r.ItemID)
	}
	// One in the Trash is not among them. TrashUsecase.Restore brings it here.
	items, err := w.DetailedWorkItems(ctx, workspaceID, canonicalIDs(changed))
	if err != nil {
		return err
	}
	byID := map[string]WorkItem{}
	for _, i := range items {
		byID[i.ID] = i
	}
	var ended []ApprovalRequest
	for _, r := range standing {
		i, found := byID[r.ItemID]
		if !found {
			continue
		}
		fields, err := r.Latest.changedMaterial(i)
		if err != nil {
			return err
		}
		if len(fields) > 0 {
			r.Latest.Invalidation = &ApprovalInvalidation{MaterialChange, fields}
			ended = append(ended, r)
		}
	}
	return endApprovals(ctx, w, outbox, workspaceID, actor, ended)
}

// ReferenceKeeper ends approvals after something that custom fields refer to is gone.
type ReferenceKeeper interface {
	approvalKeeper
	customFieldReader
}

// reviewReferences is reviewApprovals after the database took something out of work items by itself. The
// types are those of the custom fields that can have referred to it, and keys the standard fields.
func reviewReferences(ctx context.Context, w ReferenceKeeper, outbox *Outbox, workspaceID string, actor Actor, types []FieldType, keys ...string) error {
	fields, err := w.CustomFields(ctx, workspaceID)
	if err != nil {
		return err
	}
	for _, f := range fields {
		if slices.Contains(types, f.Type) {
			keys = append(keys, f.Key)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	return reviewApprovals(ctx, w, outbox, workspaceID, actor, StandingQuery{Fields: keys})
}

// reviewPeople is reviewReferences after somebody ceased to be a member.
func reviewPeople(ctx context.Context, w ReferenceKeeper, outbox *Outbox, workspaceID string, actor Actor) error {
	return reviewReferences(ctx, w, outbox, workspaceID, actor, []FieldType{UserField, UsersField}, AssigneesField, PrimaryField)
}

// dropApprovals ends the requests that q chooses, for the reason, except those with the policy whose digest
// is kept.
func dropApprovals(ctx context.Context, w approvalKeeper, outbox *Outbox, workspaceID string, actor Actor, q StandingQuery, reason InvalidationReason, kept *string) error {
	standing, err := w.StandingApprovals(ctx, workspaceID, q)
	if err != nil {
		return err
	}
	if kept != nil {
		standing = slices.DeleteFunc(standing, func(r ApprovalRequest) bool { return r.Latest.Policy == *kept })
	}
	for i := range standing {
		standing[i].Latest.Invalidation = &ApprovalInvalidation{Reason: reason}
	}
	return endApprovals(ctx, w, outbox, workspaceID, actor, standing)
}

// endApprovals stores that the latest submissions of requests are invalid, tells the histories of their work
// items and announces it to the reviewers.
func endApprovals(ctx context.Context, w approvalKeeper, outbox *Outbox, workspaceID string, actor Actor, requests []ApprovalRequest) error {
	if len(requests) == 0 {
		return nil
	}
	at := time.Now().UTC().Truncate(time.Microsecond)
	activities, recorded := make([]WorkItemActivity, len(requests)), make([]RecordedActivity, len(requests))
	messages := make([]OutboxMessage, len(requests))
	for n := range requests {
		r := &requests[n]
		if r.Latest.Invalidation == nil {
			return errors.New("an approval ends without a reason")
		}
		r.Latest.close(SubmissionInvalidated, at)
		a, err := newItemActivity(ApprovalInvalidated, WorkItem{ID: r.ItemID, WorkspaceID: workspaceID}, actor, nil)
		if err != nil {
			return err
		}
		activities[n], recorded[n] = a, RecordedActivity{a.ID, a.ItemID}
		payload, err := json.Marshal(ApprovalEvent{WorkspaceID: workspaceID, ItemID: r.ItemID, RequestID: r.ID, Submission: r.Latest.Number, ActorID: actor.person(), RunID: actor.RunID})
		if err != nil {
			return err
		}
		messages[n] = OutboxMessage{Kind: ApprovalInvalidatedEvent, Payload: payload}
	}
	if err := w.CloseApprovals(ctx, requests...); err != nil {
		return err
	}
	if err := w.InsertActivities(ctx, activities); err != nil {
		return err
	}
	if err := announceActivities(ctx, w, outbox, workspaceID, recorded); err != nil {
		return err
	}
	return outbox.RecordAll(ctx, w, messages)
}
