package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// maxActiveIntakeForms is how many forms of a project a new one can join. Archived ones do not
// count, and a restored one always has room.
const maxActiveIntakeForms = 200

// maxListedIntakeForms is how many forms a list has. Restored ones can exceed maxActiveIntakeForms.
const maxListedIntakeForms = 500

// AttachmentRule says whether the requests through a form have files.
type AttachmentRule string

const (
	// NoAttachments takes no files.
	NoAttachments AttachmentRule = "none"
	// OptionalAttachments takes files.
	OptionalAttachments AttachmentRule = "optional"
	// RequiredAttachments takes no request without a file.
	RequiredAttachments AttachmentRule = "required"
)

// IntakeForm is what a project asks of those who send it a request. IDs are written as
// PostgreSQL returns them.
type IntakeForm struct {
	ID, WorkspaceID, ProjectID, Name, Description string
	// ListID is the destination, empty once it is purged. It can be in the Trash.
	ListID string
	// Questions are in their order.
	Questions   []IntakeQuestion
	Attachments AttachmentRule
	// ArchivedAt is nil unless the form is set aside. Its requests stay as they are.
	ArchivedAt *time.Time
	CreatedAt  time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// IntakeQuestion is one question of a form.
type IntakeQuestion struct {
	// ID names the question in answers.
	ID string
	// FieldID is the custom field that the answer is for, or empty for a question of the form
	// alone.
	FieldID string
	// Type and Config are those of the field, if there is one, as they are now.
	Type        FieldType
	Config      FieldConfig
	Label, Help string
	Required    bool
	// Default is the answer of a request that does not name the question, as value returned
	// it. It can have stopped being valid since.
	Default FieldValue
}

// value returns raw in the form to store, as CustomField.value does.
func (q IntakeQuestion) value(ctx context.Context, raw FieldValue) (FieldValue, error) {
	return CustomField{Type: q.Type, Config: q.Config}.value(ctx, raw, fieldReferences{})
}

// askable reports whether a form can ask for a value of type t. It cannot for users and work
// items, because naming them would show the author what they may not see otherwise.
func (t FieldType) askable() bool { return t != UserField && t != UsersField && t != WorkItemsField }

// requireUnarchived returns IntakeFormArchived when f is set aside.
func (f IntakeForm) requireUnarchived() error {
	if f.ArchivedAt != nil {
		return IntakeFormArchived
	}
	return nil
}

// AskedQuestion is a question of a form as it counts now.
type AskedQuestion struct {
	// The Default is valid, or nil for none.
	IntakeQuestion
	// Asked is false while the destination goes without the custom field.
	Asked bool
}

// ReachedIntakeForm is a form as one user finds it.
type ReachedIntakeForm struct {
	IntakeForm
	// Destination is empty for a user who does not reach the list, and while it is not there.
	Destination NamedReference
	// Shown are the questions that the user may know: all for whoever reviews requests or manages
	// forms, and otherwise those that are asked.
	Shown []AskedQuestion
	// Open reports whether the form takes requests.
	Open bool
	// Publication says who can send requests without an account.
	Publication PublicationState
}

// intakeFormReader reads the forms of a project and what decides access to them.
type intakeFormReader interface {
	fieldPlaceReader
	navigationReader
	publicationReader
	// IntakeForms returns up to limit forms of the project by name. They are those that were archived last, or
	// the newest of all others.
	IntakeForms(ctx context.Context, workspaceID, projectID string, archived bool, limit int) ([]IntakeForm, error)
	// IntakeForm returns the form with id of the project, or NotFound.
	IntakeForm(ctx context.Context, workspaceID, projectID, id string) (IntakeForm, error)
	// IntakeFormProject returns the ID of the project of the form with id, or NotFound.
	IntakeFormProject(ctx context.Context, workspaceID, id string) (string, error)
	// ProjectLists returns the lists of the project with ids that are not in the Trash, in any order.
	ProjectLists(ctx context.Context, workspaceID, projectID string, ids []string) ([]Node, error)
	placedActivationReader
}

// intakePermissions are those that let somebody find the forms of a project.
var intakePermissions = []string{SubmitIntake, ViewIntake, ManageIntake}

// intakeProject returns what the user learns of p, which they do not reach, when they may use its intake: what
// names it and what they may do there. Whoever finds the forms of a project needs that much to come to them.
func (s AccessState) intakeProject(userID string, catalog WorkspaceCatalog, p Project) (_ ReachedProject, uses bool) {
	decision := s.Decide(userID, p.ID)
	if !slices.ContainsFunc(intakePermissions, decision.Allows) {
		return ReachedProject{}, false
	}
	permissions := slices.DeleteFunc(catalog.unconditional(decision, Resource{Kind: ProjectResource, ID: p.ID, ScopeID: p.ID}), func(name string) bool {
		return name != TriageIntake && name != PublishIntake && !slices.Contains(intakePermissions, name)
	})
	return ReachedProject{Project: Project{ID: p.ID, WorkspaceID: p.WorkspaceID, Name: p.Name, Identifier: p.Identifier, Icon: p.Icon, Private: p.Private,
		FeatureSettings: p.FeatureSettings, ArchivedAt: p.ArchivedAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}, Permissions: permissions, Limited: true}, true
}

// requireIntake returns the decision for the actor in the project. It returns NotFound unless they
// reach the project or hold one of intakePermissions there, and Forbidden unless they hold one of
// permissions.
func requireIntake(ctx context.Context, r accessReader, actor Actor, workspaceID, projectID string, permissions ...string) (Decision, error) {
	state, err := r.ActorAccess(ctx, actor, workspaceID, projectID)
	if err != nil {
		return Decision{}, err
	}
	decision := state.Decide(actor.UserID, projectID)
	switch {
	case slices.ContainsFunc(permissions, decision.Allows):
		return decision, nil
	case decision.Reaches() || slices.ContainsFunc(intakePermissions, decision.Allows):
		return Decision{}, Forbidden
	default:
		return Decision{}, NotFound
	}
}

// intakeDestination is what the list of a form says about it.
type intakeDestination struct {
	list Node
	// found is false while the list is in the Trash and after its purge.
	found bool
	// fields are the custom fields that count in the list, by ID.
	fields map[string]bool
}

// findIntakeDestination returns the destination with the ID of a list of the project.
func findIntakeDestination(ctx context.Context, r fieldPlaceReader, p Project, listID string) (intakeDestination, error) {
	if listID == "" {
		return intakeDestination{}, nil
	}
	place, err := findItemPlace(ctx, r, p.WorkspaceID, listID)
	if errors.Is(err, NotFound) {
		return intakeDestination{}, nil
	}
	if err != nil || place.project.ID != p.ID {
		return intakeDestination{}, err
	}
	activations, err := readActivations(ctx, r, place.fields())
	if err != nil {
		return intakeDestination{}, err
	}
	return newIntakeDestination(place.list, activations), nil
}

// newIntakeDestination returns the destination that list is with the entries that count there.
func newIntakeDestination(list Node, activations placedActivations) intakeDestination {
	fields := map[string]bool{}
	for _, c := range activations.effective() {
		fields[c.Field.ID] = c.Enabled
	}
	return intakeDestination{list: list, found: true, fields: fields}
}

// intakeDestinations returns the destinations of forms of the project, by the ID of the list, as far as the forms ask for the
// fields there. It leaves out a list that findIntakeDestination does not find.
func intakeDestinations(ctx context.Context, r intakeFormReader, p Project, forms []IntakeForm) (map[string]intakeDestination, error) {
	var listIDs, fieldIDs []string
	for _, f := range forms {
		listIDs = append(listIDs, named(f.ListID)...)
		for _, q := range f.Questions {
			fieldIDs = append(fieldIDs, named(q.FieldID)...)
		}
	}
	if len(listIDs) == 0 {
		return nil, nil
	}
	lists, err := r.ProjectLists(ctx, p.WorkspaceID, p.ID, canonicalIDs(listIDs))
	if err != nil {
		return nil, err
	}
	activations := map[string][]FieldActivation{}
	if len(fieldIDs) > 0 {
		if activations, err = r.FieldActivationsAt(ctx, p.WorkspaceID, canonicalIDs(append(listIDs, p.ID)), canonicalIDs(fieldIDs)); err != nil {
			return nil, err
		}
	}
	destinations := make(map[string]intakeDestination, len(lists))
	for _, list := range lists {
		destinations[list.ID] = newIntakeDestination(list, placedActivations{project: activations[p.ID], list: activations[list.ID]})
	}
	return destinations, nil
}

// asks reports whether a form with the destination asks q.
func (d intakeDestination) asks(q IntakeQuestion) bool { return q.FieldID == "" || d.fields[q.FieldID] }

// questions returns those of f as they count now.
func (d intakeDestination) questions(ctx context.Context, f IntakeForm) ([]AskedQuestion, error) {
	questions := make([]AskedQuestion, len(f.Questions))
	for i, q := range f.Questions {
		var err error
		if q.Default, err = q.value(ctx, q.Default); errors.Is(err, InvalidFieldValue) {
			q.Default = nil
		} else if err != nil {
			return nil, err
		}
		questions[i] = AskedQuestion{IntakeQuestion: q, Asked: d.asks(q)}
	}
	return questions, nil
}

// requireOpenIntake returns the list with listID, which a form of p names or named, if requests can come through the form now.
// Otherwise it returns, in this order, ProjectArchived, IntakeFormArchived and IntakeDestinationUnavailable.
func requireOpenIntake(ctx context.Context, r fieldPlaceReader, p Project, f IntakeForm, listID string) (intakeDestination, error) {
	if err := p.requireActive(); err != nil {
		return intakeDestination{}, err
	}
	if err := f.requireUnarchived(); err != nil {
		return intakeDestination{}, err
	}
	d, err := findIntakeDestination(ctx, r, p, listID)
	if err == nil && !d.found {
		err = IntakeDestinationUnavailable
	}
	return d, err
}

// reachIntakeForms returns forms of the project as the actor, for whom rights is the decision there,
// finds them.
func reachIntakeForms(ctx context.Context, r intakeFormReader, actor Actor, p Project, rights Decision, forms ...IntakeForm) ([]ReachedIntakeForm, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, p.WorkspaceID)
	if err != nil {
		return nil, err
	}
	publications, err := rights.formPublications(ctx, r, p.WorkspaceID, forms)
	if err != nil {
		return nil, err
	}
	reviews := rights.Allows(ViewIntake) || rights.Allows(ManageIntake)
	destinations, err := intakeDestinations(ctx, r, p, forms)
	if err != nil {
		return nil, err
	}
	reached := make([]ReachedIntakeForm, len(forms))
	for i, f := range forms {
		d := destinations[f.ListID]
		reached[i] = ReachedIntakeForm{IntakeForm: f, Open: d.found && f.ArchivedAt == nil && p.requireActive() == nil, Publication: publications[f.ID]}
		if d.found && state.Decide(actor.UserID, d.list.ScopeID()).Reaches() {
			reached[i].Destination = NamedReference{d.list.ID, d.list.Name}
		}
		questions, err := d.questions(ctx, f)
		if err != nil {
			return nil, err
		}
		if !reviews {
			questions = slices.DeleteFunc(questions, func(q AskedQuestion) bool { return !q.Asked })
		}
		reached[i].Shown = questions
	}
	return reached, nil
}

// readIntakeForm returns the form with id as the actor finds it. It fails as requireIntake does.
func readIntakeForm(ctx context.Context, r intakeFormReader, actor Actor, workspaceID, projectID, id string) (ReachedIntakeForm, error) {
	p, err := r.Project(ctx, workspaceID, projectID)
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	rights, err := requireIntake(ctx, r, actor, workspaceID, p.ID, intakePermissions...)
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	f, err := r.IntakeForm(ctx, workspaceID, p.ID, id)
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	reached, err := reachIntakeForms(ctx, r, actor, p, rights, f)
	if err != nil {
		return ReachedIntakeForm{}, err
	}
	return reached[0], nil
}

// chooseIntakeDestination returns the list with id for a form of the project. It returns
// UnavailableDestination unless the project has it and the actor reaches it.
func chooseIntakeDestination(ctx context.Context, r fieldPlaceReader, actor Actor, p Project, id string) (intakeDestination, error) {
	d, err := findIntakeDestination(ctx, r, p, id)
	if err != nil {
		return intakeDestination{}, err
	}
	if !d.found {
		return intakeDestination{}, UnavailableDestination
	}
	_, err = requireReached(ctx, r, actor, p.WorkspaceID, d.list.ScopeID())
	if errors.Is(err, NotFound) {
		err = UnavailableDestination
	}
	return d, err
}

// arrangeQuestions returns questions in the form to store, for a form that had former and has the
// destination d. It returns a RefusedEntry for the first one that is wrong: with
// UnknownIntakeQuestion for an ID that former lacks or that comes twice, AmbiguousIntakeQuestion
// unless it has either a type or a field, UnavailableQuestionField for a field that the list goes
// without, that comes twice, whose type is not askable or that is new and that the actor may not view,
// with what FieldType.configured returns, and with InvalidFieldValue for the default.
func arrangeQuestions(ctx context.Context, r fieldActivationReader, actor Actor, d intakeDestination, former, questions []IntakeQuestion) ([]IntakeQuestion, error) {
	place := FieldPlace{WorkspaceID: d.list.WorkspaceID, ProjectID: d.list.ProjectID, ListID: d.list.ID, ScopeID: d.list.ScopeID()}
	known, err := knownFields(ctx, r, actor, place)
	if err != nil {
		return nil, err
	}
	defined, err := r.CustomFields(ctx, place.WorkspaceID)
	if err != nil {
		return nil, err
	}
	all := fieldsByID(defined)
	for _, q := range former {
		if q.FieldID != "" {
			known[q.FieldID] = all[q.FieldID]
		}
	}
	arranged, named, bound := make([]IntakeQuestion, len(questions)), map[string]bool{}, map[string]bool{}
	for i, q := range questions {
		refuse := func(err error) ([]IntakeQuestion, error) {
			return nil, RefusedEntry{IntakeQuestionEntry, i, err}
		}
		var before IntakeQuestion
		if q.ID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			q.ID = id.String()
		} else {
			q.ID = strings.ToLower(q.ID)
			at := slices.IndexFunc(former, func(f IntakeQuestion) bool { return f.ID == q.ID })
			if at < 0 || named[q.ID] {
				return refuse(UnknownIntakeQuestion)
			}
			before = former[at]
		}
		named[q.ID] = true
		if q.FieldID != "" {
			q.FieldID = strings.ToLower(q.FieldID)
			if q.Type != "" || !q.Config.empty() {
				return refuse(AmbiguousIntakeQuestion)
			}
			field, found := known[q.FieldID]
			if !found || !d.asks(q) || !field.Type.askable() || bound[q.FieldID] {
				return refuse(UnavailableQuestionField)
			}
			bound[q.FieldID] = true
			q.Type, q.Config = field.Type, field.Config
		} else {
			if q.Type == "" {
				return refuse(AmbiguousIntakeQuestion)
			}
			options := FieldConfig{}
			if before.FieldID == "" {
				options = before.Config
			}
			if q.Config, err = q.Type.configured(q.Config, options); err != nil {
				return refuse(err)
			}
		}
		if q.Default, err = q.value(ctx, q.Default); errors.Is(err, InvalidFieldValue) {
			return refuse(err)
		} else if err != nil {
			return nil, err
		}
		arranged[i] = q
	}
	return arranged, nil
}

// empty reports whether c leaves everything open.
func (c FieldConfig) empty() bool {
	return len(c.Options) == 0 && c.Currency == "" && c.Decimals == nil && c.Min == "" && c.Max == ""
}

// requireAsked returns a RefusedEntry with UnavailableQuestionField for the first of questions
// whose field d goes without.
func (d intakeDestination) requireAsked(questions []IntakeQuestion) error {
	i := slices.IndexFunc(questions, func(q IntakeQuestion) bool { return !d.asks(q) })
	if i < 0 {
		return nil
	}
	return RefusedEntry{IntakeQuestionEntry, i, UnavailableQuestionField}
}

// IntakeFormReader reads forms and what decides access to them at one moment.
type IntakeFormReader interface {
	memberWorkspaceReader
	intakeFormReader
	publicationHistoryReader
}

// IntakeFormWriter changes forms inside one transaction, with the workspace locked.
type IntakeFormWriter interface {
	peopleLocker
	intakeFormReader
	publicationWriter
	// AcceptPublishedForm stores that p, which is one of a form, lets the public have the form as it is now.
	AcceptPublishedForm(ctx context.Context, p Publication) error
	// CountIntakeForms returns how many forms of the project are not archived.
	CountIntakeForms(ctx context.Context, workspaceID, projectID string) (int, error)
	// InsertIntakeForm stores f, which is not archived.
	InsertIntakeForm(ctx context.Context, f IntakeForm) error
	// UpdateIntakeForm stores everything about f but its archiving and makes its UpdatedAt later.
	UpdateIntakeForm(ctx context.Context, f IntakeForm) error
	// ArchiveIntakeForm stores since when f is set aside, nil for not at all, and makes its
	// UpdatedAt later.
	ArchiveIntakeForm(ctx context.Context, f IntakeForm, since *time.Time) error
}

// IntakeFormRepo stores the forms of projects.
type IntakeFormRepo interface {
	// WithIntakeFormReader runs fn on one snapshot of the database.
	WithIntakeFormReader(context.Context, func(IntakeFormReader) error) error
	WithIntakeFormTransaction(context.Context, func(IntakeFormWriter) error) error
}
