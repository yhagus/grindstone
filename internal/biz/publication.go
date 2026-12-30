package biz

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// PublicationKind tells what somebody published. A new kind needs
//
//   - a column in the table publications and an entry in publishedKinds in the data package, which says when a link leads to it.
//     What it lets the public see needs columns too if others than the publishers can change it, as InsertPublication,
//     WithdrawPublication and the Accept methods there store it.
//   - a case in notePublication there, so that open views learn of it.
//   - a permission in the catalog, the rules about who holds it for publicationStates, and the calls of publish and withdraw
//     with their audit events.
//   - a reading of its own that begins with requirePublic, or with lockPublic if it takes something, and its public operations.
type PublicationKind string

const (
	// PagePublication is the publication of one page.
	PagePublication PublicationKind = "page"
	// ViewPublication is the publication of one saved view, whatever its layout is.
	ViewPublication PublicationKind = "view"
	// FormPublication is the publication of one intake form, through which readers also send requests.
	FormPublication PublicationKind = "intake_form"
)

// PublishedResource names something that members can publish.
type PublishedResource struct {
	Kind PublicationKind
	ID   string
}

func (p Page) published() PublishedResource { return PublishedResource{PagePublication, p.ID} }

// Publication lets everybody who has its token read one resource, while public sharing is on. It ends
// with its withdrawal, and publishing the resource again makes another one.
type Publication struct {
	ID, WorkspaceID string
	Of              PublishedResource
	// Token is the secret in the link, and empty after the withdrawal. Whoever has it can read the resource, so keep it
	// out of the log and of the audit trail.
	Token string
	// AudienceID is what decided at that moment who may open the resource. For a page it is the one of its
	// PageAudience, for a view the nearest private project or restricted folder, and for a form its project
	// while that is private. It is empty when the roles above did.
	AudienceID string
	// PlaceAudienceID is, for a page alone, the nearest private project or restricted folder of that moment, whatever
	// AudienceID is. It is empty without one, and only for storing.
	PlaceAudienceID string
	// View is what somebody with the right to publish let the public see of a view. It is nil for anything
	// else and once the publication is withdrawn. The data package compares it in Holds.
	View *PublishedShape
	// PublishedBy and WithdrawnBy are empty once the accounts are deleted.
	PublishedBy, WithdrawnBy NamedReference
	PublishedAt              time.Time
	// WithdrawnAt is nil while the publication is there.
	WithdrawnAt *time.Time
	// Holds reports whether the resource can still be read through the publication, apart from
	// public sharing. A resource in the Trash cannot, and neither can a view or a form that somebody changed
	// who may not publish it, a view that lost a custom field, or a form that takes no requests.
	Holds bool
}

// PublishedShape is the part of a SavedView that decides what readers get.
type PublishedShape struct {
	Layout ViewLayout
	// Definition has no Options, which only say how to draw the columns.
	Definition SavedViewDefinition
}

// sharingReader reads the switch of the installation.
type sharingReader interface {
	// PublicSharing reports whether the installation lets anybody read without an account.
	PublicSharing(ctx context.Context) (enabled bool, err error)
}

// publicationReader reads what is published now.
type publicationReader interface {
	sharingReader
	// Publications returns those of the resources of one kind that are not withdrawn, by the ID of the resource.
	Publications(ctx context.Context, workspaceID string, kind PublicationKind, ids []string) (map[string]Publication, error)
}

// publicationWriter changes publications inside one transaction, with the workspace locked.
type publicationWriter interface {
	publicationReader
	// InsertPublication stores p, whose resource has no other one that is not withdrawn.
	InsertPublication(ctx context.Context, p Publication) error
	// WithdrawPublication stores WithdrawnBy and WithdrawnAt of p and forgets its token.
	WithdrawPublication(ctx context.Context, p Publication) error
}

// maxPublicationHistory is how many publications of a resource a history tells about.
const maxPublicationHistory = 100

// publicationHistoryReader reads what was ever published.
type publicationHistoryReader interface {
	// PublicationsOf returns the last limit publications of one resource, the latest first.
	PublicationsOf(ctx context.Context, workspaceID string, of PublishedResource, limit int) ([]Publication, error)
}

// PublicationState is what somebody who may view a resource knows about its publication.
type PublicationState struct {
	// SharingEnabled reports whether the installation lets anybody in at all.
	SharingEnabled bool
	// Current is nil unless the resource is published. It has the token only for whoever MayWithdraw.
	Current *Publication
	// MayPublish and MayWithdraw are the rights of the viewer. Other things can stand in the way.
	MayPublish, MayWithdraw bool
}

// Open reports whether the link lets readers in now.
func (s PublicationState) Open() bool {
	return s.SharingEnabled && s.Current != nil && s.Current.Holds
}

// newPublicationState describes a resource to somebody. current is nil unless it is published. mayWithdraw says
// whether they may end a publication.
func newPublicationState(sharing bool, current *Publication, mayPublish, mayWithdraw bool) PublicationState {
	state := PublicationState{SharingEnabled: sharing, MayPublish: mayPublish, MayWithdraw: mayWithdraw && current != nil}
	if current != nil {
		shown := *current
		if !state.MayWithdraw {
			shown.Token = ""
		}
		state.Current = &shown
	}
	return state
}

// publishable is a resource for publicationStates, as somebody finds it.
type publishable struct {
	ID string
	// MayPublish and MayWithdraw are the rights of whoever asks.
	MayPublish, MayWithdraw bool
	// Closed is set when something keeps readers out that Publication.Holds does not know.
	Closed bool
}

// publicationStates returns what somebody knows about the publications of resources of one kind, by the ID of the resource.
func publicationStates(ctx context.Context, r publicationReader, workspaceID string, kind PublicationKind, resources []publishable) (map[string]PublicationState, error) {
	enabled, err := r.PublicSharing(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(resources))
	for i, resource := range resources {
		ids[i] = resource.ID
	}
	published, err := r.Publications(ctx, workspaceID, kind, ids)
	if err != nil {
		return nil, err
	}
	states := make(map[string]PublicationState, len(resources))
	for _, resource := range resources {
		var current *Publication
		if found, is := published[resource.ID]; is {
			found.Holds = found.Holds && !resource.Closed
			current = &found
		}
		states[resource.ID] = newPublicationState(enabled, current, resource.MayPublish, resource.MayWithdraw)
	}
	return states, nil
}

// publish makes a publication of p.Of in p.WorkspaceID by the actor, who has the right to. One
// that holds stays as it is, so a repeated request changes nothing. One that does not is withdrawn first. publish
// returns PublicSharingDisabled while nobody could read it. The switch is not locked: turning it off
// meanwhile closes the link anyway.
func publish(ctx context.Context, w publicationWriter, actor Actor, p Publication) error {
	enabled, err := w.PublicSharing(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return PublicSharingDisabled
	}
	published, err := w.Publications(ctx, p.WorkspaceID, p.Of.Kind, []string{p.Of.ID})
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if former, found := published[p.Of.ID]; found {
		if former.Holds {
			return nil
		}
		former.WithdrawnBy.ID, former.WithdrawnAt = actor.UserID, &now
		if err := w.WithdrawPublication(ctx, former); err != nil {
			return err
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	p.ID, p.PublishedBy.ID, p.PublishedAt = id.String(), actor.UserID, now
	p.Token, _ = NewOpaqueToken()
	return w.InsertPublication(ctx, p)
}

// withdraw ends the publication of the resource, if there is one. It asks neither for the switch nor
// whether the publication holds, so that every link can be ended at any time.
func withdraw(ctx context.Context, w publicationWriter, actor Actor, workspaceID string, of PublishedResource) error {
	published, err := w.Publications(ctx, workspaceID, of.Kind, []string{of.ID})
	if err != nil {
		return err
	}
	current, found := published[of.ID]
	if !found {
		return nil
	}
	now := time.Now().UTC()
	current.WithdrawnBy.ID, current.WithdrawnAt = actor.UserID, &now
	return w.WithdrawPublication(ctx, current)
}

// PublicationAction is what somebody did with a publication.
type PublicationAction string

const (
	// Published is the start of a publication.
	Published PublicationAction = "published"
	// Withdrawn is its end, by hand or by another publication of the same resource.
	Withdrawn PublicationAction = "withdrawn"
)

// PublicationEntry says that somebody published or withdrew a resource.
type PublicationEntry struct {
	Action PublicationAction
	At     time.Time
	// By is empty once the account is deleted.
	By NamedReference
}

// publicationHistory returns what happened to one resource, the latest first. publications has the same order.
func publicationHistory(publications []Publication) []PublicationEntry {
	var history []PublicationEntry
	for _, p := range publications {
		if p.WithdrawnAt != nil {
			history = append(history, PublicationEntry{Withdrawn, *p.WithdrawnAt, p.WithdrawnBy})
		}
		history = append(history, PublicationEntry{Published, p.PublishedAt, p.PublishedBy})
	}
	return history
}

// publicReader reads what decides whether somebody without an account may read a resource.
type publicReader interface {
	sharingReader
	// PublicationWithToken returns the publication of the kind that has the token and holds, or NotFound.
	PublicationWithToken(ctx context.Context, kind PublicationKind, token string) (Publication, error)
}

// requirePublic returns the publication to which the token leads now. Everything that somebody without an account
// reads asks here in the snapshot that it shows, for each request. The answer is NotFound whatever stands in the
// way, so nobody learns whether something is there: public sharing that is off, a token that nobody issued, a
// withdrawal, or a resource that nobody can read any more.
func requirePublic(ctx context.Context, r publicReader, kind PublicationKind, token string) (Publication, error) {
	enabled, err := r.PublicSharing(ctx)
	if err != nil {
		return Publication{}, err
	}
	if !enabled || !storable(token) {
		return Publication{}, NotFound
	}
	return r.PublicationWithToken(ctx, kind, token)
}

// publicLocker keeps the two gates of a publication as they are while somebody without an account changes something.
type publicLocker interface {
	publicReader
	// LockPublicSharing keeps the switch of the installation as it is until the transaction ends.
	LockPublicSharing(ctx context.Context) error
	// LockPublicWorkspace locks the workspace with id, which is that of a publication. It returns NotFound when it is
	// gone.
	LockPublicWorkspace(ctx context.Context, id string) error
}

// lockPublic is requirePublic for a change, and takes the place of LockForChange. A withdrawal, an edit of the resource and
// the end of public sharing take effect wholly before the change or after it, so none of them has happened when it is stored.
func lockPublic(ctx context.Context, w publicLocker, kind PublicationKind, token string) (Publication, error) {
	if err := w.LockPublicSharing(ctx); err != nil {
		return Publication{}, err
	}
	// Nobody without a link that works holds up the workspace.
	p, err := requirePublic(ctx, w, kind, token)
	if err != nil {
		return Publication{}, err
	}
	if err := w.LockPublicWorkspace(ctx, p.WorkspaceID); err != nil {
		return Publication{}, err
	}
	return requirePublic(ctx, w, kind, token)
}
