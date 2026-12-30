package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// IntakeFormUsecase configures the forms through which projects take requests. Whoever holds
// SubmitIntake, ViewIntake or ManageIntake in a project finds its forms, and a change needs
// ManageIntake. The methods return NotFound for a project that the actor neither reaches nor may
// use the forms of, Forbidden without the permission, and ProjectArchived for a change in a project
// that is set aside.
type IntakeFormUsecase struct {
	Repo  IntakeFormRepo
	Audit *Auditor
}

// Forms returns the forms of the project by name, up to maxListedIntakeForms as IntakeForms chooses them. They are the archived ones, or all others. Somebody
// who may do nothing but submit finds only the open ones.
func (uc IntakeFormUsecase) Forms(ctx context.Context, actor Actor, workspaceID, projectID string, archived bool) (found []ReachedIntakeForm, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeFormReader, actor, workspaceID, func(r IntakeFormReader, workspaceID string) error {
		p, err := r.Project(ctx, workspaceID, projectID)
		if err != nil {
			return err
		}
		rights, err := requireIntake(ctx, r, actor, workspaceID, p.ID, intakePermissions...)
		if err != nil {
			return err
		}
		forms, err := r.IntakeForms(ctx, workspaceID, p.ID, archived, maxListedIntakeForms)
		if err != nil {
			return err
		}
		if found, err = reachIntakeForms(ctx, r, actor, p, rights, forms...); err != nil {
			return err
		}
		if !rights.Allows(ViewIntake) && !rights.Allows(ManageIntake) {
			found = slices.DeleteFunc(found, func(f ReachedIntakeForm) bool { return !f.Open })
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// Form returns the form with id, which can be closed.
func (uc IntakeFormUsecase) Form(ctx context.Context, actor Actor, workspaceID, projectID, id string) (found ReachedIntakeForm, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeFormReader, actor, workspaceID, func(r IntakeFormReader, workspaceID string) error {
		found, err = readIntakeForm(ctx, r, actor, workspaceID, projectID, id)
		return err
	})
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	return found, nil
}

// NewIntakeForm describes a form to add.
type NewIntakeForm struct {
	Name, Description, ListID string
	// Questions have an ID only when they are there already.
	Questions []IntakeQuestion
	// Attachments is NoAttachments when it is empty.
	Attachments AttachmentRule
}

// Create adds a form. It returns UnavailableDestination for a list that the project lacks or the
// actor does not reach, what arrangeQuestions does, and ChoiceLimit.
func (uc IntakeFormUsecase) Create(ctx context.Context, actor Actor, workspaceID, projectID string, n NewIntakeForm) (_ ReachedIntakeForm, err error) {
	n.ListID = strings.ToLower(n.ListID)
	if n.Attachments == "" {
		n.Attachments = NoAttachments
	}
	event := AuditEvent{Action: AuditIntakeFormCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "name": n.Name, "list_id": n.ListID, "attachments": n.Attachments, "questions": len(n.Questions)}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	var saved ReachedIntakeForm
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w IntakeFormWriter, p Project) error {
		d, err := chooseIntakeDestination(ctx, w, actor, p, n.ListID)
		if err != nil {
			return err
		}
		f := IntakeForm{ID: id.String(), WorkspaceID: p.WorkspaceID, ProjectID: p.ID, Name: n.Name, Description: n.Description, ListID: d.list.ID, Attachments: n.Attachments}
		if f.Questions, err = arrangeQuestions(ctx, w, actor, d, nil, n.Questions); err != nil {
			return err
		}
		active, err := w.CountIntakeForms(ctx, p.WorkspaceID, p.ID)
		if err != nil {
			return err
		}
		if active >= maxActiveIntakeForms {
			return ChoiceLimit
		}
		if err := w.InsertIntakeForm(ctx, f); err != nil {
			return err
		}
		saved, err = readIntakeForm(ctx, w, actor, p.WorkspaceID, p.ID, f.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	event.Details["form_id"] = saved.ID
	return saved, nil
}

// IntakeFormPatch holds the changes of a form. Nil leaves a field as it is.
type IntakeFormPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From                      time.Time
	Name, Description, ListID *string
	Questions                 *[]IntakeQuestion
	Attachments               *AttachmentRule
}

// describe adds the changes that patch requests to details for the audit trail.
func (patch IntakeFormPatch) describe(details map[string]any) {
	if patch.Name != nil {
		details["name"] = *patch.Name
	}
	if patch.Description != nil {
		details["description_changed"] = true
	}
	if patch.ListID != nil {
		details["list_id"] = *patch.ListID
	}
	if patch.Questions != nil {
		details["questions"] = len(*patch.Questions)
	}
	if patch.Attachments != nil {
		details["attachments"] = *patch.Attachments
	}
}

// Update applies patch to the form with id. Requests that are there stay as they are. It returns
// IntakeFormArchived, IntakeFormChanged when the form is no longer as the patch started from, and
// what Create does about the values. A new destination has to have the fields of all questions. republishForm
// says what becomes of the link to a published form.
func (uc IntakeFormUsecase) Update(ctx context.Context, actor Actor, workspaceID, projectID, id string, patch IntakeFormPatch) (_ ReachedIntakeForm, err error) {
	patch.ListID = lowered(patch.ListID)
	event := intakeFormEvent(AuditIntakeFormUpdate, workspaceID, projectID, id)
	patch.describe(event.Details)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedIntakeForm
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w IntakeFormWriter, p Project) error {
		f, err := w.IntakeForm(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if err := f.requireUnarchived(); err != nil {
			return err
		}
		if !sameRevision(patch.From, f.UpdatedAt) {
			return IntakeFormChanged
		}
		if err := patch.apply(ctx, w, actor, p, &f); err != nil {
			return err
		}
		published, err := w.Publications(ctx, p.WorkspaceID, FormPublication, []string{f.ID})
		if err != nil {
			return err
		}
		if err := w.UpdateIntakeForm(ctx, f); err != nil {
			return err
		}
		if former, is := published[f.ID]; is {
			if err := republishForm(ctx, w, actor, f, former); err != nil {
				return err
			}
		}
		saved, err = readIntakeForm(ctx, w, actor, p.WorkspaceID, p.ID, f.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	return saved, nil
}

// apply changes f, which is a form of p.
func (patch IntakeFormPatch) apply(ctx context.Context, w IntakeFormWriter, actor Actor, p Project, f *IntakeForm) error {
	replace(&f.Name, patch.Name)
	replace(&f.Description, patch.Description)
	replace(&f.Attachments, patch.Attachments)
	moves := patch.ListID != nil && *patch.ListID != f.ListID
	if !moves && patch.Questions == nil {
		return nil
	}
	var d intakeDestination
	var err error
	if moves {
		d, err = chooseIntakeDestination(ctx, w, actor, p, *patch.ListID)
	} else if d, err = findIntakeDestination(ctx, w, p, f.ListID); err == nil && !d.found {
		err = UnavailableDestination
	}
	if err != nil {
		return err
	}
	f.ListID = d.list.ID
	if patch.Questions == nil {
		return d.requireAsked(f.Questions)
	}
	f.Questions, err = arrangeQuestions(ctx, w, actor, d, f.Questions, *patch.Questions)
	return err
}

// Archive closes the form with id, as the actor last saw it at from. Its requests stay as they are.
// It returns IntakeFormArchived when it is set aside already and IntakeFormChanged as Update does.
func (uc IntakeFormUsecase) Archive(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time) (ReachedIntakeForm, error) {
	now := time.Now().UTC()
	return uc.setArchived(ctx, actor, workspaceID, projectID, id, from, AuditIntakeFormArchive, &now)
}

// Unarchive lets the form with id take requests again. It needs what Archive does, and leaves a form
// that is not set aside as it is.
func (uc IntakeFormUsecase) Unarchive(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time) (ReachedIntakeForm, error) {
	return uc.setArchived(ctx, actor, workspaceID, projectID, id, from, AuditIntakeFormUnarchive, nil)
}

// setArchived stores since when the form is set aside, nil for not at all.
func (uc IntakeFormUsecase) setArchived(ctx context.Context, actor Actor, workspaceID, projectID, id string, from time.Time, action AuditAction, since *time.Time) (_ ReachedIntakeForm, err error) {
	event := intakeFormEvent(action, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedIntakeForm
	err = uc.manage(ctx, actor, workspaceID, projectID, func(w IntakeFormWriter, p Project) error {
		f, err := w.IntakeForm(ctx, p.WorkspaceID, p.ID, id)
		if err != nil {
			return err
		}
		if since != nil {
			if err := f.requireUnarchived(); err != nil {
				return err
			}
		}
		if !sameRevision(from, f.UpdatedAt) {
			return IntakeFormChanged
		}
		if since != nil || f.ArchivedAt != nil {
			if err := w.ArchiveIntakeForm(ctx, f, since); err != nil {
				return err
			}
		}
		saved, err = readIntakeForm(ctx, w, actor, p.WorkspaceID, p.ID, f.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	return saved, nil
}

// intakeFormEvent returns the event about an action on the form with id.
func intakeFormEvent(action AuditAction, workspaceID, projectID, id string) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "form_id": strings.ToLower(id)}}
}

// manage is changeManaged for forms and ManageIntake.
func (uc IntakeFormUsecase) manage(ctx context.Context, actor Actor, workspaceID, projectID string, change func(w IntakeFormWriter, p Project) error) error {
	return changeManaged(ctx, uc.Repo.WithIntakeFormTransaction, actor, workspaceID, projectID, ManageIntake, nil, change)
}
