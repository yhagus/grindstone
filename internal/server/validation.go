package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	validatev1 "buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"buf.build/go/protovalidate"
	"github.com/go-kratos/kratos/v3/middleware"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type violations map[string][]string

func (v violations) Error() string            { return "Validation failed" }
func (v violations) add(path, message string) { v[path] = append(v[path], message) }

type detail struct {
	Field  string   `json:"field"`
	Errors []string `json:"errors"`
	// Code is only set for WORK_ITEM_EDITS_REFUSED, where it is the failure of one work item.
	Code string `json:"errorCode,omitempty"`
	// Requirement is only set for TRANSITION_REQUIREMENTS_UNMET.
	Requirement *unmetRequirement `json:"requirement,omitempty"`
	// UnfinishedSubItems are set when these need to be finished or accepted.
	UnfinishedSubItems *knownItems `json:"unfinishedSubItems,omitempty"`
	// ConflictingItems are set for WORK_ITEM_IN_ACTIVE_CYCLE.
	ConflictingItems *knownItems `json:"conflictingItems,omitempty"`
}

type knownItems struct {
	Items       []knownItem `json:"items"`
	Total       int         `json:"total"`
	HiddenCount int         `json:"hiddenCount"`
}

type knownItem struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Title string `json:"title"`
}

type unmetRequirement struct {
	ID   string `json:"id,omitempty"`
	Kind string `json:"kind"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
	// ApprovalState is only set for the kind approval.
	ApprovalState string `json:"approvalState,omitempty"`
	IsHidden      bool   `json:"isHidden"`
}

func comparePaths(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	return slices.CompareFunc(left, right, func(x, y string) int {
		i, e := strconv.Atoi(x)
		j, f := strconv.Atoi(y)
		if e == nil && f != nil {
			return -1
		}
		if e != nil && f == nil {
			return 1
		}
		if e == nil && f == nil && i != j {
			if i < j {
				return -1
			}
			return 1
		}
		return strings.Compare(x, y)
	})
}

func (v violations) details() []detail {
	result := make([]detail, 0, len(v))
	for path, messages := range v {
		result = append(result, detail{Field: path, Errors: messages})
	}
	slices.SortFunc(result, func(a, b detail) int { return comparePaths(a.Field, b.Field) })
	return result
}

// Carry binding failures through path binding so validation can report all fields at once.
type bindingKey struct{}

func recordFailures(r *http.Request, v violations) error {
	if len(v) > 0 {
		*r = *r.WithContext(context.WithValue(r.Context(), bindingKey{}, v))
	}
	return nil
}

func validate(next middleware.Handler) middleware.Handler {
	return func(ctx context.Context, req any) (any, error) {
		msg := req.(proto.Message)
		failures, _ := ctx.Value(bindingKey{}).(violations)
		if failures == nil {
			failures = violations{}
		}
		if err := requirePathIDs(ctx); err != nil {
			return nil, err
		}
		prepare(msg.ProtoReflect())
		if err := protovalidate.Validate(msg); err != nil {
			var ve *protovalidate.ValidationError
			if !errors.As(err, &ve) {
				return nil, err
			}

			for _, v := range ve.Violations {
				path := fieldPath(msg.ProtoReflect().Descriptor(), v.Proto.GetField().GetElements())
				failures.add(strings.Join(path, "."), v.Proto.GetMessage())
			}
		}
		if len(failures) > 0 {
			return nil, failures
		}
		return next(ctx, req)
	}
}

// positionedLists are the list wrappers whose entries a refusal names one by one. Any other is refused as a
// whole.
var positionedLists = []protoreflect.FullName{"api.workspace.v1.IntakeQuestions"}

// fieldPath returns the path of a field in a request that starts with desc, as a client writes it. A list
// wrapper is a bare array there.
func fieldPath(desc protoreflect.MessageDescriptor, elements []*validatev1.FieldPathElement) []string {
	var path []string
	for _, el := range elements {
		fd := desc.Fields().ByNumber(protoreflect.FieldNumber(el.GetFieldNumber()))
		if fd == nil {
			break
		}
		if !listWrapper(desc) {
			path = append(path, fd.JSONName())
		}
		desc = fd.Message()
		if desc == nil || listWrapper(desc) && !slices.Contains(positionedLists, desc.FullName()) {
			break
		}
		if el.HasIndex() {
			path = append(path, strconv.FormatUint(el.GetIndex(), 10))
		}
	}
	return path
}

// A single repeated values field gives updates native list presence in Protobuf.
func listWrapper(desc protoreflect.MessageDescriptor) bool {
	fields := desc.Fields()
	return fields.Len() == 1 && fields.Get(0).Name() == "values" && fields.Get(0).IsList()
}

func normalize(msg protoreflect.Message) {
	msg.Range(func(fd protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		switch {
		case fd.IsMap():
			return true
		case fd.IsList():
			list := value.List()
			switch {
			case fd.Message() != nil:
				for i := 0; i < list.Len(); i++ {
					normalize(list.Get(i).Message())
				}
			case fd.FullName() == "api.settings.v1.EmailDomains.values":
				for i := 0; i < list.Len(); i++ {
					list.Set(i, protoreflect.ValueOfString(strings.ToLower(strings.TrimSpace(list.Get(i).String()))))
				}
			}
		case fd.Message() != nil:
			normalize(value.Message())
		case fd.Kind() == protoreflect.StringKind:
			switch fd.Name() {
			case "email", "owner_email":
				msg.Set(fd, protoreflect.ValueOfString(strings.ToLower(strings.TrimSpace(value.String()))))
			case "name", "inverse_name", "list_name", "label", "title", "description", "body", "message", "search", "query":
				msg.Set(fd, protoreflect.ValueOfString(strings.TrimSpace(value.String())))
			}
		}
		return true
	})
}

// requirePathIDs returns badRequest unless every ID in the path of the request is a
// UUID. The rules of the Protobuf message check an ID elsewhere, on its field.
func requirePathIDs(ctx context.Context) error {
	r, ok := khttp.RequestFromServerContext(ctx)
	if !ok {
		return nil
	}
	for name, value := range mux.Vars(r) {
		if (name == "id" || strings.HasSuffix(name, "_id")) && (len(value) != 36 || uuid.Validate(value) != nil) {
			return badRequest
		}
	}
	return nil
}

// Apply defaults only to absent fields. Explicit zeroes must reach Protovalidate.
func prepare(msg protoreflect.Message) {
	fields := msg.Descriptor().Fields()
	for name, n := range map[protoreflect.Name]int32{"page": 1, "limit": 20} {
		if fd := fields.ByName(name); fd != nil && fd.Kind() == protoreflect.Int32Kind && fd.HasPresence() && !msg.Has(fd) {
			msg.Set(fd, protoreflect.ValueOfInt32(n))
		}
	}
	normalize(msg)
}
