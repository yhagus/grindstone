package biz

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FileContent is what is known about the bytes of a file.
type FileContent struct {
	// Type is a media type in lower case.
	Type string
	Size int64
}

// StoredFile is a file in the object storage, or room for one that is on its way.
type StoredFile struct {
	ID, WorkspaceID string
	Content         FileContent
	CreatedAt       time.Time
	// ExpiresAt is when the file loses its room unless it is complete.
	ExpiresAt time.Time
	// CompletedAt is nil until the upload is confirmed.
	CompletedAt *time.Time
	// ObjectKey names the bytes of a complete file.
	ObjectKey string
}

// The prefixes of the objects in the storage: what browsers send, and complete files.
const (
	uploadPrefix = "uploads/"
	filePrefix   = "files/"
)

// uploadKey names the object that a browser may write. Nothing serves it, because the link
// for it works until it expires, also after the confirmation.
func (f StoredFile) uploadKey() string { return uploadPrefix + f.ID }

// newObjectKey returns a name for the confirmed bytes that no link and no other
// confirmation knows.
func (f StoredFile) newObjectKey() string {
	return filePrefix + f.WorkspaceID + "/" + f.ID + "/" + rand.Text()
}

func (f StoredFile) complete() bool { return f.CompletedAt != nil }

// pendingAt reports whether the file still has its room without being complete.
func (f StoredFile) pendingAt(at time.Time) bool { return !f.complete() && f.ExpiresAt.After(at) }

// Attachment is a file of something. Several attachments can share one file.
type Attachment struct {
	ID    string
	Owner AttachmentOwner
	Name  string
	File  StoredFile
	// CreatedBy is who sent the file, empty once the account is deleted.
	CreatedBy NamedReference
}

// AttachmentsField is the only field in an entry of the kind ItemAttached. No grant is about
// it, and a custom field can have the same key.
const AttachmentsField = "attachments"

// maxAttachments is how many files a work item, a page or an intake request can have, with those on their way, before it
// takes no more.
const maxAttachments = 200

// maxPublicFiles is how many files somebody without an account can add to their request.
const maxPublicFiles = 10

// publicStorageShare is the part of the quota of a workspace that files from people without an account can fill
// all together, as the divisor. So they never keep a member from adding one.
const publicStorageShare = 4

// publicFormShare is the part of the room that is left there that files of unsubmitted requests through one form can fill, as the
// divisor. Whoever fills it leaves room for every other form, however many they fill.
const publicFormShare = 4

// maxDiscussionFiles is how many of the files of a page people can have added who may not edit it now, all
// together. So whoever may comment cannot take the room of those who write the page.
const maxDiscussionFiles = maxAttachments / 2

// uploadLinkLifetime bounds the wait before a transfer. The storage checks a link when the
// request starts, so the transfer itself may take longer.
const uploadLinkLifetime = 5 * time.Minute

// downloadLinkLifetime bounds how long somebody who lost the view of what has a file can
// still start to read it.
const downloadLinkLifetime = 60 * time.Second

// minLinkLifetime is the shortest that a link can last, because it counts whole seconds.
const minLinkLifetime = time.Second

// storageAnswerTimeout bounds a request to the storage that takes no time when the store
// works. A person waits for it.
const storageAnswerTimeout = 3 * time.Second

// attachmentReader reads files.
type attachmentReader interface {
	filePolicyReader
	// Attachments returns the complete files of the owner, the newest first.
	Attachments(ctx context.Context, workspaceID string, owner AttachmentOwner) ([]Attachment, error)
	// Attachment returns a file of the owner, also one that is not complete, or NotFound.
	Attachment(ctx context.Context, workspaceID string, owner AttachmentOwner, id string) (Attachment, error)
	// UsedStorage returns the bytes that count for the quota of the workspace: those of
	// complete files, whoever has them, and of uploads that did not expire at the moment at.
	UsedStorage(ctx context.Context, workspaceID string, at time.Time) (int64, error)
	// AnonymousStorage is UsedStorage for the files of anonymous intake requests alone. waiting is the part of it that
	// belongs to requests through the form that nobody submitted.
	AnonymousStorage(ctx context.Context, workspaceID, formID string, at time.Time) (used, waiting int64, err error)
}

// attachmentWriter changes files.
type attachmentWriter interface {
	attachmentReader
	// CountAttachments counts the files of the owner that UsedStorage counts, by the ID of the user who added
	// them. It is empty for a deleted account.
	CountAttachments(ctx context.Context, workspaceID string, owner AttachmentOwner, at time.Time) (map[string]int, error)
	// InsertAttachment stores a with its file, which are not there yet.
	InsertAttachment(ctx context.Context, a Attachment) error
	// CompleteFile stores CompletedAt and ObjectKey of f. It returns NotFound unless the file
	// is there without them.
	CompleteFile(ctx context.Context, f StoredFile) error
	// ExpireFile ends the reservation of the file at the moment at, unless it is complete.
	ExpireFile(ctx context.Context, workspaceID, id string, at time.Time, failed bool) error
}

// StoredObject is an object as the storage describes it.
type StoredObject struct {
	Content FileContent
	// Version changes with the bytes.
	Version string
}

// FileStore keeps the bytes of files. Do not call it while a transaction holds locks, except
// for signing, which sends nothing.
type FileStore interface {
	// SignUpload returns a link that takes exactly this content as key with one PUT request
	// that starts within lifetime, in whole seconds.
	SignUpload(ctx context.Context, key string, content FileContent, lifetime time.Duration) (string, error)
	// SignDownload returns a link that reads key with a GET request that starts within
	// lifetime, in whole seconds. The browser saves the bytes under name, as contentType.
	SignDownload(ctx context.Context, key, name, contentType string, lifetime time.Duration) (string, error)
	// Stat describes the object under key, or returns NotFound.
	Stat(ctx context.Context, key string) (StoredObject, error)
	// Copy stores the bytes under from as to as well. It returns NotFound when from no longer
	// holds that version.
	Copy(ctx context.Context, from, version, to string) error
	// Delete removes the object under key, if there is one.
	Delete(ctx context.Context, key string) error
}

// FileLimits are what an installation lets its members store.
type FileLimits struct {
	MaxFileBytes, WorkspaceQuotaBytes int64
	// AllowedTypes are exact media types in lower case.
	AllowedTypes []string
	// UploadExpiry is how long an upload keeps its room without a confirmation.
	UploadExpiry time.Duration
}

// AttachmentUsecase attaches files to work items, pages and intake requests. The browser sends the bytes to the
// storage itself: Reserve hands out a link for one object, and Confirm checks what arrived.
type AttachmentUsecase struct {
	Repo AttachmentRepo
	// Items tells the history of a work item about its files.
	Items WorkItemUsecase
	// Files is nil in an installation without object storage, where nobody can add a file.
	Files  FileStore
	Limits FileLimits
	// Logger receives the causes of failures of the storage.
	Logger *slog.Logger
}

// OwnedAttachments are the files of a work item, page or intake request as one user sees them.
type OwnedAttachments struct {
	Files []Attachment
	// Addable reports whether the user may add a file now.
	Addable bool
	// Limits is nil unless the user may add one and the installation has object storage.
	Limits *RemainingLimits
}

// RemainingLimits are what the next file has to respect.
type RemainingLimits struct {
	FileLimits
	// AvailableBytes is what is left of the quota.
	AvailableBytes int64
}

// Attachments returns the complete files of the owner, or NotFound unless the actor may view it.
func (uc AttachmentUsecase) Attachments(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner) (read OwnedAttachments, err error) {
	err = uc.Repo.WithAttachmentSnapshot(ctx, func(r AttachmentSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		place, err := findAttachmentPlace(ctx, r, actor, workspace.ID, owner)
		if err != nil {
			return err
		}
		if read.Files, err = r.Attachments(ctx, workspace.ID, place.AttachmentOwner); err != nil {
			return err
		}
		if read.Addable, err = place.addable(ctx, r); err != nil || !read.Addable || uc.Files == nil {
			return err
		}
		uc.Limits, err = r.FileLimits(ctx, uc.Limits)
		if err != nil {
			return err
		}
		available, err := uc.availableBytes(ctx, r, workspace.ID, time.Now())
		read.Limits = &RemainingLimits{uc.Limits, available}
		return err
	})
	if err != nil {
		return OwnedAttachments{}, err
	}
	return read, nil
}

// availableBytes returns what is left of the quota of the workspace.
func (uc AttachmentUsecase) availableBytes(ctx context.Context, r attachmentReader, workspaceID string, at time.Time) (int64, error) {
	used, err := r.UsedStorage(ctx, workspaceID, at)
	return max(uc.Limits.WorkspaceQuotaBytes-used, 0), err
}

// NewAttachment describes a file that somebody is about to send.
type NewAttachment struct {
	Name    string
	Content FileContent
}

// AttachmentUpload tells where the bytes of a reserved attachment go.
type AttachmentUpload struct {
	Attachment
	// URL takes the content of the file with one PUT request that starts before
	// LinkExpiresAt. Whoever has it can use it, so keep it out of the log.
	URL           string
	LinkExpiresAt time.Time
}

// Reserve keeps room for a file of the owner until Limits.UploadExpiry has passed. Nobody sees
// the file before Confirm. The actor needs a view of the owner and the right to add files, as
// findAttachmentPlace describes. Reserve returns, in this order, Unavailable without object storage,
// NotFound and Forbidden, ProjectArchived, WorkItemArchived, AttachmentTypeNotAllowed,
// AttachmentTooLarge, AttachmentLimit and AttachmentQuotaExceeded.
func (uc AttachmentUsecase) Reserve(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner, n NewAttachment) (_ AttachmentUpload, err error) {
	owner.ID, n.Content.Type = strings.ToLower(owner.ID), strings.ToLower(n.Content.Type)
	event := owner.auditEvent(workspaceID, "")
	defer func() { uc.Items.auditRefusal(ctx, event, err) }()
	return uc.reserve(ctx, memberSender(actor, workspaceID, owner), n)
}

// reserve is Reserve for any sender. The type of the content is in lower case.
func (uc AttachmentUsecase) reserve(ctx context.Context, sender fileSender, n NewAttachment) (AttachmentUpload, error) {
	if uc.Files == nil {
		return AttachmentUpload{}, Unavailable
	}
	id, err := uuid.NewV7()
	if err != nil {
		return AttachmentUpload{}, err
	}
	fileID, err := uuid.NewV7()
	if err != nil {
		return AttachmentUpload{}, err
	}
	var upload AttachmentUpload
	err = uc.Repo.WithAttachmentTransaction(ctx, func(w AttachmentWriter) error {
		place, err := sender.lock(ctx, w)
		if err != nil {
			return err
		}
		if err := place.requireAttachable(ctx, w); err != nil {
			return err
		}
		// The wait for the lock is over, so the time is that of the reservation.
		now := time.Now().UTC().Truncate(time.Microsecond)
		uc.Limits, err = w.FileLimits(ctx, uc.Limits)
		if err != nil {
			return err
		}
		if err := uc.requireRoomFor(ctx, w, place, n.Content, now); err != nil {
			return err
		}
		a := Attachment{ID: id.String(), Owner: place.AttachmentOwner, Name: n.Name, CreatedBy: NamedReference{ID: sender.actor.UserID},
			File: StoredFile{ID: fileID.String(), WorkspaceID: place.WorkspaceID, Content: n.Content, CreatedAt: now, ExpiresAt: now.Add(uc.Limits.UploadExpiry)}}
		if err := w.InsertAttachment(ctx, a); err != nil {
			return err
		}
		upload, err = uc.signUpload(ctx, a, now)
		return err
	})
	if err != nil {
		return AttachmentUpload{}, err
	}
	return upload, nil
}

// requireRoomFor returns what the limits say against one more file at the place.
func (uc AttachmentUsecase) requireRoomFor(ctx context.Context, w AttachmentWriter, place attachmentPlace, content FileContent, now time.Time) error {
	if !slices.Contains(uc.Limits.AllowedTypes, content.Type) {
		return AttachmentTypeNotAllowed
	}
	if content.Size > uc.Limits.MaxFileBytes {
		return AttachmentTooLarge
	}
	added, err := w.CountAttachments(ctx, place.WorkspaceID, place.AttachmentOwner, now)
	if err != nil {
		return err
	}
	if err := place.requireSlot(ctx, w, added); err != nil {
		return err
	}
	available, err := uc.availableBytes(ctx, w, place.WorkspaceID, now)
	if err != nil {
		return err
	}
	if place.request.Anonymous {
		used, waiting, err := w.AnonymousStorage(ctx, place.WorkspaceID, place.request.Form.ID, now)
		if err != nil {
			return err
		}
		left := uc.Limits.WorkspaceQuotaBytes/publicStorageShare - (used - waiting)
		available = min(available, left/publicFormShare-waiting)
	}
	if content.Size > available {
		return AttachmentQuotaExceeded
	}
	return nil
}

// signUpload returns a link for the bytes of a, which is pending at the moment now. The link
// ends with the reservation at the latest.
func (uc AttachmentUsecase) signUpload(ctx context.Context, a Attachment, now time.Time) (AttachmentUpload, error) {
	lifetime := min(a.File.ExpiresAt.Sub(now).Truncate(time.Second), uploadLinkLifetime)
	link, err := uc.Files.SignUpload(ctx, a.File.uploadKey(), a.File.Content, lifetime)
	if err != nil {
		return AttachmentUpload{}, err
	}
	return AttachmentUpload{Attachment: a, URL: link, LinkExpiresAt: now.Add(lifetime)}, nil
}

// Relink returns another link for the upload that the actor reserved with id for the
// owner. The reservation ends when it would have. The actor needs the rights that
// Reserve asks for once more. Relink fails as Confirm does before it asks the storage, but with
// AttachmentComplete for a complete file.
func (uc AttachmentUsecase) Relink(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner, id string) (_ AttachmentUpload, err error) {
	owner.ID, id = strings.ToLower(owner.ID), strings.ToLower(id)
	event := owner.auditEvent(workspaceID, id)
	defer func() { uc.Items.auditRefusal(ctx, event, err) }()
	if uc.Files == nil {
		return AttachmentUpload{}, Unavailable
	}
	a, err := uc.readUpload(ctx, memberSender(actor, workspaceID, owner), id)
	if err != nil {
		return AttachmentUpload{}, err
	}
	if a.File.complete() {
		return AttachmentUpload{}, AttachmentComplete
	}
	now := time.Now().UTC()
	if !a.File.pendingAt(now.Add(minLinkLifetime)) {
		return AttachmentUpload{}, AttachmentExpired
	}
	return uc.signUpload(ctx, a, now)
}

// Cancel ends the upload that the actor reserved with id for the owner, so its room is
// free at once. Cancelling it again changes nothing. The actor needs no more than a view of the
// owner, which can be archived, because this gives something back. The bytes
// that they sent go too. What the storage does not remove now, and what the link still
// writes, stays there until the cleanup. Cancel returns, in this order, Unavailable without
// object storage, NotFound, also for the upload of anybody else, and AttachmentComplete.
func (uc AttachmentUsecase) Cancel(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner, id string) (err error) {
	owner.ID, id = strings.ToLower(owner.ID), strings.ToLower(id)
	event := owner.auditEvent(workspaceID, id)
	defer func() { uc.Items.auditRefusal(ctx, event, err) }()
	if uc.Files == nil {
		return Unavailable
	}
	var a Attachment
	err = uc.Repo.WithAttachmentTransaction(ctx, func(w AttachmentWriter) error {
		place, err := memberSender(actor, workspaceID, owner).lock(ctx, w)
		if err != nil {
			return err
		}
		if a, err = place.ownUpload(ctx, w, actor, id); err != nil {
			return err
		}
		if a.File.complete() {
			return AttachmentComplete
		}
		return w.ExpireFile(ctx, place.WorkspaceID, a.File.ID, time.Now().UTC().Truncate(time.Microsecond), false)
	})
	if err != nil {
		return err
	}
	uc.removeUnused(ctx, a.File.ID, a.File.uploadKey())
	return nil
}

// AttachmentDownload tells where to get the bytes of a file.
type AttachmentDownload struct {
	// URL answers a GET request that starts before ExpiresAt with the bytes. Whoever has it
	// can use it, so keep it out of the log.
	URL       string
	ExpiresAt time.Time
}

// Download returns a link for the bytes of the attachment with id of the owner, which can
// be archived. The actor needs a view of the owner. Download returns, in
// this order, Unavailable without object storage, NotFound, also for a file that is not
// complete, and Unavailable when the storage does not answer or lacks the bytes.
func (uc AttachmentUsecase) Download(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner, id string) (AttachmentDownload, error) {
	if uc.Files == nil {
		return AttachmentDownload{}, Unavailable
	}
	var a Attachment
	err := uc.Repo.WithAttachmentSnapshot(ctx, func(r AttachmentSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		place, err := findAttachmentPlace(ctx, r, actor, workspace.ID, owner)
		if err != nil {
			return err
		}
		a, err = completeAttachment(ctx, r, workspace.ID, place.AttachmentOwner, id)
		return err
	})
	if err != nil {
		return AttachmentDownload{}, err
	}
	return uc.signDownload(ctx, a)
}

// completeAttachment returns the complete file of the owner with id, or NotFound.
func completeAttachment(ctx context.Context, r attachmentReader, workspaceID string, owner AttachmentOwner, id string) (Attachment, error) {
	a, err := r.Attachment(ctx, workspaceID, owner, strings.ToLower(id))
	if err == nil && !a.File.complete() {
		return Attachment{}, NotFound
	}
	return a, err
}

// signDownload returns a link for the bytes of the complete file a. Check the access of whoever gets it
// right before. It returns Unavailable when the storage does not answer or lacks the bytes.
func (uc AttachmentUsecase) signDownload(ctx context.Context, a Attachment) (AttachmentDownload, error) {
	return uc.link(ctx, a.File, a.Name)
}

// link returns a link that saves the bytes of the complete file f under name. It returns
// Unavailable when the storage does not answer or lacks them.
func (uc AttachmentUsecase) link(ctx context.Context, f StoredFile, name string) (AttachmentDownload, error) {
	// The link is signed before the storage answers, so that the wait does not extend how long
	// somebody who lost the view can use it. The storage counts from the start of the second in
	// which the link is signed.
	expiresAt := time.Now().UTC().Truncate(time.Second).Add(downloadLinkLifetime)
	link, err := uc.Files.SignDownload(ctx, f.ObjectKey, name, f.Content.Type, downloadLinkLifetime)
	if err != nil {
		return AttachmentDownload{}, err
	}
	if err := uc.requireStored(ctx, f); err != nil {
		return AttachmentDownload{}, err
	}
	return AttachmentDownload{URL: link, ExpiresAt: expiresAt}, nil
}

// requireStored returns Unavailable unless the storage has the bytes of the complete file f.
func (uc AttachmentUsecase) requireStored(ctx context.Context, f StoredFile) error {
	statCtx, cancel := context.WithTimeout(ctx, storageAnswerTimeout)
	defer cancel()
	_, err := uc.Files.Stat(statCtx, f.ObjectKey)
	if err == nil {
		return nil
	}
	message := "object storage failed"
	if errors.Is(err, NotFound) {
		message = "a complete file has no object"
	}
	uc.Logger.ErrorContext(ctx, message, "file_id", f.ID, "error", err)
	return Unavailable
}

// Confirm completes the upload that the actor reserved with id for the owner, and tells
// the history of a work item. Confirming a complete file again changes
// nothing and returns it. The actor needs the rights that Reserve asks for once more. Confirm
// returns, in this order, Unavailable without object storage, NotFound and Forbidden,
// ProjectArchived, WorkItemArchived, NotFound for the upload of anybody else, AttachmentExpired,
// AttachmentNotUploaded and AttachmentMismatch, and Unavailable when the storage fails.
func (uc AttachmentUsecase) Confirm(ctx context.Context, actor Actor, workspaceID string, owner AttachmentOwner, id string) (_ Attachment, err error) {
	owner.ID, id = strings.ToLower(owner.ID), strings.ToLower(id)
	event := owner.auditEvent(workspaceID, id)
	defer func() { uc.Items.auditRefusal(ctx, event, err) }()
	return uc.confirm(ctx, memberSender(actor, workspaceID, owner), id)
}

// confirm is Confirm for any sender. id is in lower case.
func (uc AttachmentUsecase) confirm(ctx context.Context, sender fileSender, id string) (Attachment, error) {
	if uc.Files == nil {
		return Attachment{}, Unavailable
	}
	a, err := uc.readUpload(ctx, sender, id)
	if err != nil {
		return Attachment{}, err
	}
	if a.File.complete() {
		return a, nil
	}
	if !a.File.pendingAt(time.Now()) {
		return Attachment{}, AttachmentExpired
	}
	// The storage can take a while, so nothing is locked meanwhile.
	key, refusal := uc.takeUpload(ctx, a.File)
	if refusal != nil && !errors.Is(refusal, AttachmentNotUploaded) && !errors.Is(refusal, AttachmentMismatch) {
		return Attachment{}, refusal
	}
	settled, err := uc.settle(ctx, sender, a, key, refusal)
	uc.removeLeftovers(ctx, a.File, key, settled, err)
	return settled, err
}

// readUpload returns the attachment with id as attachmentPlace.findUpload does, from a snapshot of its own.
func (uc AttachmentUsecase) readUpload(ctx context.Context, sender fileSender, id string) (a Attachment, err error) {
	err = uc.Repo.WithAttachmentSnapshot(ctx, func(r AttachmentSnapshot) error {
		place, err := sender.find(ctx, r)
		if err != nil {
			return err
		}
		a, err = place.findUpload(ctx, r, sender.actor, id)
		return err
	})
	return a, err
}

// takeUpload copies what the browser sent for f to a key that no link can write, and
// returns that. It returns AttachmentNotUploaded, AttachmentMismatch or Unavailable.
func (uc AttachmentUsecase) takeUpload(ctx context.Context, f StoredFile) (key string, err error) {
	sent, err := uc.Files.Stat(ctx, f.uploadKey())
	if err != nil {
		return "", uc.uploadFailure(ctx, f, err)
	}
	if sent.Content.Size != f.Content.Size || !strings.EqualFold(sent.Content.Type, f.Content.Type) {
		return "", AttachmentMismatch
	}
	key = f.newObjectKey()
	if err := uc.Files.Copy(ctx, f.uploadKey(), sent.Version, key); err != nil {
		return "", uc.uploadFailure(ctx, f, err)
	}
	return key, nil
}

// uploadFailure returns what the client learns about err from the storage.
func (uc AttachmentUsecase) uploadFailure(ctx context.Context, f StoredFile, err error) error {
	if errors.Is(err, NotFound) {
		return AttachmentNotUploaded
	}
	uc.Logger.ErrorContext(ctx, "object storage failed", "file_id", f.ID, "error", err)
	return Unavailable
}

// settle completes a with the bytes under key, unless another confirmation was faster. It
// checks the rights again, because they can have ended during the transfer. With a refusal it
// does not complete the file, and ends the reservation after an AttachmentMismatch.
func (uc AttachmentUsecase) settle(ctx context.Context, sender fileSender, a Attachment, key string, refusal error) (Attachment, error) {
	err := uc.Repo.WithAttachmentTransaction(ctx, func(w AttachmentWriter) error {
		place, err := sender.lock(ctx, w)
		if err != nil {
			return err
		}
		a, err = place.findUpload(ctx, w, sender.actor, a.ID)
		if err != nil || a.File.complete() {
			return err
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		// The cleanup can have removed the upload of an expired reservation meanwhile.
		if !a.File.pendingAt(now) {
			return AttachmentExpired
		}
		if errors.Is(refusal, AttachmentMismatch) {
			return w.ExpireFile(ctx, place.WorkspaceID, a.File.ID, now, true)
		}
		if refusal != nil {
			return refusal
		}
		a.File.CompletedAt, a.File.ObjectKey = &now, key
		if err := w.CompleteFile(ctx, a.File); err != nil {
			return err
		}
		if place.Kind != ItemAttachment {
			return nil
		}
		return uc.Items.recordItemActivity(ctx, w, ItemAttached, place.item, sender.actor, []FieldChange{{Field: AttachmentsField, After: NamedReference{a.ID, a.Name}}})
	})
	if err != nil {
		return Attachment{}, err
	}
	if !a.File.complete() {
		return Attachment{}, refusal
	}
	return a, nil
}

// removeLeftovers removes the objects that settle left without a use: the upload of a
// complete or refused file, and a copy that did not become the file. When err leaves open
// whether the copy did, it stays.
func (uc AttachmentUsecase) removeLeftovers(ctx context.Context, f StoredFile, copied string, settled Attachment, err error) {
	var failure Failure
	if err != nil && !errors.As(err, &failure) {
		return
	}
	var unused []string
	if err == nil || errors.Is(err, AttachmentMismatch) {
		unused = append(unused, f.uploadKey())
	}
	if copied != "" && copied != settled.File.ObjectKey {
		unused = append(unused, copied)
	}
	uc.removeUnused(ctx, f.ID, unused...)
}

// removeUnused removes objects of the file with fileID that nobody needs. A failure only
// reaches the log, because the cleanup removes what stays.
func (uc AttachmentUsecase) removeUnused(ctx context.Context, fileID string, keys ...string) {
	ctx, cancel := context.WithTimeout(ctx, storageAnswerTimeout)
	defer cancel()
	for _, key := range keys {
		if err := uc.Files.Delete(ctx, key); err != nil {
			uc.Logger.WarnContext(ctx, "an object without a use stays in the storage", "file_id", fileID, "error", err)
		}
	}
}
