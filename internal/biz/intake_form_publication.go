package biz

import (
	"context"
	"strings"
)

func (f IntakeForm) published() PublishedResource { return PublishedResource{FormPublication, f.ID} }

// publishesIntake reports whether somebody with the decision d in a project, who finds its forms, may publish one. The public
// gets what whoever finds a form knows of it, and may send requests, which end in a queue that it does not see.
func (d Decision) publishesIntake() bool { return d.Allows(PublishIntake) }

// withdrawsIntake reports the same for the end of a publication. That only takes people away, and whoever manages the
// forms can close one anyway, so either right is enough.
func (d Decision) withdrawsIntake() bool { return d.publishesIntake() || d.Allows(ManageIntake) }

// formPublications returns what somebody with the decision d in the project of forms knows about their publications, by the
// ID of the form.
func (d Decision) formPublications(ctx context.Context, r publicationReader, workspaceID string, forms []IntakeForm) (map[string]PublicationState, error) {
	enabled, err := r.PublicSharing(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(forms))
	for i, f := range forms {
		ids[i] = f.ID
	}
	published, err := r.Publications(ctx, workspaceID, FormPublication, ids)
	if err != nil {
		return nil, err
	}
	states := make(map[string]PublicationState, len(forms))
	for _, id := range ids {
		var current *Publication
		if found, is := published[id]; is {
			current = &found
		}
		states[id] = newPublicationState(enabled, current, d.publishesIntake(), d.withdrawsIntake())
	}
	return states, nil
}

// republishForm decides what the change of f, which is stored already, means for former, its publication. A link that
// worked until now goes on if the actor could publish the form. Otherwise a change of what the public sees and of where its
// requests go closes the link, until the form is as it was or somebody publishes it again.
func republishForm(ctx context.Context, w IntakeFormWriter, actor Actor, f IntakeForm, former Publication) error {
	state, err := w.ActorAccess(ctx, actor, f.WorkspaceID, f.ProjectID)
	if err != nil || !former.Holds || !state.Decide(actor.UserID, f.ProjectID).publishesIntake() {
		return err
	}
	return w.AcceptPublishedForm(ctx, former)
}

// Publish lets everybody who has the link read the form with id and send requests through it. It needs PublishIntake besides
// what finding the form needs. A form whose link works keeps it. Publish returns what requireOpenIntake does for a form that takes no
// requests, and PublicSharingDisabled while the installation lets nobody in.
func (uc IntakeFormUsecase) Publish(ctx context.Context, actor Actor, workspaceID, projectID, id string) (ReachedIntakeForm, error) {
	return uc.changeAudience(ctx, actor, workspaceID, projectID, id, AuditIntakeFormPublish, Decision.publishesIntake, func(w IntakeFormWriter, p Project, f IntakeForm) error {
		if _, err := requireOpenIntake(ctx, w, p, f, f.ListID); err != nil {
			return err
		}
		publication := Publication{WorkspaceID: f.WorkspaceID, Of: f.published()}
		if p.Private {
			publication.AudienceID = p.ID
		}
		return publish(ctx, w, actor, publication)
	})
}

// Withdraw ends the link to the form with id for good, also for an archived form or project and while public sharing is off. It needs
// PublishIntake or ManageIntake. The requests that came through the link stay. A form that is not published stays as it is.
func (uc IntakeFormUsecase) Withdraw(ctx context.Context, actor Actor, workspaceID, projectID, id string) (ReachedIntakeForm, error) {
	return uc.changeAudience(ctx, actor, workspaceID, projectID, id, AuditIntakeFormWithdraw, Decision.withdrawsIntake, func(w IntakeFormWriter, _ Project, f IntakeForm) error {
		return withdraw(ctx, w, actor, f.WorkspaceID, f.published())
	})
}

// changeAudience runs apply for a form that the actor finds, which it leaves alone, and returns the form. It returns
// Forbidden unless the decision for the actor permits that.
func (uc IntakeFormUsecase) changeAudience(ctx context.Context, actor Actor, workspaceID, projectID, id string, action AuditAction, permits func(Decision) bool, apply func(IntakeFormWriter, Project, IntakeForm) error) (saved ReachedIntakeForm, err error) {
	event := intakeFormEvent(action, workspaceID, projectID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithIntakeFormTransaction(ctx, func(w IntakeFormWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		p, err := w.Project(ctx, workspace.ID, projectID)
		if err != nil {
			return err
		}
		rights, err := requireIntake(ctx, w, actor, workspace.ID, p.ID, intakePermissions...)
		if err != nil {
			return err
		}
		f, err := w.IntakeForm(ctx, workspace.ID, p.ID, id)
		if err != nil {
			return err
		}
		if !permits(rights) {
			return Forbidden
		}
		if err := apply(w, p, f); err != nil {
			return err
		}
		saved, err = readIntakeForm(ctx, w, actor, workspace.ID, p.ID, f.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	return saved, nil
}

// Publications returns who published and withdrew the form with id, the latest first. Whoever finds the form may know.
func (uc IntakeFormUsecase) Publications(ctx context.Context, actor Actor, workspaceID, projectID, id string) (history []PublicationEntry, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeFormReader, actor, workspaceID, func(r IntakeFormReader, workspaceID string) error {
		f, err := readIntakeForm(ctx, r, actor, workspaceID, projectID, strings.ToLower(id))
		if err != nil {
			return err
		}
		publications, err := r.PublicationsOf(ctx, workspaceID, f.published())
		history = publicationHistory(publications)
		return err
	})
	return history, err
}
