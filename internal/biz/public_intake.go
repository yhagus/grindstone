package biz

import (
	"context"
	"crypto/subtle"
	"errors"
	"slices"
	"strings"
	"time"
)

// PublicIntakeForm is a published form for people without an account. It names neither its project nor the list for which
// requests are meant, nor the custom fields behind its questions.
type PublicIntakeForm struct {
	Name, Description string
	// Questions are those that are asked now. They have no FieldID.
	Questions   []IntakeQuestion
	Attachments AttachmentRule
	// Files is nil when requests have no files, and while the installation takes none.
	Files *PublicFileLimits
}

// PublicFileLimits are what each file from somebody without an account has to respect.
type PublicFileLimits struct {
	MaxFiles     int
	MaxFileBytes int64
	AllowedTypes []string
}

// PublicIntakeReceipt is all that somebody without an account learns about their request. Nothing leads to it afterwards.
type PublicIntakeReceipt struct {
	Submitted bool
	// DraftToken is the secret with which they send the files and finish the request. It is empty once that is submitted.
	DraftToken string
}

func (q IntakeRequest) receipt() PublicIntakeReceipt {
	return PublicIntakeReceipt{Submitted: q.submitted(), DraftToken: q.DraftToken}
}

// draftRequestReader finds the requests that people without an account are still making.
type draftRequestReader interface {
	// DraftIntakeRequest returns the anonymous request through the form with the draft token, or NotFound. Nothing has one
	// after the submission.
	DraftIntakeRequest(ctx context.Context, workspaceID, formID, token string) (IntakeRequest, error)
}

// PublicIntakeSnapshot reads published forms at one moment.
type PublicIntakeSnapshot interface {
	filePolicyReader
	publicReader
	intakeFormReader
}

// PublicIntakeWriter takes requests from people without an account inside one transaction.
type PublicIntakeWriter interface {
	publicLocker
	IntakeRequestWriter
	// AnonymousIntakeRequest returns the anonymous request that somebody made with key through the form, or NotFound.
	AnonymousIntakeRequest(ctx context.Context, workspaceID, formID, key string) (IntakeRequest, error)
	// CountAnonymousRequests returns how many anonymous requests somebody began through the form after since.
	CountAnonymousRequests(ctx context.Context, formID string, since time.Time) (int, error)
}

// PublicIntakeRepo stores what comes through published forms.
type PublicIntakeRepo interface {
	WithPublicIntakeSnapshot(context.Context, func(PublicIntakeSnapshot) error) error
	WithPublicIntakeTransaction(context.Context, func(PublicIntakeWriter) error) error
}

// PublicIntakeUsecase shows published forms to people without an account and takes their requests. It returns
// NotFound for every token that does not lead to a form now, as requirePublic describes. Each step asks for that again, in
// the transaction that stores something, so that nothing arrives from a page that was opened before the link closed.
//
// A request with files is made in several steps, like that of a member. Submit keeps it back and hands out a secret for it,
// which alone leads to the request: Reserve and Confirm add the files, and Finish submits it and spends the secret. Nobody
// reads such a request before that, and the cleanup removes what is left behind.
type PublicIntakeUsecase struct {
	Repo        PublicIntakeRepo
	Attachments AttachmentUsecase
	Audit       *Auditor
	// MaxPerForm is how many requests one form takes within Window from everybody together.
	MaxPerForm int
	Window     time.Duration
}

// Form returns the form to which the token leads.
func (uc PublicIntakeUsecase) Form(ctx context.Context, token string) (shown PublicIntakeForm, err error) {
	err = uc.Repo.WithPublicIntakeSnapshot(ctx, func(r PublicIntakeSnapshot) error {
		publication, err := requirePublic(ctx, r, FormPublication, token)
		if err != nil {
			return err
		}
		p, f, err := publishedForm(ctx, r, publication)
		if err != nil {
			return err
		}
		d, err := requireOpenIntake(ctx, r, p, f, f.ListID)
		if err != nil {
			return hideClosing(err)
		}
		questions, err := d.questions(ctx, f)
		if err != nil {
			return err
		}
		uc.Attachments.Limits, err = r.FileLimits(ctx, uc.Attachments.Limits)
		if err != nil {
			return err
		}
		shown = PublicIntakeForm{Name: f.Name, Description: f.Description, Attachments: f.Attachments, Files: uc.fileLimits(f)}
		for _, q := range questions {
			if q.Asked {
				q.FieldID = ""
				shown.Questions = append(shown.Questions, q.IntakeQuestion)
			}
		}
		return nil
	})
	if err != nil {
		return PublicIntakeForm{}, err
	}
	return shown, nil
}

func (uc PublicIntakeUsecase) fileLimits(f IntakeForm) *PublicFileLimits {
	if f.Attachments == NoAttachments || uc.Attachments.Files == nil {
		return nil
	}
	limits := uc.Attachments.Limits
	return &PublicFileLimits{MaxFiles: maxPublicFiles, MaxFileBytes: limits.MaxFileBytes, AllowedTypes: slices.Clone(limits.AllowedTypes)}
}

// publishedForm returns the form of p, which is one of a form, with its project.
func publishedForm(ctx context.Context, r intakeFormReader, p Publication) (Project, IntakeForm, error) {
	projectID, err := r.IntakeFormProject(ctx, p.WorkspaceID, p.Of.ID)
	if err != nil {
		return Project{}, IntakeForm{}, err
	}
	project, err := r.Project(ctx, p.WorkspaceID, projectID)
	if err != nil {
		return Project{}, IntakeForm{}, err
	}
	f, err := r.IntakeForm(ctx, p.WorkspaceID, projectID, p.Of.ID)
	return project, f, err
}

// hideClosing returns NotFound for what tells why a form takes no requests, and any other error as it is.
func hideClosing(err error) error {
	if errors.Is(err, ProjectArchived) || errors.Is(err, IntakeFormArchived) || errors.Is(err, IntakeDestinationUnavailable) {
		return NotFound
	}
	return err
}

// Submit makes an anonymous request through the form to which the token leads. n.Key makes one request through the form,
// however often it comes, and whatever else n says then. Submit returns, in this order, NotFound, RefusedAnswers, UnwantedAttachments, IntakeAttachmentRequired,
// Unavailable for files that the installation does not take, and RateLimited when the form took too many requests.
func (uc PublicIntakeUsecase) Submit(ctx context.Context, token string, n NewIntakeRequest) (PublicIntakeReceipt, error) {
	var q IntakeRequest
	repeated := false
	err := uc.Repo.WithPublicIntakeTransaction(ctx, func(w PublicIntakeWriter) error {
		publication, err := lockPublic(ctx, w, FormPublication, token)
		if err != nil {
			return err
		}
		q, err = w.AnonymousIntakeRequest(ctx, publication.WorkspaceID, publication.Of.ID, n.Key)
		if err == nil {
			repeated = true
			return nil
		}
		if !errors.Is(err, NotFound) {
			return err
		}
		p, f, err := publishedForm(ctx, w, publication)
		if err != nil {
			return err
		}
		if q, err = composeIntakeRequest(ctx, w, p, f, n, uc.Attachments.Files != nil); err != nil {
			return hideClosing(err)
		}
		taken, err := w.CountAnonymousRequests(ctx, f.ID, time.Now().UTC().Add(-uc.Window))
		if err != nil {
			return err
		}
		if taken >= uc.MaxPerForm {
			return RateLimited
		}
		if err := q.begin(n.WithAttachments); err != nil {
			return err
		}
		q.Anonymous = true
		if n.WithAttachments {
			q.DraftToken, _ = NewOpaqueToken()
		}
		return w.InsertIntakeRequest(ctx, q, n.Key)
	})
	if err != nil {
		return PublicIntakeReceipt{}, err
	}
	if !repeated {
		event := q.anonymousEvent(AuditIntakeRequestCreate)
		event.Details["with_attachments"] = n.WithAttachments
		uc.Audit.Result(ctx, event, nil)
	}
	return q.receipt(), nil
}

// anonymousEvent describes something that somebody without an account did. Refusals are not recorded: they concern nothing that is there, and
// anybody could fill the trail with them.
func (q IntakeRequest) anonymousEvent(action AuditAction) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: q.WorkspaceID,
		Details: map[string]any{"project_id": q.ProjectID, "form_id": q.Form.ID, "request_id": q.ID, "anonymous": true}}
}

// Reserve keeps room for a file of the request with the draft token, as AttachmentUsecase.Reserve does. A request has
// maxPublicFiles, and all of them in a workspace fill at most the publicStorageShare of its quota, and those that wait
// in one form the publicFormShare of what is left there. Reserve returns Unavailable, NotFound, which also answers a draft token that is spent or of
// another form, AttachmentTypeNotAllowed, AttachmentTooLarge, AttachmentLimit and AttachmentQuotaExceeded.
func (uc PublicIntakeUsecase) Reserve(ctx context.Context, token, draftToken string, n NewAttachment) (AttachmentUpload, error) {
	n.Content.Type = strings.ToLower(n.Content.Type)
	return uc.Attachments.reserve(ctx, draftSender(token, draftToken), n)
}

// Confirm completes the upload with id of the request with the draft token, as AttachmentUsecase.Confirm does. The answer
// leads to no bytes: nobody without an account reads a file of a request again.
func (uc PublicIntakeUsecase) Confirm(ctx context.Context, token, draftToken, id string) (Attachment, error) {
	return uc.Attachments.confirm(ctx, draftSender(token, draftToken), strings.ToLower(id))
}

// draftSender returns whoever has both tokens as a sender of files to their request.
func draftSender(token, draftToken string) fileSender {
	place := func(ctx context.Context, r draftRequestReader, p Publication) (attachmentPlace, error) {
		if draftToken == "" || !storable(draftToken) {
			return attachmentPlace{}, NotFound
		}
		q, err := r.DraftIntakeRequest(ctx, p.WorkspaceID, p.Of.ID, draftToken)
		return attachmentPlace{AttachmentOwner: q.attachmentOwner(), WorkspaceID: p.WorkspaceID, request: q, mayAdd: true}, err
	}
	return fileSender{
		find: func(ctx context.Context, r AttachmentSnapshot) (attachmentPlace, error) {
			p, err := requirePublic(ctx, r, FormPublication, token)
			if err != nil {
				return attachmentPlace{}, err
			}
			return place(ctx, r, p)
		},
		lock: func(ctx context.Context, w AttachmentWriter) (attachmentPlace, error) {
			p, err := lockPublic(ctx, w, FormPublication, token)
			if err != nil {
				return attachmentPlace{}, err
			}
			return place(ctx, w, p)
		},
	}
}

// Finish submits the request that somebody made with key and kept back for its files, with those that are complete. One that
// is submitted stays as it is. Finish returns NotFound, also for the draft token of another request, and
// IntakeAttachmentRequired.
func (uc PublicIntakeUsecase) Finish(ctx context.Context, token, key, draftToken string) (PublicIntakeReceipt, error) {
	var q IntakeRequest
	repeated := false
	err := uc.Repo.WithPublicIntakeTransaction(ctx, func(w PublicIntakeWriter) error {
		publication, err := lockPublic(ctx, w, FormPublication, token)
		if err != nil {
			return err
		}
		if q, err = w.AnonymousIntakeRequest(ctx, publication.WorkspaceID, publication.Of.ID, key); err != nil {
			return err
		}
		if repeated = q.submitted(); repeated {
			return nil
		}
		if subtle.ConstantTimeCompare([]byte(q.DraftToken), []byte(draftToken)) == 0 {
			return NotFound
		}
		if err := requireSubmittable(ctx, w, q); err != nil {
			return hideClosing(err)
		}
		return w.SubmitIntakeRequest(ctx, q, time.Now().UTC().Truncate(time.Microsecond))
	})
	if err != nil {
		return PublicIntakeReceipt{}, err
	}
	if !repeated {
		uc.Audit.Result(ctx, q.anonymousEvent(AuditIntakeRequestSubmit), nil)
	}
	return PublicIntakeReceipt{Submitted: true}, nil
}
