package migration_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"grindstone/internal/conf"
	"grindstone/tests/support"
)

// shape describes one JSON value a client sends or receives.
type shape struct {
	kind     string // JSON Schema type
	format   string
	enum     []string
	nullable bool
	items    *shape
	fields   map[string]shape // a name ending in "?" may be absent
	values   *shape           // of every other key, for an object with keys that clients choose
	// again names the published definition of a shape that contains itself, which is checked
	// where it begins.
	again string
}

func object(fields map[string]shape) *shape { return &shape{kind: "object", fields: fields} }
func mapOf(values shape) shape              { return shape{kind: "object", values: &values} }
func arrayOf(item shape) shape              { return shape{kind: "array", items: &item} }
func oneOf(values ...string) shape          { return shape{kind: "string", enum: values} }

// The bodies of the HTTP contract, written by hand. Never derive them from the
// API description or the Protobuf types: the test compares both with these.
var (
	text            = shape{kind: "string"}
	nullableText    = shape{kind: "string", nullable: true}
	email           = shape{kind: "string", format: "email"}
	id              = shape{kind: "string", format: "uuid"}
	instant         = shape{kind: "string", format: "date-time"}
	nullableInstant = shape{kind: "string", format: "date-time", nullable: true}
	integer         = shape{kind: "integer"}
	decimalNumber   = shape{kind: "number", format: "double"}
	boolean         = shape{kind: "boolean"}
	anyValue        = shape{nullable: true} // of any JSON type

	permissions = arrayOf(oneOf(
		"users:read", "users:create", "users:update", "users:delete",
		"roles:read", "roles:create", "roles:update", "roles:delete",
		"sessions:read", "sessions:revoke", "settings:read", "settings:update",
		"invitations:read", "invitations:create", "invitations:revoke",
		"workspaces:read", "workspaces:create", "storage:read", "audit:export",
	))
	identityType   = oneOf("administrator", "staff")
	activeIdentity = oneOf("", "administrator", "staff") // empty before a choice
	userRoles      = arrayOf(*object(map[string]shape{"id": id, "name": text}))
	userView       = object(map[string]shape{
		"id": id, "email": email, "name": text, "emailVerified": boolean,
		"roles": userRoles, "permissions": permissions, "createdAt": instant, "updatedAt": instant,
		"identities":     arrayOf(*object(map[string]shape{"identityType": identityType, "enabled": boolean, "roles": userRoles})),
		"activeIdentity": activeIdentity, "availableIdentities": arrayOf(identityType),
	})
	roleView = object(map[string]shape{
		"id": id, "name": text, "description": text, "permissions": permissions,
		"isSystem": boolean, "createdAt": instant, "updatedAt": instant,
	})
	sessionViews = arrayOf(*object(map[string]shape{
		"id": id, "userAgent": nullableText, "ip": nullableText, "createdAt": instant,
		"lastUsedAt": instant, "expiresAt": instant, "current": boolean,
		"provider": text, "activeIdentity": activeIdentity,
	}))
	userSessionPage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "userAgent": nullableText, "ip": nullableText, "createdAt": instant,
			"lastUsedAt": instant, "expiresAt": instant, "current": boolean,
			"provider": text, "activeIdentity": activeIdentity,
			"user": *object(map[string]shape{"id": id, "name": text, "email": email}),
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	roleViews = arrayOf(*roleView)
	tokenPair = object(map[string]shape{
		"accessToken": text, "refreshToken": text, "expiresIn": integer, "tokenType": oneOf("Bearer"),
		"activeIdentity": activeIdentity, "availableIdentities": arrayOf(identityType),
	})
	loginResult = object(map[string]shape{
		"accessToken": text, "refreshToken": text, "expiresIn": integer, "tokenType": oneOf("Bearer"), "user": *userView,
	})
	selection = object(map[string]shape{
		"accessToken": text, "expiresIn": integer, "tokenType": oneOf("Bearer"), "user": *userView,
	})
	userPage = object(map[string]shape{
		"items": arrayOf(*userView), "total": integer, "page": integer, "limit": integer,
	})
	generalSettings   = object(map[string]shape{"emailNotifications": boolean, "pushNotifications": boolean, "trashDays": integer, "versionDays": integer})
	publicSharing     = object(map[string]shape{"enabled": boolean, "publicationCount": integer})
	admissionSettings = object(map[string]shape{
		"registrationMode": oneOf("invitation_only", "open", "approved_domains"),
		"approvedDomains":  arrayOf(text), "localSignInEnabled": boolean,
	})
	fileTotal          = *object(map[string]shape{"files": integer, "bytes": integer})
	storageDiagnostics = object(map[string]shape{
		"status": oneOf("ready", "unreachable", "misconfigured", "not_configured"), "checkedAt": instant,
		"usage":      *object(map[string]shape{"complete": fileTotal, "pending": fileTotal, "reclaimable": fileTotal, "failed": fileTotal, "abandoned": fileTotal, "expiredExports": integer}),
		"limits?":    *object(map[string]shape{"maxFileBytes": integer, "workspaceQuotaBytes": integer, "allowedTypes": arrayOf(text)}),
		"projects":   arrayOf(*object(map[string]shape{"workspaceId": id, "workspaceName": text, "identifier": text, "usedBytes": integer})),
		"workspaces": arrayOf(*object(map[string]shape{"id": id, "name": text, "usedBytes": integer})),
	})
	invitationView = object(map[string]shape{
		"id": id, "email": email, "status": oneOf("open", "expired", "accepted", "revoked"),
		"createdAt": instant, "expiresAt": instant, "acceptedAt": nullableInstant, "revokedAt": nullableInstant,
	})
	invitationPage = object(map[string]shape{
		"items": arrayOf(*invitationView), "total": integer, "page": integer, "limit": integer,
	})
	webhookView        = object(map[string]shape{"id": id, "origin": text, "groups": arrayOf(text), "projectId": text, "statusId": text, "enabled": boolean, "owned": boolean})
	webhookAttemptView = object(map[string]shape{"id": id, "outcome": text, "statusCode": integer, "manual": boolean, "startedAt": instant})
	webhookEventView   = object(map[string]shape{"id": id, "group": text, "resourceId": id, "projectId": text, "statusId": text, "action": text, "state": text, "createdAt": instant, "attempts": arrayOf(*webhookAttemptView)})
	personalTokenView  = object(map[string]shape{
		"id": id, "name": text, "actions": arrayOf(text), "createdAt": instant, "expiresAt": instant, "lastUsedAt": nullableInstant, "revokedAt": nullableInstant,
		"activity": arrayOf(*object(map[string]shape{"occurredAt": instant, "operation": text, "outcome": text})),
	})
	workspaceView = object(map[string]shape{
		"id": id, "name": text, "slug": text, "ownerId": id, "createdAt": instant, "updatedAt": instant,
	})
	workspacePageView = object(map[string]shape{
		"items": arrayOf(*workspaceView), "total": integer, "page": integer, "limit": integer,
	})
	installedWorkspacePage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "name": text, "slug": text, "createdAt": instant,
			"owner": *object(map[string]shape{"id": id, "name": text, "email": email}),
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	memberPage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "isOwner": boolean, "joinedAt": instant,
			"user": *object(map[string]shape{"id": id, "name": text, "email": email}),
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	workspaceInvitationView = object(map[string]shape{
		"id": id, "email": email, "status": oneOf("open", "expired", "accepted", "revoked"),
		"createdAt": instant, "expiresAt": instant, "acceptedAt": nullableInstant, "revokedAt": nullableInstant,
		"assignments": arrayOf(*object(map[string]shape{
			"scope": *object(map[string]shape{"id": id, "kind": oneOf("workspace", "project", "folder")}),
			"roles": arrayOf(*object(map[string]shape{"id": id, "name": text})),
		})),
	})
	workspaceInvitationPage = object(map[string]shape{
		"items": arrayOf(*workspaceInvitationView), "total": integer, "page": integer, "limit": integer,
	})
	receivedInvitationPage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "createdAt": instant, "expiresAt": instant,
			"workspace": *object(map[string]shape{"id": id, "name": text}),
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	preferencesView = object(map[string]shape{
		"theme": oneOf("system", "light", "dark"), "accent": oneOf("black", "indigo", "violet", "blue", "teal", "green", "orange", "rose"),
		"density": oneOf("compact", "standard", "comfortable"), "fontSize": oneOf("small", "medium", "large"),
		"motion": oneOf("system", "reduced"), "sidebarAppearance": oneOf("neutral", "accent"),
		"language": oneOf("", "en", "id"), "timeZone": text, "dateFormat": oneOf("medium", "dmy", "mdy", "iso"),
		"timeFormat": oneOf("24h", "12h"), "firstWeekday": oneOf("monday", "saturday", "sunday"), "singleKeyShortcuts": boolean,
	})
	favorites      = arrayOf(*object(map[string]shape{"type": oneOf("destination", "project", "folder", "list", "page"), "id": text}))
	navigationView = object(map[string]shape{
		"sidebarWidth": integer, "collapsed": boolean, "collapsedGroups": arrayOf(text),
		"hiddenSections": arrayOf(text), "sectionOrder": arrayOf(text), "favorites": favorites,
		"expandedBranches": arrayOf(id),
	})
	workspacePermission = oneOf(
		"workspace.update", "workspace.manage_roles", "membership.invite", "membership.remove", "membership.assign_roles",
		"project.create", "project.update", "project.delete", "folder.view", "folder.create", "folder.update", "folder.delete",
		"list.create", "list.update", "list.delete", "trash.purge", "workflow.manage", "work_item.configure", "field.manage", "cycle.manage", "module.manage", "intake.view", "intake.submit", "intake.manage", "intake.triage", "intake.publish", "automation.view", "automation.manage", "page.view", "page.create", "page.comment", "page.edit", "page.share", "page.delete", "page.publish", "view.publish", "comment.create", "comment.moderate", "time_entry.create", "time_entry.view_others", "time_entry.edit_others", "recurring_work_item.manage", "timesheet.export", "work_item.export", "attachment.create", "approval.request",
		"work_item.view", "work_item.view_field", "work_item.edit_field", "work_item.create",
		"work_item.edit_relationships", "work_item.edit_sub_items", "work_item.archive", "work_item.delete", "work_item.transition",
	)
	grantCondition       = oneOf("ALL", "CREATED_BY_ME", "ASSIGNED_TO_ME")
	workspacePermissions = arrayOf(*object(map[string]shape{
		"name": workspacePermission, "group": text, "conditions": arrayOf(grantCondition),
		"target": oneOf("NONE", "OPTIONAL", "REQUIRED"), "available": boolean,
	}))
	workspaceGrants   = arrayOf(*object(map[string]shape{"permission": workspacePermission, "condition": grantCondition, "target": text}))
	workspaceRoleView = object(map[string]shape{
		"id": id, "name": text, "description": text, "preset": oneOf("", "owner", "admin", "member", "guest"),
		"grants": workspaceGrants, "createdAt": instant, "updatedAt": instant,
	})
	workspaceRolePage = object(map[string]shape{
		"items": arrayOf(*workspaceRoleView), "total": integer, "page": integer, "limit": integer,
	})
	scopeAssignmentView = object(map[string]shape{
		"user":  *object(map[string]shape{"id": id, "name": text, "email": email}),
		"roles": arrayOf(*object(map[string]shape{"id": id, "name": text})),
	})
	scopeAssignmentPage = object(map[string]shape{
		"items": arrayOf(*scopeAssignmentView), "total": integer, "page": integer, "limit": integer,
	})
	scopeKind            = oneOf("workspace", "project", "folder")
	effectivePermissions = object(map[string]shape{
		"userId": id, "resourceKind": scopeKind, "resourceId": id, "recovery": boolean,
		"decidingScope?": *object(map[string]shape{"id": id, "kind": scopeKind}),
		"roles":          arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"permissions": arrayOf(*object(map[string]shape{
			"name": workspacePermission, "target": text, "conditions": arrayOf(grantCondition), "state": oneOf("ALLOWED", "CONDITIONAL"),
		})),
	})
	projectVisibility = oneOf("workspace", "private")
	featureKey        = oneOf("work_items", "cycles", "modules", "intake", "views", "analytics")
	projectFeatures   = arrayOf(*object(map[string]shape{"key": featureKey, "enabled": boolean, "available": boolean}))
	projectView       = object(map[string]shape{
		"id": id, "name": text, "identifier": text, "description": text, "icon": text, "visibility": projectVisibility,
		"leadId": text, "defaultAssigneeId": text, "timeZone": text, "workflowId": text,
		"features":    projectFeatures,
		"permissions": arrayOf(workspacePermission), "archivedAt?": instant, "createdAt": instant, "updatedAt": instant, "workItemCount?": integer, "timeTracking": boolean, "isLimited": boolean,
	})
	projectPage = object(map[string]shape{
		"items": arrayOf(*projectView), "total": integer, "page": integer, "limit": integer,
	})
	nodeKind = oneOf("folder", "list")
	nodeView = object(map[string]shape{
		"id": id, "kind": nodeKind, "projectId": id, "parentId": text, "name": text, "icon": text, "restricted?": boolean, "workflowId?": text,
		"permissions": arrayOf(workspacePermission), "createdAt": instant, "updatedAt": instant,
		"ancestors": arrayOf(*object(map[string]shape{"id": id, "kind": oneOf("project", "folder"), "pathOnly": boolean, "name?": text, "identifier?": text})),
	})
	pagePermission       = oneOf("page.view", "page.create", "page.comment", "page.edit", "page.share", "page.delete")
	chosenPagePermission = oneOf("page.view", "page.comment", "page.edit", "page.share", "page.delete")
	pagePlace            = oneOf("project", "folder", "page")
	pageVisibility       = oneOf("inherited", "private", "restricted")
	pageOwner            = *object(map[string]shape{"id": id, "name": text})
	publicationPerson    = *object(map[string]shape{"id": id, "name": text})
	publicationState     = object(map[string]shape{"isSharingEnabled": boolean, "isPublished": boolean, "isOpen": boolean, "canPublish": boolean, "canWithdraw": boolean,
		"publishedAt?": instant, "publishedBy?": publicationPerson, "token?": text})
	publicationHistory = arrayOf(*object(map[string]shape{"action": oneOf("published", "withdrawn"), "at": instant, "by?": publicationPerson}))
	pageView           = object(map[string]shape{
		"publication": *publicationState, "id": id, "projectId": id, "parentKind": pagePlace, "parentId": id, "title": text, "icon": text, "visibility": pageVisibility, "owner?": pageOwner,
		"permissions": arrayOf(pagePermission), "createdAt": instant, "updatedAt": instant,
		"ancestors": arrayOf(*object(map[string]shape{"id": id, "kind": pagePlace, "pathOnly": boolean, "name?": text, "identifier?": text})),
	})
	pageSharingView = object(map[string]shape{
		"visibility": pageVisibility, "inheritedFrom?": id, "owner?": pageOwner, "updatedAt": instant,
		"people": arrayOf(*object(map[string]shape{"id": id, "name": text, "email": text, "permissions": arrayOf(chosenPagePermission)})),
	})
	pageVersionView = object(map[string]shape{
		"id": id, "revision": integer, "kind": oneOf("automatic", "named", "restored", "recovered"), "name?": text, "createdAt": instant, "expiresAt?": instant,
		"authors":       arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"restoredFrom?": *object(map[string]shape{"id?": id, "createdAt": instant}),
	})
	pageChange     = oneOf("unchanged", "added", "removed", "changed")
	pageComparison = object(map[string]shape{
		"from": *pageVersionView, "to?": *pageVersionView, "toRevision": integer, "simplified": boolean,
		"blocks": arrayOf(*object(map[string]shape{
			"change": pageChange, "node": mapOf(anyValue), "former?": mapOf(anyValue), "children": arrayOf(shape{again: "v1PageBlockChange"}),
			"text": arrayOf(*object(map[string]shape{"change": pageChange, "node": mapOf(anyValue), "former?": mapOf(anyValue)})),
		})),
		"references": arrayOf(*pageReferenceView),
	})
	pageVersionSettings = object(map[string]shape{"retentionDays": integer})
	nodePage            = object(map[string]shape{
		"items": arrayOf(*nodeView), "total": integer, "page": integer, "limit": integer,
	})
	treeView = object(map[string]shape{
		"projects": arrayOf(*object(map[string]shape{
			"id": id, "pathOnly": boolean, "name?": text, "identifier?": text, "icon?": text, "visibility?": projectVisibility, "archivedAt?": instant, "updatedAt?": instant,
			"permissions": arrayOf(workspacePermission), "listCount?": integer, "features": projectFeatures,
		})),
		"nodes": arrayOf(*object(map[string]shape{
			"id": id, "kind": nodeKind, "projectId": id, "parentId": text, "pathOnly": boolean, "name?": text, "icon?": text, "restricted?": boolean,
			"updatedAt?": instant, "permissions": arrayOf(workspacePermission), "listCount?": integer, "workflowId?": text,
		})),
		"pages": arrayOf(*object(map[string]shape{
			"id": id, "projectId": id, "parentKind": pagePlace, "parentId": id, "pathOnly": boolean, "title?": text, "icon?": text, "visibility?": pageVisibility,
			"updatedAt?": instant, "permissions": arrayOf(pagePermission),
		})),
	})
	trashPage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "kind": oneOf("project", "folder", "list", "work_item", "page"), "key?": text, "resourceId": id, "name": text, "projectId": id, "projectName?": text,
			"deletedAt": instant, "purgeAt": instant, "canRestore": boolean, "canPurge": boolean,
			"deletedBy?": *object(map[string]shape{"id": id, "name": text}),
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	categoryEffect     = oneOf("not_started", "in_progress", "completed", "cancelled")
	statusCategoryView = object(map[string]shape{
		"id": id, "name": text, "color": text, "isStarted": boolean, "isCompleted": boolean, "isCancelled": boolean,
		"effect": categoryEffect, "createdAt": instant, "updatedAt": instant,
	})
	statusCategories = new(arrayOf(*statusCategoryView))
	workItemTypeView = object(map[string]shape{
		"id": id, "name": text, "icon": text, "color": text, "description": text, "createdAt": instant, "updatedAt": instant,
	})
	priorityView        = object(map[string]shape{"id": id, "name": text, "icon": text, "color": text, "createdAt": instant, "updatedAt": instant})
	labelView           = object(map[string]shape{"id": id, "name": text, "color": text, "createdAt": instant, "updatedAt": instant})
	scaleKind           = oneOf("FIBONACCI", "LINEAR", "T_SHIRT", "HOURS", "DAYS", "CUSTOM")
	estimationUnit      = oneOf("POINTS", "HOURS", "DAYS")
	estimationScaleView = object(map[string]shape{
		"id": id, "name": text, "kind": scaleKind, "unit?": estimationUnit, "createdAt": instant, "updatedAt": instant,
		"values": arrayOf(*object(map[string]shape{"id": id, "label": text, "amount?": text})),
	})
	newEstimationValues = arrayOf(*object(map[string]shape{"id?": id, "label": text, "amount?": text}))
	itemProgress        = object(map[string]shape{
		"total": integer, "notStarted": integer, "inProgress": integer, "completed": integer, "cancelled": integer,
		"estimates?": *object(map[string]shape{"unit?": estimationUnit, "total?": text, "completed?": text, "unestimatedCount": integer}),
	})
	cycleState = oneOf("PLANNED", "ACTIVE", "CLOSED")
	cycleView  = object(map[string]shape{
		"id": id, "name": text, "description?": text, "owner?": *object(map[string]shape{"id": id, "name": text}), "startDate": text, "endDate": text, "state": cycleState,
		"startedAt?": instant, "isLimited": boolean, "progress": *itemProgress, "createdAt": instant, "updatedAt": instant,
		"closedAt?": instant, "transferredTo?": *object(map[string]shape{"id": id, "name": text}),
	})
	cycleClosureView = object(map[string]shape{
		"cycle": *cycleView, "transfer?": *object(map[string]shape{"transferredCount": integer, "hiddenCount": integer, "skippedCount": integer}),
	})
	cycleScopeChange = object(map[string]shape{
		"count": integer, "estimate?": text, "items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text, "isTrashed": boolean})),
	})
	cycleReportView = object(map[string]shape{
		"scaleName?": text,
		"workload?": *object(map[string]shape{
			"people":     arrayOf(*object(map[string]shape{"person": *object(map[string]shape{"id": id, "name": text}), "progress": *itemProgress})),
			"unassigned": *itemProgress,
		}),
		"scope?": *object(map[string]shape{"initialCount": integer, "initialEstimate?": text, "added": *cycleScopeChange, "removed": *cycleScopeChange}),
	})
	cycleResultPage = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{
			"id": id, "key": text, "title": text, "status": *object(map[string]shape{"name": text, "color": text, "category": text, "effect": categoryEffect}),
			"estimateLabel?": text, "assignees?": arrayOf(*object(map[string]shape{"id": id, "name": text})), "isAdded": boolean, "isTransferred": boolean, "isTrashed": boolean,
		})),
		"total": integer, "page": integer, "limit": integer,
	})
	cycleSettingsView = object(map[string]shape{"allowsParallelCycles": boolean, "updatedAt": instant})
	moduleStatus      = oneOf("BACKLOG", "PLANNED", "IN_PROGRESS", "PAUSED", "COMPLETED", "CANCELLED")
	moduleLinks       = arrayOf(*object(map[string]shape{"title": text, "url": text}))
	moduleView        = object(map[string]shape{
		"id": id, "name": text, "description?": text, "lead?": *object(map[string]shape{"id": id, "name": text}), "members?": arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"status": moduleStatus, "startDate": text, "dueDate": text, "links?": moduleLinks, "archivedAt?": instant,
		"isLimited": boolean, "progress": *itemProgress, "createdAt": instant, "updatedAt": instant,
	})
	workItemSettings = object(map[string]shape{
		"estimationScale?": *estimationScaleView,
		"restricted":       boolean, "updatedAt": instant, "priorities": arrayOf(*priorityView), "labels": arrayOf(*labelView),
		"types": arrayOf(*object(map[string]shape{
			"id": id, "name": text, "icon": text, "color": text, "description": text, "createdAt": instant, "updatedAt": instant, "isAvailable": boolean,
		})),
	})
	fieldType       = oneOf("text", "long_text", "url", "email", "number", "currency", "percentage", "date", "date_time", "checkbox", "select", "multi_select", "user", "users", "work_items")
	customFieldView = object(map[string]shape{
		"id": id, "key": text, "name": text, "description": text, "type": fieldType, "createdAt": instant, "updatedAt": instant,
		"config": *object(map[string]shape{
			"options": arrayOf(*object(map[string]shape{"id": id, "name": text, "color": text})), "currency?": text, "decimals?": integer, "min?": text, "max?": text,
		}),
	})
	newFieldConfig = *object(map[string]shape{
		"options?": arrayOf(*object(map[string]shape{"id?": id, "name": text, "color": text})), "currency?": text, "decimals?": integer, "min?": text, "max?": text,
	})
	attachmentRule        = oneOf("none", "optional", "required")
	askedType             = oneOf("text", "long_text", "url", "email", "number", "currency", "percentage", "date", "date_time", "checkbox", "select", "multi_select")
	intakeDestinationView = *object(map[string]shape{"id?": id, "name": text})
	intakeFormView        = object(map[string]shape{
		"id": id, "name": text, "description": text, "destination?": intakeDestinationView, "attachments": attachmentRule, "isOpen": boolean, "archivedAt?": instant,
		"createdAt": instant, "updatedAt": instant, "publication": *publicationState,
		"questions": arrayOf(*object(map[string]shape{
			"id": id, "fieldId?": id, "type": askedType, "config": customFieldView.fields["config"], "label": text, "help": text, "isRequired": boolean,
			"defaultValue": anyValue, "isAsked": boolean,
		})),
	})
	newIntakeQuestions = arrayOf(*object(map[string]shape{
		"id?": id, "type?": oneOf("text", "long_text", "select", "number", "date"), "config?": newFieldConfig, "fieldId?": id, "label": text, "help?": text,
		"isRequired?": boolean, "defaultValue?": anyValue,
	}))
	triageKind          = oneOf("submitted", "under_review", "needs_information", "snoozed", "duplicate", "rejected", "accepted")
	triageStatusView    = object(map[string]shape{"id": id, "kind": triageKind, "name": text, "color": text, "updatedAt": instant})
	intakeRequestStatus = *object(map[string]shape{"id": id, "kind": triageKind, "name": text, "color": text})
	intakeMessageView   = object(map[string]shape{
		"id": id, "author?": *object(map[string]shape{"id": id, "name": text}), "body": text, "isQuestion": boolean, "createdAt": instant,
	})
	intakeRequestSummary = object(map[string]shape{
		"id": id, "projectId": id, "title": text, "form": *object(map[string]shape{"id": id, "name": text}), "destination?": intakeDestinationView,
		"submittedBy?": *object(map[string]shape{"id": id, "name": text}), "submittedAt?": instant, "status": intakeRequestStatus, "updatedAt": instant, "snoozedUntil?": instant, "isAnonymous": boolean,
	})
	intakeRequestView = object(map[string]shape{
		"id": id, "projectId": id, "title": text, "form": *object(map[string]shape{"id": id, "name": text}), "destination?": intakeDestinationView,
		"submittedBy?": *object(map[string]shape{"id": id, "name": text}), "submittedAt?": instant, "attachments": attachmentRule,
		"status": intakeRequestStatus, "updatedAt": instant, "snoozedUntil?": instant, "nextStatuses": arrayOf(triageKind), "canReply": boolean, "isAnonymous": boolean,
		"duplicateOf?": *object(map[string]shape{
			"request?": *object(map[string]shape{"id": id, "projectId": id, "title": text}), "item?": *object(map[string]shape{"id": id, "key": text, "title": text}),
		}),
		"workItem?": *object(map[string]shape{"id": id, "key": text, "title": text}),
		"answers": arrayOf(*object(map[string]shape{
			"questionId": id, "fieldId?": id, "type": askedType, "config": customFieldView.fields["config"], "label": text, "help": text, "isRequired": boolean, "value": anyValue, "canViewField?": boolean, "canEditField?": boolean,
		})),
	})
	fieldConfigurationView = object(map[string]shape{
		"revision": text,
		"fields": arrayOf(*object(map[string]shape{
			"field": *customFieldView, "source": oneOf("project", "list"), "isEnabled": boolean, "isRequired": boolean, "defaultValue": anyValue,
		})),
	})
	newFieldConfiguration = object(map[string]shape{
		"revision": text,
		"fields":   arrayOf(*object(map[string]shape{"fieldId": id, "isEnabled": boolean, "isRequired": boolean, "defaultValue?": anyValue})),
	})
	workItemView = object(map[string]shape{
		"id": id, "key": text, "title": text, "listId": id, "projectId": id, "statusId": id, "createdAt": instant, "updatedAt": instant, "archivedAt?": instant,
		"status":      *object(map[string]shape{"name": text, "color": text, "effect": categoryEffect}),
		"estimateId?": text, "estimateLabel?": text,
		"cycles?":  arrayOf(*object(map[string]shape{"id": id, "name": text, "state": oneOf("PLANNED", "ACTIVE")})),
		"modules?": arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"typeId?":  id, "priorityId?": text, "labelIds?": arrayOf(id), "description?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text,
		"descriptionMentions?": textMentions, "descriptionAttachments?": textAttachments, "isFollowing?": boolean,
		"sourceComment?":  *object(map[string]shape{"id": id, "threadId": id, "itemId": id, "itemKey": text, "itemTitle": text}),
		"sourceSchedule?": *object(map[string]shape{"id?": id, "name": text, "localTime": text, "utcOffset": text, "at": instant}),
		"sourceRequest?":  *object(map[string]shape{"id": id, "projectId": id, "title": text}),
		"sourcePage?":     *object(map[string]shape{"id": id, "title": text, "comment?": *object(map[string]shape{"id": id, "threadId": id}), "passage?": *object(map[string]shape{"id": id, "quote": text})}),
		"assignees?":      arrayOf(*object(map[string]shape{"id": id, "name": text, "isPrimary?": boolean})),
		"createdBy?":      *object(map[string]shape{"id": id, "name": text}),
		"editableFields":  arrayOf(text), "customFields?": mapOf(anyValue), "transitions": arrayOf(*object(map[string]shape{"id": id, "toStatusId": id})),
		"parent?": *object(map[string]shape{"id?": id, "key?": text, "title?": text, "isHidden": boolean}),
	})
	workItemDisplay = object(map[string]shape{"presentation": oneOf("panel", "modal", "page"), "propertyOrder": arrayOf(text), "collapsedSections": arrayOf(text)})
	workItemPage    = object(map[string]shape{"items": arrayOf(*workItemView), "total": integer, "page": integer, "limit": integer})
	// A node contains nodes.
	reportPresentation = oneOf("table", "bar", "line", "pie", "number")
	dashboardScope     = oneOf("personal", "workspace", "project")
	dashboardSummary   = object(map[string]shape{"id": id, "name": text, "scope": dashboardScope, "projectId?": id, "canEdit": boolean, "revision": integer})
	widgetPlacements   = arrayOf(*object(map[string]shape{"widgetId?": id, "reportId?": id, "width": integer}))
	dashboardWidget    = object(map[string]shape{"id": id, "name": text, "presentation": reportPresentation, "width": integer, "result?": *analyticsResult})
	reportSummary      = object(map[string]shape{"id": id, "name": text, "presentation": reportPresentation})
	reportQuery        = object(map[string]shape{"measure": text, "projectId?": id, "cycleId?": id, "from?": text, "to?": text, "timeZone?": text, "filter?": *workItemExpression, "groupBy?": text, "segmentBy?": text})
	analyticsResult    = object(map[string]shape{"measure": text, "unit": text, "from": text, "to": text, "closed": boolean, "total": decimalNumber, "filterFields": arrayOf(text), "groupFields": arrayOf(text), "groupBy": text, "segmentBy": text,
		"points": arrayOf(*object(map[string]shape{"label": text, "segment": text, "value": decimalNumber, "group": text, "groupKey": text, "breakdown": text, "breakdownKey": text})),
		"rows":   arrayOf(*object(map[string]shape{"itemId": id, "key": text, "title": text, "label": text, "segment": text, "value": decimalNumber, "at": text, "effect": text, "carried": boolean, "group": text, "groupKey": text, "breakdown": text, "breakdownKey": text}))})
	workItemExpression = object(map[string]shape{
		"all?": arrayOf(shape{again: "v1WorkItemExpression"}), "any?": arrayOf(shape{again: "v1WorkItemExpression"}),
		"condition?": *object(map[string]shape{
			"field": text,
			"operator": oneOf("is_any_of", "is_none_of", "contains", "does_not_contain", "equals", "does_not_equal", "less_than", "less_than_or_equal", "greater_than", "greater_than_or_equal",
				"before", "after", "on_or_before", "on_or_after", "between", "is_empty", "is_not_empty"),
			"operands?": arrayOf(*object(map[string]shape{"text?": text, "boolean?": boolean, "me?": boolean,
				"relativeDate?": *object(map[string]shape{"unit": oneOf("day", "week", "month"), "offset?": integer})})),
		}),
	})
	workItemForm = object(map[string]shape{
		"estimationScale?": *estimationScaleView,
		"statuses":         arrayOf(*object(map[string]shape{"id": id, "name": text, "color": text, "effect": categoryEffect})), "statusId": text,
		"types": arrayOf(*workItemTypeView), "typeId": text, "priorities": arrayOf(*priorityView), "priorityId": text, "labels": arrayOf(*labelView),
		"fields": fieldConfigurationView.fields["fields"], "editableFields": arrayOf(text), "defaultAssignee?": *object(map[string]shape{"id": id, "name": text}),
		"values?": *savedItemValues, "dropped": arrayOf(*object(map[string]shape{"key": text, "name": text})), "hasHiddenDropped": boolean,
		"people": arrayOf(*object(map[string]shape{"id": id, "name": text})), "items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text})),
	})
	savedItemValues = object(map[string]shape{
		"estimateId?": text,
		"title?":      text, "statusId?": id, "typeId?": id, "priorityId?": text, "description?": text, "labelIds?": arrayOf(id), "assignees?": arrayOf(id), "primaryAssigneeId?": text,
		"startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "parentId?": text,
	})
	workItemDraftView    = object(map[string]shape{"id": id, "listId": text, "templateId": text, "values": *savedItemValues, "updatedAt": instant})
	workItemTemplateView = object(map[string]shape{"id": id, "projectId": text, "name": text, "description": text, "values": *savedItemValues, "updatedAt": instant})
	relationshipKindView = object(map[string]shape{
		"id": id, "name": text, "inverseName": text, "isDirectional": boolean, "outwardKey": text, "inwardKey": text, "createdAt": instant, "updatedAt": instant,
	})
	relationshipView = object(map[string]shape{
		"id": id, "key": text, "canDelete": boolean,
		"item": *object(map[string]shape{"id": id, "key": text, "title": text, "projectId": id,
			"status": *object(map[string]shape{"name": text, "color": text, "effect": categoryEffect})}),
	})
	attachmentView = object(map[string]shape{
		"id": id, "name": text, "contentType": text, "sizeBytes": integer, "createdBy?": *object(map[string]shape{"id": id, "name": text}), "createdAt": instant,
	})
	automationSourceView = *object(map[string]shape{"identityId?": id, "ruleId?": id, "ruleName?": text, "runId": id, "isHidden": boolean, "initiator?": *object(map[string]shape{"id": id, "name": text})})
	textMentions         = arrayOf(*object(map[string]shape{"userId": id, "name": text}))
	textAttachments      = arrayOf(*object(map[string]shape{"attachmentId": id, "name": text}))
	reaction             = oneOf("thumbs_up", "thumbs_down", "smile", "celebrate", "confused", "heart", "rocket", "eyes")
	commentView          = object(map[string]shape{
		"id": id, "threadId": id, "author?": *object(map[string]shape{"id": id, "name": text}), "automation?": automationSourceView, "body": text, "mentions": textMentions, "attachments": textAttachments,
		"reactions": arrayOf(*object(map[string]shape{"reaction": reaction, "count": integer, "isMine": boolean})),
		"isEdited":  boolean, "isDeleted": boolean, "canEdit": boolean, "canDelete": boolean, "canReact": boolean, "createdAt": instant, "updatedAt": instant,
		"assignment?":    *object(map[string]shape{"assignee": *object(map[string]shape{"id": id, "name": text}), "assignedBy?": *object(map[string]shape{"id": id, "name": text}), "assignedAt": instant, "completedAt?": instant}),
		"convertedItems": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text})), "canAssign": boolean, "canComplete": boolean, "canConvert": boolean,
	})
	pageSelection = object(map[string]shape{"start": text, "end": text})
	passageView   = object(map[string]shape{"id": id, "quote": text,
		"place?": *object(map[string]shape{"revision": integer, "from": integer, "to": integer, "start": text, "end": text, "text": text})})
	commentRepliesView = object(map[string]shape{"items": arrayOf(*commentView), "previousCursor?": text, "nextCursor?": text})
	commentThreadView  = object(map[string]shape{
		"comment": *commentView, "replies": *commentRepliesView, "replyCount": integer, "isPinned": boolean, "resolvedAt?": instant,
		"resolvedBy?": *object(map[string]shape{"id": id, "name": text}), "canPin": boolean, "canResolve": boolean, "passage?": *passageView,
	})
	commentThreadsView = object(map[string]shape{"items": arrayOf(*commentThreadView), "nextCursor?": text, "canComment": boolean})
	timeEntryView      = object(map[string]shape{
		"id": id, "person?": *object(map[string]shape{"id": id, "name": text}), "description": text, "source": oneOf("manual", "timer"), "state": oneOf("running", "paused", "recorded"),
		"intervals": arrayOf(*object(map[string]shape{"startedAt": instant, "endedAt?": instant})), "elapsedSeconds": integer,
		"canEdit": boolean, "canPause": boolean, "canResume": boolean, "canStop": boolean, "createdAt": instant, "updatedAt": instant,
	})
	timeSpans       = arrayOf(*object(map[string]shape{"startedAt": instant, "endedAt": instant}))
	timeEntriesView = object(map[string]shape{
		"items": arrayOf(*timeEntryView), "nextCursor?": text, "recordedSeconds": integer, "ownRecordedSeconds": integer, "isTracking": boolean, "canTrack": boolean,
	})
	openTimers = arrayOf(*object(map[string]shape{"item": *object(map[string]shape{"id": id, "key": text, "title": text}), "entry": *timeEntryView}))
	recurrence = object(map[string]shape{
		"pattern": oneOf("daily", "weekly", "monthly", "quarterly", "custom"), "weekdays?": arrayOf(text), "day?": integer, "quarterMonth?": integer, "interval?": integer,
		"unit?": oneOf("day", "week", "month"),
	})
	recurringDate         = object(map[string]shape{"localTime": text, "utcOffset": text, "at": instant})
	recurringWorkItemView = object(map[string]shape{
		"id": id, "name": text, "list": *object(map[string]shape{"id": id, "name": text, "projectId": id, "isAvailable": boolean}), "recurrence": *recurrence, "timeZone": text,
		"startDate": text, "endDate": text, "timeOfDay": text, "values": *savedItemValues, "hasHiddenValues": boolean, "isPaused": boolean, "failedOccurrences": integer, "next?": *recurringDate,
		"responsible?": *object(map[string]shape{"id": id, "name": text}), "createdAt": instant, "updatedAt": instant,
	})
	recurringOccurrence = object(map[string]shape{
		"id": id, "scheduled": *recurringDate, "state": oneOf("created", "failed"), "item?": *object(map[string]shape{"id": id, "key": text, "title": text}), "attemptedAt": instant,
		"failure?": *object(map[string]shape{
			"reason": oneOf("RESPONSIBLE_DELETED", "RESPONSIBLE_NOT_MEMBER", "PERMISSION_LOST", "LIST_UNAVAILABLE", "PROJECT_ARCHIVED", "LIST_WITHOUT_WORKFLOW", "VALUES_REFUSED"),
			"fields": arrayOf(*object(map[string]shape{"key": text, "name?": text, "isMissing": boolean})), "hasHiddenFields": boolean}),
	})
	timesheetFormat  = oneOf("csv", "xlsx", "pdf")
	timesheetWeekday = oneOf("monday", "saturday", "sunday")
	workedTimeView   = object(map[string]shape{
		"seconds": integer, "days": arrayOf(*object(map[string]shape{"date": text, "seconds": integer})), "weeks": arrayOf(*object(map[string]shape{"startDate": text, "seconds": integer})),
	})
	timesheetProjectView = object(map[string]shape{"id": id, "name": text})
	timesheetView        = object(map[string]shape{
		"from": text, "to": text, "timeZone": text, "firstWeekday": timesheetWeekday, "generatedAt": instant, "hoursPerDay": integer, "total": *workedTimeView, "canExport": boolean,
		"rows":     arrayOf(*object(map[string]shape{"person?": *object(map[string]shape{"id": id, "name": text}), "project": *timesheetProjectView, "time": *workedTimeView})),
		"people":   arrayOf(*object(map[string]shape{"person?": *object(map[string]shape{"id": id, "name": text}), "time": *workedTimeView})),
		"projects": arrayOf(*object(map[string]shape{"project": *timesheetProjectView, "time": *workedTimeView})),
		"items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text, "project": *timesheetProjectView, "seconds": integer, "recordedSeconds": integer,
			"estimate?": *object(map[string]shape{"label": text, "unit?": estimationUnit, "seconds?": integer, "differenceSeconds?": integer})})),
	})
	reportFrequency    = oneOf("daily", "weekly")
	reportWeekday      = oneOf("monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday")
	reportScheduleView = object(map[string]shape{"id": id, "reportId?": id, "widgetId?": id, "dashboardId?": id, "format": timesheetFormat, "frequency": reportFrequency, "weekday?": reportWeekday, "timeOfDay": text, "timeZone": text, "paused": boolean, "nextAt?": instant})
	fileExportView     = object(map[string]shape{
		"id": id, "format": oneOf("csv", "xlsx", "json", "pdf"), "scheduleId?": id, "reportId?": id, "widgetId?": id, "dashboardId?": id, "state": oneOf("pending", "ready", "failed"), "failure?": oneOf("TOO_LARGE", "ACCESS_LOST", "GENERATION_FAILED"),
		"sizeBytes?": integer, "generatedAt?": instant, "createdAt": instant, "expiresAt": instant,
	})
	timesheetExportView = object(map[string]shape{
		"id": id, "format": timesheetFormat, "from": text, "to": text, "timeZone": text, "firstWeekday": timesheetWeekday, "projectId?": id, "personId?": id,
		"state": oneOf("pending", "ready", "failed"), "failure?": oneOf("TOO_LARGE", "ACCESS_LOST", "GENERATION_FAILED"), "sizeBytes?": integer, "generatedAt?": instant, "createdAt": instant, "expiresAt": instant,
	})
	inboxView    = oneOf("all", "unread", "mentions", "replies", "assigned_comments", "assigned_work_items", "reminders", "snoozed", "archived")
	inboxCounted = object(map[string]shape{"all": integer, "unread": integer, "mentions": integer, "replies": integer, "assignedComments": integer, "assignedWorkItems": integer,
		"reminders": integer, "snoozed": integer, "archived": integer})
	reminderView = object(map[string]shape{"id": id, "note": text, "localTime": text, "timeZone": text, "remindAt": instant, "createdAt": instant,
		"source?": *object(map[string]shape{"kind": oneOf("work_item", "page", "comment"), "isAvailable": boolean, "page?": *object(map[string]shape{"id": id, "title": text}), "item?": *object(map[string]shape{"id": id, "key": text, "title": text}),
			"comment?": *object(map[string]shape{"id": id, "threadId": id, "excerpt": text})})})
	reminderTarget    = object(map[string]shape{"itemId?": id, "pageId?": id, "commentId?": id})
	submissionState   = oneOf("pending", "approved", "rejected", "withdrawn", "invalidated")
	approvalSubmitted = object(map[string]shape{"number": integer, "state": submissionState, "submittedBy?": *object(map[string]shape{"id": id, "name": text}), "submittedAt": instant, "closedAt?": instant,
		"isRequired": boolean, "usedAt?": instant, "invalidation?": *object(map[string]shape{"reason": oneOf("material_change", "policy_change", "transition_gone"),
			"fields": arrayOf(*object(map[string]shape{"key": text, "name?": text})), "hiddenFieldCount": integer}),
		"steps": arrayOf(*object(map[string]shape{"threshold": integer, "state": oneOf("waiting", "open", "approved", "rejected", "closed"),
			"reviewers": arrayOf(*object(map[string]shape{"id": id, "name?": text, "isEligible": boolean})), "roles": arrayOf(*object(map[string]shape{"id": id, "name?": text, "isHidden": boolean})),
			"decisions": arrayOf(*object(map[string]shape{"reviewer?": *object(map[string]shape{"id": id, "name": text}), "decision": oneOf("approved", "rejected"), "reason?": text, "decidedAt": instant}))}))})
	approvalView = object(map[string]shape{"id": id, "fromStatus": *object(map[string]shape{"id": id, "name": text}), "toStatus": *object(map[string]shape{"id": id, "name": text}),
		"requester?": *object(map[string]shape{"id": id, "name": text}), "createdAt": instant, "submission": *approvalSubmitted, "isCurrent": boolean, "canDecide": boolean, "canWithdraw": boolean, "canResubmit": boolean})
	approvalSteps    = arrayOf(*object(map[string]shape{"threshold": integer, "userIds?": arrayOf(id), "roleIds?": arrayOf(id)}))
	inboxEntriesView = object(map[string]shape{"nextCursor?": text, "asOf?": instant, "items": arrayOf(*object(map[string]shape{
		"groupKey": text, "count": integer, "unreadCount": integer,
		"notifications": arrayOf(*object(map[string]shape{
			"id": id, "kind": oneOf("assigned_item", "mention", "reply", "assigned_comment", "status", "due", "subscribed", "reminder", "automation", "approval_requested", "approval_decided", "approval_invalidated", "intake_message", "intake_decided"),
			"automation?": automationSourceView, "actor?": *object(map[string]shape{"id": id, "name": text}), "item?": *object(map[string]shape{"id": id, "key": text, "title": text}),
			"comment?": *object(map[string]shape{"id": id, "threadId": id}), "page?": *object(map[string]shape{"id": id, "title": text}),
			"change?": *object(map[string]shape{"kind": text, "fields": arrayOf(*object(map[string]shape{"key": text, "name?": text})), "statusBefore?": text, "statusAfter?": text}),
			"excerpt": text, "isRead": boolean, "isArchived": boolean, "snoozedUntil?": instant, "createdAt": instant, "dueDate?": text, "reminder?": *reminderView,
			"intakeRequest?": *object(map[string]shape{"id": id, "projectId": id, "title": text, "statusKind": triageKind, "statusName": text}),
			"approval?":      *object(map[string]shape{"requestId": id, "submission": integer, "step?": integer, "state": submissionState, "fromStatus": text, "toStatus": text, "canDecide": boolean}),
		})),
	}))})
	eventDeliveries = arrayOf(*object(map[string]shape{
		"event": oneOf("assignments", "mentions", "replies", "status_changes", "due_dates", "approvals", "followed_items"), "inbox": boolean,
		"email": oneOf("off", "immediate", "daily"), "push": oneOf("off", "immediate"),
	}))
	quietHours               = object(map[string]shape{"from": text, "until": text})
	notificationSettingsView = object(map[string]shape{
		"channels": *object(map[string]shape{"email": boolean, "push": boolean, "pushPublicKey?": text}), "events": eventDeliveries,
		"projects":    arrayOf(*object(map[string]shape{"projectId": id, "name": text, "events": eventDeliveries})),
		"quietHours?": *quietHours, "digestHour": integer, "timeZone": text,
	})
	pageTemplateView  = object(map[string]shape{"id": id, "projectId": text, "name": text, "description": text, "updatedAt": instant})
	pageReferenceView = object(map[string]shape{"kind": oneOf("user", "page", "work_item", "attachment"), "id": id, "available": boolean,
		"name?": text, "key?": text, "contentType?": text, "sizeBytes?": integer})
	attachmentsView = object(map[string]shape{
		"items": arrayOf(*attachmentView), "canAdd": boolean,
		"limits?": *object(map[string]shape{"maxFileBytes": integer, "allowedTypes": arrayOf(text), "availableBytes": integer}),
	})
	attachmentUpload = object(map[string]shape{
		"id": id, "url": text, "headers": mapOf(text), "linkExpiresAt": instant, "expiresAt": instant,
	})
	attachmentDownload    = object(map[string]shape{"url": text, "expiresAt": instant})
	relationshipDirection = oneOf("outward", "inward")
	relationshipsView     = object(map[string]shape{
		"canEdit": boolean,
		"groups": arrayOf(*object(map[string]shape{
			"key": text, "kindId": id, "direction": relationshipDirection, "name": text, "relationships": arrayOf(*relationshipView), "hiddenCount": integer,
		})),
	})
	workItemActivities = object(map[string]shape{
		"nextCursor?": id,
		"items": arrayOf(*object(map[string]shape{
			"id": id, "kind": oneOf("created", "created_by_schedule", "updated", "transitioned", "status_replaced", "linked", "unlinked", "attached", "parent_changed", "moved", "archived", "unarchived", "deleted", "restored", "commented", "comment_deleted", "thread_resolved", "thread_reopened",
				"comment_assigned", "comment_unassigned", "comment_assignment_completed", "comment_assignment_reopened", "comment_converted",
				"approval_requested", "approval_granted", "approval_rejected", "approval_withdrawn", "approval_invalidated"), "at": instant,
			"actor":       *object(map[string]shape{"kind": oneOf("user", "automation"), "id?": id, "name?": text}),
			"automation?": automationSourceView,
			"changes":     arrayOf(*object(map[string]shape{"field": text, "before": anyValue, "after": anyValue})),
		})),
	})
	myWorkGroup         = oneOf("today", "overdue", "upcoming", "no_due_date", "created", "subscribed", "delegated", "completed")
	savedViewLayout     = oneOf("list", "board", "calendar", "spreadsheet", "gantt", "timeline")
	savedViewVisibility = oneOf("personal", "shared")
	savedViewView       = object(map[string]shape{
		"id": id, "name": text, "visibility": savedViewVisibility, "owner?": *object(map[string]shape{"id": id, "name": text}), "projectId": text, "folderId": text, "listId": text,
		"inMyWork": boolean, "layout": savedViewLayout, "problems": arrayOf(text), "canEdit": boolean, "updatedAt": instant,
		"definition": *savedViewDefinition, "publication": *publicationState, "publicationProblems": arrayOf(text), "publicColumns": arrayOf(text),
	})
	publicChoiceView = *object(map[string]shape{"name": text, "color?": text, "effect?": oneOf("not_started", "in_progress", "completed", "cancelled")})
	publicItemView   = *object(map[string]shape{"title": text, "values": mapOf(*object(map[string]shape{"text?": text, "flag?": boolean, "choices": arrayOf(publicChoiceView)}))})
	// Each member can be left out, in a request alone.
	savedViewDefinition = object(map[string]shape{
		"query?": text, "archived?": boolean, "filter?": *workItemExpression, "groupBy?": text, "properties?": arrayOf(text), "myWork?": myWorkGroup,
		"sorts?": arrayOf(*object(map[string]shape{"field": text, "descending?": boolean})),
		"options?": *object(map[string]shape{
			"spreadsheet?": *object(map[string]shape{"columnWidths?": mapOf(integer)}),
			"calendar?":    *object(map[string]shape{"scale?": oneOf("month", "week")}),
			"gantt?": *object(map[string]shape{"scale?": oneOf("day", "week", "month"),
				"links?": arrayOf(*object(map[string]shape{"kindId": id, "first": relationshipDirection}))}),
			"timeline?": *object(map[string]shape{"scale?": oneOf("week", "month", "quarter")}),
		}),
	})
	automationPlace = object(map[string]shape{"kind": oneOf("workspace", "project", "folder", "list"), "id?": id, "name?": text})
	automationEvent = object(map[string]shape{"kind": oneOf("webhook.received", "work_item.created", "status.entered", "field.changed"), "fromStatusId?": id, "toStatusId?": id, "field?": text})
	// A reply leaves out what the caller may not view, and a request the time zone.
	automationDefinition = object(map[string]shape{"trigger?": *automationEvent, "filter?": *workItemExpression, "timeZone?": text,
		"actions": arrayOf(*object(map[string]shape{"kind": oneOf("assign", "comment", "notify", "set_due_date"), "userIds?": arrayOf(id), "text?": text, "days?": integer}))})
	automationBranch   = object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id})
	automationRuleView = object(map[string]shape{
		"incomingBound": boolean,
		"id":            id, "isHidden": boolean, "name": text, "place": *automationPlace, "enabled": boolean, "isExcluded": boolean, "definition?": *automationDefinition,
		"withheld": arrayOf(text), "grants": workspaceGrants, "exclusions": arrayOf(*automationPlace), "hiddenExclusions": integer, "problems": arrayOf(text), "canEdit": boolean, "updatedAt?": instant,
	})
	automationMatches = object(map[string]shape{
		"items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text})), "total": integer, "withheld": arrayOf(text), "problems": arrayOf(text),
	})
	automationRunView = object(map[string]shape{
		"incomingEventId?": id,
		"id":               id, "rule": *object(map[string]shape{"id": id, "isHidden": boolean, "name?": text, "place?": *automationPlace, "isDeleted": boolean, "updatedAt?": instant}),
		"workItem": *object(map[string]shape{"id": id, "key": text, "title": text}), "identityId?": id, "trigger?": *automationEvent, "activityId": id, "happenedAt": instant,
		"initiator?": *object(map[string]shape{"id": id, "name": text}), "state": oneOf("pending", "done", "failed", "skipped", "withheld"),
		"reason?":     oneOf("rule_deleted", "rule_disabled", "rule_changed", "rule_broken", "missing_grant", "excluded", "out_of_place", "work_item_unavailable", "conditions_not_met", "loop", "chain_limit", "attempts_exhausted"),
		"finishedAt?": instant,
	})
	automationRunPage    = object(map[string]shape{"items": arrayOf(*automationRunView), "nextCursor?": id})
	automationRunDetails = object(map[string]shape{
		"run": *automationRunView, "definition?": *automationDefinition, "withheld": arrayOf(text),
		"chain":    arrayOf(*object(map[string]shape{"isHidden": boolean, "runId?": id, "ruleId?": id, "ruleName?": text})),
		"actions":  arrayOf(*object(map[string]shape{"isHidden": boolean, "state?": oneOf("pending", "done", "failed", "skipped"), "reason?": text, "attempt?": integer, "finishedAt?": instant})),
		"attempts": arrayOf(*object(map[string]shape{"number": integer, "startedAt": instant, "finishedAt?": instant, "outcome": oneOf("running", "finished", "error", "interrupted", "lost"), "stoppedAtAction?": integer})),
	})
	replacedChoice = func(kind string) shape {
		return arrayOf(*object(map[string]shape{kind: id, "name": text, "items": integer, "replacementIds": arrayOf(id)}))
	}
	moveImpactView = object(map[string]shape{
		"revision": text, "statuses": replacedChoice("statusId"), "types": replacedChoice("typeId"), "hiddenDiscarded": integer,
		"fields":    arrayOf(*object(map[string]shape{"key": text, "name": text, "isRequired": boolean, "items": integer})),
		"discarded": arrayOf(*object(map[string]shape{"key": text, "name": text, "items": integer})),
	})
	newOrder           = object(map[string]shape{"ids": arrayOf(id), "expectedIds": arrayOf(id)})
	workflowStatusView = object(map[string]shape{"id": id, "name": text, "color": text, "categoryId": id, "effect": categoryEffect})
	requirementKind    = oneOf("field", "custom_field", "relationship", "review_link", "children_finished", "approval")
	childrenPolicy     = oneOf("allow", "warn", "block")
	requirementView    = object(map[string]shape{"id": id, "kind": requirementKind, "key?": text, "name?": text, "isHidden": boolean,
		"approval?": *object(map[string]shape{
			"steps": arrayOf(*object(map[string]shape{"threshold": integer, "reviewers": arrayOf(*object(map[string]shape{"id": id, "name?": text})),
				"roles": arrayOf(*object(map[string]shape{"id": id, "name?": text, "isHidden": boolean}))})),
			"materialFields": arrayOf(*object(map[string]shape{"kind": oneOf("field", "custom_field"), "key?": text, "name?": text, "isHidden": boolean})),
		})})
	workflowView = object(map[string]shape{
		"id": id, "name": text, "description": text, "childrenPolicy": childrenPolicy, "createdAt": instant, "updatedAt": instant,
		"statuses":    arrayOf(*workflowStatusView),
		"transitions": arrayOf(*object(map[string]shape{"id": id, "fromStatusId": id, "toStatusId": id, "requirements": arrayOf(*requirementView)})),
	})
	listWorkflowView = object(map[string]shape{"source": oneOf("list", "project", "none"), "workflow?": *object(map[string]shape{
		"id": id, "name": text, "description": text, "childrenPolicy": childrenPolicy, "createdAt": instant, "updatedAt": instant,
		"statuses": arrayOf(*workflowStatusView),
		"transitions": arrayOf(*object(map[string]shape{"id": id, "fromStatusId": id, "toStatusId": id, "conditions": arrayOf(grantCondition),
			"requirements": arrayOf(*requirementView)})),
	})})
	transitionCheckView = object(map[string]shape{
		"outcome": oneOf("allowed", "confirmation_required", "refused"), "hasTransition": boolean, "isGranted": boolean,
		"requirements": arrayOf(*object(map[string]shape{
			"id": id, "kind": requirementKind, "key?": text, "name?": text, "isMet": boolean, "isHidden": boolean, "approvalState?": oneOf("missing", "pending", "rejected", "invalidated", "met")})),
		"childrenPolicy?": childrenPolicy, "unfinishedChildren": arrayOf(text),
	})
	proposedItem = object(map[string]shape{
		"fields?": mapOf(text), "customFields?": mapOf(text), "reviewLink?": text, "isCreatedByMe?": boolean, "isAssignedToMe?": boolean,
		"relationships?": arrayOf(text),
		"children?":      arrayOf(*object(map[string]shape{"title": text, "statusId": id})),
	})
	transitionGrants = object(map[string]shape{
		"roles":  arrayOf(*object(map[string]shape{"id": id, "name": text, "preset": oneOf("", "owner", "admin", "member", "guest")})),
		"grants": arrayOf(*object(map[string]shape{"roleId": id, "transitionId": id, "conditions": arrayOf(grantCondition)})),
	})
	workflowImpact = object(map[string]shape{
		"impactRevision": text, "hiddenProjects": integer, "hiddenLists": integer,
		"projects":        arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"lists":           arrayOf(*object(map[string]shape{"id": id, "name": text})),
		"statuses":        arrayOf(*object(map[string]shape{"statusId": id, "name": text, "items": integer, "replacementIds": arrayOf(id)})),
		"transitions":     arrayOf(*object(map[string]shape{"id": id, "fromStatusId": id, "toStatusId": id, "roles": arrayOf(text)})),
		"automationRules": arrayOf(*object(map[string]shape{"id": id, "name": text})), "hiddenAutomationRules": integer,
	})
	statusReplacements = arrayOf(*object(map[string]shape{"statusId": id, "replacementId": id}))
	workflowPage       = object(map[string]shape{
		"items": arrayOf(*workflowView), "total": integer, "page": integer, "limit": integer,
	})
	newWorkflowStatus = object(map[string]shape{"name": text, "color": text, "categoryId": id})
	trashSettings     = object(map[string]shape{"retentionDays": integer})
	revision          = object(map[string]shape{"updatedAt": instant})
	newNode           = object(map[string]shape{"name": text, "icon?": text, "parentId?": text})
	newList           = object(map[string]shape{"name": text, "icon?": text, "parentId?": text, "workflowId?": text})
	nodePatch         = object(map[string]shape{"updatedAt": instant, "name?": text, "icon?": text})
	listPatch         = object(map[string]shape{"updatedAt": instant, "name?": text, "icon?": text, "workflowId?": text,
		"statusReplacements?": statusReplacements, "impactRevision?": text})
	nodePlace   = object(map[string]shape{"updatedAt": instant, "parentId": text, "beforeId?": id})
	restriction = object(map[string]shape{"updatedAt": instant, "restricted": boolean})
	healthy     = object(map[string]shape{"status": oneOf("ok")})

	problem = object(map[string]shape{
		"statusCode": integer,
		"errorCode": oneOf(
			"VALIDATION_FAILED", "BAD_REQUEST", "AUTH_UNAUTHENTICATED", "AUTH_INVALID_CREDENTIALS",
			"AUTH_INVALID_REFRESH_TOKEN", "AUTH_INVALID_TOKEN", "AUTH_INVALID_CURRENT_PASSWORD",
			"AUTH_EMAIL_NOT_VERIFIED", "AUTH_REGISTRATION_CLOSED", "AUTH_FORBIDDEN",
			"AUTH_NO_IDENTITY", "AUTH_IDENTITY_REQUIRED", "AUTH_IDENTITY_UNAVAILABLE",
			"AUTH_EMAIL_DOMAIN_NOT_ALLOWED", "AUTH_LOCAL_SIGN_IN_DISABLED",
			"REGISTRATION_MODE_UNAVAILABLE", "SIGN_IN_PROVIDER_REQUIRED", "INVITATION_UNAVAILABLE", "PUSH_UNAVAILABLE",
			"WORKSPACE_CHANGED", "WORKSPACE_OWNER_INELIGIBLE", "WORKSPACE_SLUG_RESERVED", "WORKSPACE_SLUG_TAKEN",
			"WORKSPACE_OWNER_PROTECTED", "WORKSPACE_MEMBER_EXISTS", "WORKSPACE_INVITATION_CLOSED", "WORKSPACE_SUCCESSOR_INELIGIBLE",
			"ROLE_CHANGED", "ROLE_IN_USE", "ASSIGNMENTS_CHANGED", "PERMISSION_UNAVAILABLE", "DELEGATION_EXCEEDED",
			"PROJECT_IDENTIFIER_TAKEN", "PROJECT_CHANGED", "PROJECT_ARCHIVED", "PUBLIC_SHARING_DISABLED", "TREE_CHANGED", "PAGE_CHANGED", "PAGE_OWNER_EXCLUDED", "PAGE_HIDDEN_SUB_PAGES", "PAGE_TEMPLATE_CHANGED", "PAGE_VERSION_NAMED", "PAGE_VERSION_UNUSABLE", "PAGE_EXPORT_TOO_LARGE", "PAGE_EXPORT_BUSY", "MOVE_INTO_DESCENDANT", "MOVE_OUTSIDE_PROJECT", "RESTORE_PARENT_UNAVAILABLE", "STATUS_CATEGORY_CHANGED", "STATUS_CATEGORY_NAME_TAKEN", "STATUS_CATEGORY_IN_USE",
			"WORK_ITEM_TYPE_CHANGED", "WORK_ITEM_TYPE_NAME_TAKEN", "WORK_ITEM_TYPE_IN_USE", "WORK_ITEM_PRIORITY_CHANGED", "WORK_ITEM_PRIORITY_NAME_TAKEN", "WORK_ITEM_PRIORITY_IN_USE",
			"ESTIMATION_SCALE_CHANGED", "ESTIMATION_SCALE_NAME_TAKEN", "ESTIMATION_SCALE_IN_USE", "ESTIMATION_VALUE_IN_USE",
			"CYCLE_CHANGED", "CYCLES_OVERLAP", "CYCLE_ALREADY_ACTIVE", "CYCLE_NOT_PLANNED", "CYCLE_CLOSED", "CYCLE_NOT_ACTIVE", "CYCLE_NOT_CLOSED", "CYCLE_ALREADY_TRANSFERRED", "WORK_ITEM_IN_ACTIVE_CYCLE", "PARALLEL_CYCLES_IN_USE",
			"INTAKE_FORM_CHANGED", "INTAKE_FORM_ARCHIVED", "INTAKE_DESTINATION_UNAVAILABLE", "INTAKE_ATTACHMENT_REQUIRED",
			"INTAKE_REQUEST_CHANGED", "INTAKE_TRANSITION_NOT_ALLOWED", "INTAKE_DUPLICATE_CYCLE", "TRIAGE_STATUS_CHANGED", "TRIAGE_STATUS_NAME_TAKEN",
			"MODULE_CHANGED", "MODULE_ARCHIVED", "COMMENT_CHANGED", "REMINDER_DELIVERED",
			"TIME_ENTRY_CHANGED", "TIME_TRACKING_DISABLED", "TIMER_ALREADY_OPEN", "TIMER_ALREADY_RUNNING", "TIMER_NOT_RUNNING", "TIMER_NOT_PAUSED", "TIMER_NOT_STOPPED", "RECURRING_WORK_ITEM_CHANGED", "RECURRING_WORK_ITEM_PAUSED", "TIMESHEET_TOO_LARGE", "TIMESHEET_EXPORT_LIMIT", "TIMESHEET_EXPORT_NOT_READY", "TIMESHEET_EXPORT_OUTDATED", "EXPORT_LIMIT", "EXPORT_NOT_READY", "EXPORT_OUTDATED",
			"LABEL_CHANGED", "LABEL_NAME_TAKEN", "WORK_ITEM_CHANGED", "LIST_WITHOUT_WORKFLOW", "WORK_ITEM_DRAFT_CHANGED", "WORK_ITEM_DRAFT_USED", "WORK_ITEM_TEMPLATE_CHANGED", "SAVED_VIEW_CHANGED", "DASHBOARD_CHANGED", "SAVED_VIEW_NOT_PUBLISHABLE", "AUTOMATION_RULE_CHANGED", "APPROVAL_CHANGED", "APPROVAL_OPEN", "APPROVAL_STEP_NOT_OPEN", "APPROVAL_ALREADY_DECIDED", "APPROVAL_OUT_OF_REACH", "APPROVAL_ALREADY_MET",
			"RELATIONSHIP_KIND_CHANGED", "RELATIONSHIP_KIND_NAME_TAKEN", "RELATIONSHIP_KIND_IN_USE", "RELATIONSHIP_EXISTS", "WORK_ITEM_CYCLE", "WORK_ITEM_ARCHIVED", "WORK_ITEM_HIDDEN_SUB_ITEMS",
			"ATTACHMENT_TYPE_NOT_ALLOWED", "ATTACHMENT_TOO_LARGE", "ATTACHMENT_QUOTA_EXCEEDED", "ATTACHMENT_LIMIT", "ATTACHMENT_NOT_UPLOADED", "ATTACHMENT_MISMATCH", "ATTACHMENT_EXPIRED", "ATTACHMENT_COMPLETE",
			"CUSTOM_FIELD_CHANGED", "CUSTOM_FIELD_KEY_TAKEN", "CUSTOM_FIELD_IN_USE", "FIELD_CONFIGURATION_CHANGED",
			"WORKFLOW_CHANGED", "WORKFLOW_NAME_TAKEN", "WORKFLOW_IN_USE", "STATUS_NAME_TAKEN", "TRANSITION_EXISTS", "IMPACT_CHANGED", "STATUS_REPLACEMENT_REQUIRED", "STATUS_EFFECT_MISMATCH", "MOVE_MAPPING_REQUIRED", "MOVE_HIDDEN_SUB_ITEMS", "WORK_ITEM_EDITS_REFUSED",
			"STATUS_CHANGED", "TRANSITION_REQUIREMENTS_UNMET", "TRANSITION_CONFIRMATION_REQUIRED", "NOT_FOUND", "USER_EMAIL_TAKEN",
			"USER_CANNOT_DELETE_SELF", "USER_LAST_ADMINISTRATOR", "ROLE_NAME_TAKEN", "ROLE_PROTECTED", "CONFLICT", "JOB_CHANGED", "RATE_LIMITED",
			"INTERNAL_ERROR", "SERVICE_UNAVAILABLE",
		),
		"message": text,
		"details?": arrayOf(*object(map[string]shape{"field": text, "errors": arrayOf(text),
			"errorCode?": oneOf("VALIDATION_FAILED", "AUTH_FORBIDDEN", "NOT_FOUND", "STATUS_CHANGED", "WORK_ITEM_CHANGED", "PROJECT_ARCHIVED", "WORK_ITEM_ARCHIVED",
				"TRANSITION_REQUIREMENTS_UNMET", "TRANSITION_CONFIRMATION_REQUIRED"),
			"requirement?":        *object(map[string]shape{"id?": id, "kind": requirementKind, "key?": text, "name?": text, "isHidden": boolean, "approvalState?": oneOf("missing", "pending", "rejected", "invalidated")}),
			"unfinishedSubItems?": *object(map[string]shape{"items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text})), "total": integer, "hiddenCount": integer}),
			"conflictingItems?":   *object(map[string]shape{"items": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text})), "total": integer, "hiddenCount": integer})})),
	})
)

// operation is what the HTTP contract promises for one operation. Every
// failure answers with problem.
type operation struct {
	method, path string
	public       bool
	query        map[string]shape
	// queryRequired tells that every query parameter is required, not optional.
	queryRequired bool
	request       *shape // nil when the operation takes no body
	status        int    // of a successful reply
	reply         *shape // nil when the reply is empty
	cookie        bool   // the reply sets or clears the refresh cookie
}

// operations lists the whole HTTP API by operationId, the name client
// generators use. Describe a new operation here and in configs/openapi.yaml.
var operations = map[string]operation{
	"HealthService_Live":   {method: "GET", path: "/livez", public: true, status: 200, reply: healthy},
	"HealthService_Check":  {method: "GET", path: "/health", public: true, status: 200, reply: healthy},
	"HealthService_Check2": {method: "GET", path: "/readyz", public: true, status: 200, reply: healthy},

	"AuthService_GetAdmission": {method: "GET", path: "/api/v1/auth/admission", public: true, status: 200, reply: object(map[string]shape{
		"registrationMode": oneOf("closed", "invitation_only", "open", "approved_domains"), "localSignInEnabled": boolean})},
	"AuthService_Register": {method: "POST", path: "/api/v1/auth/register", public: true, status: 201, reply: userView,
		request: object(map[string]shape{"email": email, "password": text, "name": text})},
	"AuthService_VerifyEmail": {method: "POST", path: "/api/v1/auth/email/verify", public: true, status: 204,
		request: object(map[string]shape{"token": text})},
	"AuthService_ResendVerification": {method: "POST", path: "/api/v1/auth/email/resend", public: true, status: 202,
		request: object(map[string]shape{"email": email})},
	"AuthService_ForgotPassword": {method: "POST", path: "/api/v1/auth/password/forgot", public: true, status: 202,
		request: object(map[string]shape{"email": email})},
	"AuthService_ResetPassword": {method: "POST", path: "/api/v1/auth/password/reset", public: true, status: 204,
		request: object(map[string]shape{"token": text, "password": text})},
	"AuthService_ChangePassword": {method: "POST", path: "/api/v1/auth/password/change", status: 204,
		request: object(map[string]shape{"currentPassword": text, "newPassword": text})},
	"AuthService_Login": {method: "POST", path: "/api/v1/auth/login", public: true, status: 200, reply: loginResult, cookie: true,
		request: object(map[string]shape{"email": email, "password": text})},
	"AuthService_Refresh": {method: "POST", path: "/api/v1/auth/refresh", public: true, status: 200, reply: tokenPair, cookie: true,
		request: object(map[string]shape{"refreshToken?": text})},
	"AuthService_SelectIdentity": {method: "POST", path: "/api/v1/auth/identity", status: 200, reply: selection,
		request: object(map[string]shape{"identityType": identityType})},
	"AuthService_Logout":     {method: "POST", path: "/api/v1/auth/logout", status: 204, cookie: true},
	"AuthService_GetProfile": {method: "GET", path: "/api/v1/auth/me", status: 200, reply: userView},
	"AuthService_UpdateProfile": {method: "PATCH", path: "/api/v1/auth/me", status: 200, reply: userView,
		request: object(map[string]shape{"name": text})},

	"PushService_SavePushSubscription": {method: "PUT", path: "/api/v1/auth/push-subscription", status: 204,
		request: object(map[string]shape{"endpoint": text, "keys": *object(map[string]shape{"p256dh": text, "auth": text})})},
	"PushService_DeletePushSubscription": {method: "DELETE", path: "/api/v1/auth/push-subscription", status: 204},
	"PreferencesService_GetPreferences":  {method: "GET", path: "/api/v1/auth/me/preferences", status: 200, reply: preferencesView},
	"PreferencesService_UpdatePreferences": {method: "PATCH", path: "/api/v1/auth/me/preferences", status: 200, reply: preferencesView,
		request: object(map[string]shape{
			"theme?": oneOf("system", "light", "dark"), "accent?": oneOf("black", "indigo", "violet", "blue", "teal", "green", "orange", "rose"),
			"density?": oneOf("compact", "standard", "comfortable"), "fontSize?": oneOf("small", "medium", "large"),
			"motion?": oneOf("system", "reduced"), "sidebarAppearance?": oneOf("neutral", "accent"),
			"language?": oneOf("", "en", "id"), "timeZone?": text, "dateFormat?": oneOf("medium", "dmy", "mdy", "iso"),
			"timeFormat?": oneOf("24h", "12h"), "firstWeekday?": oneOf("monday", "saturday", "sunday"), "singleKeyShortcuts?": boolean,
		})},

	"SessionService_ListMySessions":      {method: "GET", path: "/api/v1/auth/sessions", status: 200, reply: &sessionViews},
	"SessionService_RevokeMySession":     {method: "DELETE", path: "/api/v1/auth/sessions/{id}", status: 204},
	"SessionService_RevokeOtherSessions": {method: "DELETE", path: "/api/v1/auth/sessions", status: 204},
	"SessionService_ListSessions": {method: "GET", path: "/api/v1/sessions", status: 200, reply: userSessionPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"SessionService_ListUserSessions":  {method: "GET", path: "/api/v1/users/{id}/sessions", status: 200, reply: &sessionViews},
	"SessionService_RevokeUserSession": {method: "DELETE", path: "/api/v1/users/{id}/sessions/{sessionId}", status: 204},

	"UserService_ListUsers": {method: "GET", path: "/api/v1/users", status: 200, reply: userPage,
		query: map[string]shape{"page": integer, "limit": integer, "search": text, "identity": identityType}},
	"UserService_GetUser": {method: "GET", path: "/api/v1/users/{id}", status: 200, reply: userView},
	"UserService_CreateUser": {method: "POST", path: "/api/v1/users", status: 201, reply: userView,
		request: object(map[string]shape{"email": email, "password": text, "name": text, "roleIds?": arrayOf(id), "emailVerified?": boolean})},
	"UserService_UpdateUser": {method: "PATCH", path: "/api/v1/users/{id}", status: 200, reply: userView,
		request: object(map[string]shape{"email?": email, "password?": text, "name?": text, "roleIds?": arrayOf(id), "emailVerified?": boolean})},
	"UserService_SetUserIdentity": {method: "PUT", path: "/api/v1/users/{id}/identities/{identityType}", status: 200, reply: userView,
		request: object(map[string]shape{"enabled": boolean})},
	"UserService_DeleteUser": {method: "DELETE", path: "/api/v1/users/{id}", status: 204},

	"RoleService_ListRoles": {method: "GET", path: "/api/v1/roles", status: 200, reply: &roleViews},
	"RoleService_GetRole":   {method: "GET", path: "/api/v1/roles/{id}", status: 200, reply: roleView},
	"RoleService_CreateRole": {method: "POST", path: "/api/v1/roles", status: 201, reply: roleView,
		request: object(map[string]shape{"name": text, "description?": text, "permissions": permissions})},
	"RoleService_UpdateRole": {method: "PATCH", path: "/api/v1/roles/{id}", status: 200, reply: roleView,
		request: object(map[string]shape{"name?": text, "description?": text, "permissions?": permissions})},
	"RoleService_DeleteRole":            {method: "DELETE", path: "/api/v1/roles/{id}", status: 204},
	"PermissionService_ListPermissions": {method: "GET", path: "/api/v1/permissions", status: 200, reply: &permissions},

	"SystemService_ListAuditEvents": {method: "GET", path: "/api/v1/audit-events", status: 200,
		reply: new(arrayOf(*object(map[string]shape{"occurredAt": instant, "action": text, "outcome": text, "actorId": text, "requestId": text})))},
	"SystemService_GetSystemHealth": {method: "GET", path: "/api/v1/system-health", status: 200,
		reply: object(map[string]shape{"version": text, "checkedAt": instant, "database": boolean, "redis": boolean, "consumers?": integer,
			"pending": integer, "scheduled": integer, "processing": integer, "failed": integer})},
	"JobService_ListJobs": {method: "GET", path: "/api/v1/jobs", status: 200, query: map[string]shape{"state": text, "page": integer},
		reply: object(map[string]shape{"counts": mapOf(integer), "hasMore": boolean, "items": arrayOf(*object(map[string]shape{
			"id": id, "kind": text, "state": oneOf("pending", "scheduled", "processing", "completed", "failed", "expired", "cancelled"),
			"createdAt": instant, "updatedAt": instant, "availableAt": instant, "canRetry": boolean, "canCancel": boolean, "outcome": text, "previousAttempts": integer,
			"attempts": arrayOf(*object(map[string]shape{"startedAt": instant, "durationMs": integer, "result": text, "manual": boolean})),
		}))})},
	"JobService_ChangeJob":               {method: "POST", path: "/api/v1/jobs/{id}", status: 200, request: object(map[string]shape{"action": oneOf("retry", "cancel")}), reply: object(map[string]shape{"state": text})},
	"StorageService_QueueStorageCleanup": {method: "POST", path: "/api/v1/storage/cleanup", status: 200, reply: object(map[string]shape{"queued": boolean})},
	"StorageService_UpdateStoragePolicy": {method: "PUT", path: "/api/v1/storage/policy", status: 200, request: object(map[string]shape{"maxFileMb": integer, "workspaceQuotaMb": integer, "allowedTypes": arrayOf(text)}), reply: object(map[string]shape{"saved": boolean})},
	"StorageService_GetDiagnostics":      {method: "GET", path: "/api/v1/storage/diagnostics", status: 200, reply: storageDiagnostics},

	"SettingsService_GetGeneralSettings":    {method: "GET", path: "/api/v1/settings/general", status: 200, reply: generalSettings},
	"SettingsService_UpdateGeneralSettings": {method: "PUT", path: "/api/v1/settings/general", status: 200, reply: generalSettings, request: generalSettings},
	"SettingsService_GetPublicSharing":      {method: "GET", path: "/api/v1/settings/public-sharing", status: 200, reply: publicSharing},
	"SettingsService_UpdatePublicSharing": {method: "PUT", path: "/api/v1/settings/public-sharing", status: 200, reply: publicSharing,
		request: object(map[string]shape{"enabled": boolean})},
	"SettingsService_GetAdmissionSettings": {method: "GET", path: "/api/v1/settings/admission", status: 200, reply: admissionSettings},
	"SettingsService_UpdateAdmissionSettings": {method: "PUT", path: "/api/v1/settings/admission", status: 200, reply: admissionSettings,
		request: admissionSettings},

	"InvitationService_ListInvitations": {method: "GET", path: "/api/v1/invitations", status: 200, reply: invitationPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"InvitationService_IssueInvitation": {method: "POST", path: "/api/v1/invitations", status: 201,
		reply: object(map[string]shape{"invitation": *invitationView, "token": text}), request: object(map[string]shape{"email": email})},
	"InvitationService_RevokeInvitation": {method: "DELETE", path: "/api/v1/invitations/{id}", status: 204},
	"InvitationService_AcceptInvitation": {method: "POST", path: "/api/v1/auth/invitations/accept", public: true, status: 201, reply: userView,
		request: object(map[string]shape{"token": text, "name": text, "password": text})},

	"ServiceAccountService_IssueServiceAccount": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/service-accounts", status: 201,
		request: object(map[string]shape{"name": text, "actions": arrayOf(text), "expiresAt": instant, "assignments": arrayOf(*object(map[string]shape{"scopeId": id, "roleIds": arrayOf(id)}))}), reply: object(map[string]shape{"token": *personalTokenView, "secret": text})},
	"ServiceAccountService_ListServiceAccounts": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/service-accounts", status: 200, query: map[string]shape{"page": integer, "limit": integer},
		reply: object(map[string]shape{"items": arrayOf(*personalTokenView), "total": integer, "page": integer, "limit": integer})},
	"ServiceAccountService_RevokeServiceAccount": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/service-accounts/{id}", status: 204},

	"WebhookService_RedeliverWebhookEvent": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/webhooks/{id}/events/{eventId}/redeliver", status: 204},
	"WebhookService_CreateWebhook":         {method: "POST", path: "/api/v1/workspaces/{workspaceId}/webhooks", status: 201, request: object(map[string]shape{"url": text, "groups": arrayOf(text), "projectId?": text, "statusId?": text}), reply: object(map[string]shape{"id": id, "secret": text})},
	"WebhookService_ListWebhooks":          {method: "GET", path: "/api/v1/workspaces/{workspaceId}/webhooks", status: 200, query: map[string]shape{"page": integer, "limit": integer}, reply: object(map[string]shape{"items": arrayOf(*webhookView), "total": integer, "page": integer, "limit": integer})},
	"WebhookService_RotateWebhook":         {method: "POST", path: "/api/v1/workspaces/{workspaceId}/webhooks/{id}/rotate", status: 200, reply: object(map[string]shape{"id": id, "secret": text})},
	"WebhookService_DisableWebhook":        {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/webhooks/{id}", status: 204},
	"WebhookService_ListWebhookEvents":     {method: "GET", path: "/api/v1/workspaces/{workspaceId}/webhooks/{id}/events", status: 200, query: map[string]shape{"page": integer, "limit": integer}, reply: object(map[string]shape{"items": arrayOf(*webhookEventView), "total": integer, "page": integer, "limit": integer})},
	"PersonalTokenService_IssuePersonalToken": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/personal-tokens", status: 201,
		request: object(map[string]shape{"name": text, "actions": arrayOf(text), "expiresAt": instant}), reply: object(map[string]shape{"token": *personalTokenView, "secret": text})},
	"PersonalTokenService_ListPersonalTokens": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/personal-tokens", status: 200, query: map[string]shape{"page": integer, "limit": integer},
		reply: object(map[string]shape{"items": arrayOf(*personalTokenView), "total": integer, "page": integer, "limit": integer})},
	"PersonalTokenService_RevokePersonalToken": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/personal-tokens/{id}", status: 204},

	"WorkspaceService_CreateWorkspace": {method: "POST", path: "/api/v1/workspaces", status: 201, reply: workspaceView,
		request: object(map[string]shape{"name": text, "slug": text, "ownerEmail?": email})},
	"WorkspaceService_ListWorkspaces": {method: "GET", path: "/api/v1/workspaces", status: 200, reply: workspacePageView,
		query: map[string]shape{"page": integer, "limit": integer}},
	"WorkspaceService_GetWorkspace": {method: "GET", path: "/api/v1/workspaces/{workspaceId}", status: 200, reply: workspaceView},
	"WorkspaceService_UpdateWorkspace": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}", status: 200, reply: workspaceView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "slug?": text})},
	"WorkspaceService_TransferOwnership": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/transfer-ownership", status: 200, reply: workspaceView,
		request: object(map[string]shape{"successorId": id})},
	"WorkspaceService_FindWorkspace": {method: "GET", path: "/api/v1/workspace-addresses/{slug}", status: 200, reply: workspaceView},
	"WorkspaceService_ListInstallationWorkspaces": {method: "GET", path: "/api/v1/admin/workspaces", status: 200, reply: installedWorkspacePage,
		query: map[string]shape{"page": integer, "limit": integer}},

	"TreeService_GetTree": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/tree", status: 200, reply: treeView},
	"TreeService_ListProjectLists": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/lists", status: 200, reply: nodePage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"TreeService_CreateFolder":   {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/folders", status: 201, reply: nodeView, request: newNode},
	"TreeService_CreateList":     {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/lists", status: 201, reply: nodeView, request: newList},
	"TreeService_GetFolder":      {method: "GET", path: "/api/v1/workspaces/{workspaceId}/folders/{folderId}", status: 200, reply: nodeView},
	"TreeService_GetList":        {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}", status: 200, reply: nodeView},
	"TreeService_UpdateFolder":   {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/folders/{folderId}", status: 200, reply: nodeView, request: nodePatch},
	"TreeService_UpdateList":     {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}", status: 200, reply: nodeView, request: listPatch},
	"TreeService_MoveFolder":     {method: "POST", path: "/api/v1/workspaces/{workspaceId}/folders/{folderId}/move", status: 200, reply: nodeView, request: nodePlace},
	"TreeService_RestrictFolder": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/folders/{folderId}/restriction", status: 200, reply: nodeView, request: restriction},
	"TreeService_MoveList":       {method: "POST", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/move", status: 200, reply: nodeView, request: nodePlace},

	"PageService_ListPages": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*pageView), "total": integer, "page": integer, "limit": integer}),
		query: map[string]shape{"query": text, "page": integer, "limit": integer}},
	"PageService_CreatePage": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages", status: 201, reply: pageView,
		request: object(map[string]shape{"title": text, "icon?": text, "parentKind": pagePlace, "parentId": id, "visibility?": oneOf("inherited", "private"), "templateId?": id})},
	"PageService_GetPage": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}", status: 200, reply: pageView},
	"PageService_GetPageContent": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/content", status: 200,
		reply: object(map[string]shape{"revision": integer, "content": mapOf(anyValue), "text": text})},
	"PageService_ListPageReferences": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/references", status: 200,
		reply: object(map[string]shape{"revision": integer, "items": arrayOf(*pageReferenceView)})},
	"PageService_ListMentionableMembers": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/mentionable-members", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*object(map[string]shape{"id": id, "name": text, "email": text})), "total": integer, "page": integer, "limit": integer}),
		query: map[string]shape{"query": text, "page": integer, "limit": integer}},
	"PageService_ExportPage": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/export", status: 200, reply: &shape{kind: "string", format: "binary"},
		query: map[string]shape{"format": text}, queryRequired: true},
	"PageAttachmentService_ListPageAttachments": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments", status: 200, reply: attachmentsView},
	"PageAttachmentService_CreatePageAttachment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments", status: 201, reply: attachmentUpload,
		request: object(map[string]shape{"name": text, "contentType": text, "sizeBytes": integer})},
	"PageAttachmentService_ConfirmPageAttachment":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments/{attachmentId}/confirmation", status: 200, reply: attachmentView},
	"PageAttachmentService_RenewPageUploadLink":    {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments/{attachmentId}/upload-link", status: 200, reply: attachmentUpload},
	"PageAttachmentService_CancelPageUpload":       {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments/{attachmentId}", status: 204},
	"PageAttachmentService_CreatePageDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/attachments/{attachmentId}/download-link", status: 200, reply: attachmentDownload},
	"PageTemplateService_ListPageTemplates": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/page-templates", status: 200, reply: new(arrayOf(*pageTemplateView)),
		query: map[string]shape{"parentKind": pagePlace, "parentId": id}},
	"PageTemplateService_CreatePageTemplate": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/page-templates", status: 201, reply: pageTemplateView,
		request: object(map[string]shape{"projectId?": text, "name": text, "description?": text, "pageId?": id})},
	"PageTemplateService_GetPageTemplateContent": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/page-templates/{templateId}/content", status: 200,
		reply: object(map[string]shape{"updatedAt": instant, "content": mapOf(anyValue), "references": arrayOf(*pageReferenceView)}),
		query: map[string]shape{"parentKind": pagePlace, "parentId": id}},
	"PageTemplateService_UpdatePageTemplate": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/page-templates/{templateId}", status: 200, reply: pageTemplateView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "pageId?": id, "content?": mapOf(anyValue)})},
	"PageTemplateService_DeletePageTemplate": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/page-templates/{templateId}", status: 204},
	"PageTemplateService_CreatePageTemplateDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/page-templates/{templateId}/attachments/{attachmentId}/download-link", status: 200, reply: attachmentDownload,
		request: object(map[string]shape{"parentKind?": pagePlace, "parentId?": id})},
	"PageVersionService_ListPageVersions": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*pageVersionView), "total": integer, "page": integer, "limit": integer}),
		query: map[string]shape{"page": integer, "limit": integer}},
	"PageVersionService_CreatePageVersion": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions", status: 201, reply: pageVersionView,
		request: object(map[string]shape{"name": text})},
	"PageVersionService_GetPageVersion": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions/{versionId}", status: 200,
		reply: object(map[string]shape{"version": *pageVersionView, "content": mapOf(anyValue), "text": text, "references": arrayOf(*pageReferenceView)})},
	"PageVersionService_UpdatePageVersion": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions/{versionId}", status: 200, reply: pageVersionView,
		request: object(map[string]shape{"name": text})},
	"PageVersionService_DeletePageVersion": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions/{versionId}", status: 204},
	"PageVersionService_RestorePageVersion": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/versions/{versionId}/restore", status: 200, reply: pageVersionView,
		request: object(map[string]shape{"revision?": integer})},
	"PageVersionService_ComparePageVersions": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comparison", status: 200, reply: pageComparison,
		query: map[string]shape{"from": id, "to": id}},
	"PageVersionService_GetPageVersionSettings":    {method: "GET", path: "/api/v1/workspaces/{workspaceId}/page-version-settings", status: 200, reply: pageVersionSettings},
	"PageVersionService_UpdatePageVersionSettings": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/page-version-settings", status: 200, reply: pageVersionSettings, request: pageVersionSettings},
	"PageService_UpdatePage": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}", status: 200, reply: pageView,
		request: object(map[string]shape{"updatedAt": instant, "title?": text, "icon?": text})},
	"PageService_MovePage": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/move", status: 200, reply: pageView,
		request: object(map[string]shape{"updatedAt": instant, "parentKind": pagePlace, "parentId": id, "beforeId?": id})},
	"PageService_GetPageSharing": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/sharing", status: 200, reply: pageSharingView},
	"PageService_SharePage": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/sharing", status: 200, reply: pageSharingView,
		request: object(map[string]shape{"updatedAt": instant, "visibility": pageVisibility,
			"people?": arrayOf(*object(map[string]shape{"id": id, "permissions?": arrayOf(chosenPagePermission)}))})},
	"PageService_PublishPage":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/publish", status: 200, reply: pageView},
	"PageService_WithdrawPage": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/withdraw", status: 200, reply: pageView},
	"PageService_ListPagePublications": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/publications", status: 200,
		reply: &publicationHistory},
	"PublicPageService_ReadPublicPage": {method: "POST", path: "/api/v1/public/pages/read", public: true, status: 200,
		reply: object(map[string]shape{"title": text, "content": mapOf(anyValue),
			"attachments": arrayOf(*object(map[string]shape{"id": id, "name": text, "contentType": text, "sizeBytes": integer}))}),
		request: object(map[string]shape{"token": text})},
	"PublicPageService_CreatePublicPageDownloadLink": {method: "POST", path: "/api/v1/public/pages/download-link", public: true, status: 200, reply: attachmentDownload,
		request: object(map[string]shape{"token": text, "attachmentId": text})},
	"PageService_ListRecentPages": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/recent-pages", status: 200,
		reply: new(arrayOf(*object(map[string]shape{"page": *pageView, "openedAt": instant}))), query: map[string]shape{"limit": integer}},
	"PageService_VisitPage": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/recent-pages/{pageId}", status: 204},

	"TrashService_DeletePage":     {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}", status: 204},
	"TrashService_DeleteProject":  {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}", status: 204},
	"TrashService_DeleteFolder":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/folders/{folderId}", status: 204},
	"TrashService_DeleteList":     {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}", status: 204},
	"TrashService_DeleteWorkItem": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}", status: 204},
	"TrashService_ListTrash": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/trash", status: 200, reply: trashPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"TrashService_RestoreDeletion": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/trash/{deletionId}/restore", status: 204,
		request: object(map[string]shape{"parentId?": text})},
	"TrashService_PurgeDeletion":       {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/trash/{deletionId}", status: 204},
	"TrashService_GetTrashSettings":    {method: "GET", path: "/api/v1/workspaces/{workspaceId}/trash-settings", status: 200, reply: trashSettings},
	"TrashService_UpdateTrashSettings": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/trash-settings", status: 200, reply: trashSettings, request: trashSettings},

	"StatusCategoryService_ListStatusCategories": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/status-categories", status: 200, reply: statusCategories},
	"StatusCategoryService_CreateStatusCategory": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/status-categories", status: 201, reply: statusCategoryView,
		request: object(map[string]shape{"name": text, "color": text, "isStarted?": boolean, "isCompleted?": boolean, "isCancelled?": boolean})},
	"StatusCategoryService_UpdateStatusCategory": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", status: 200, reply: statusCategoryView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text, "isStarted?": boolean, "isCompleted?": boolean, "isCancelled?": boolean})},
	"StatusCategoryService_ArrangeStatusCategories": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/status-categories/order", status: 200, reply: statusCategories,
		request: object(map[string]shape{"ids": arrayOf(id), "expectedIds": arrayOf(id)})},
	"StatusCategoryService_DeleteStatusCategory": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/status-categories/{categoryId}", status: 204},

	"WorkItemTypeService_ListWorkItemTypes": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-types", status: 200, reply: new(arrayOf(*workItemTypeView))},
	"WorkItemTypeService_CreateWorkItemType": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-types", status: 201, reply: workItemTypeView,
		request: object(map[string]shape{"name": text, "color": text, "icon?": text, "description?": text})},
	"WorkItemTypeService_UpdateWorkItemType": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-item-types/{typeId}", status: 200, reply: workItemTypeView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text, "icon?": text, "description?": text})},
	"WorkItemTypeService_ArrangeWorkItemTypes": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-item-types/order", status: 200, reply: new(arrayOf(*workItemTypeView)), request: newOrder},
	"WorkItemTypeService_DeleteWorkItemType":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-item-types/{typeId}", status: 204},

	"WorkItemPriorityService_ListWorkItemPriorities": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-priorities", status: 200, reply: new(arrayOf(*priorityView))},
	"WorkItemPriorityService_CreateWorkItemPriority": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-priorities", status: 201, reply: priorityView,
		request: object(map[string]shape{"name": text, "color": text, "icon?": text})},
	"WorkItemPriorityService_UpdateWorkItemPriority": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-item-priorities/{priorityId}", status: 200, reply: priorityView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text, "icon?": text})},
	"WorkItemPriorityService_ArrangeWorkItemPriorities": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-item-priorities/order", status: 200, reply: new(arrayOf(*priorityView)), request: newOrder},
	"WorkItemPriorityService_DeleteWorkItemPriority":    {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-item-priorities/{priorityId}", status: 204},

	"EstimationScaleService_ListEstimationScales": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/estimation-scales", status: 200, reply: new(arrayOf(*estimationScaleView))},
	"EstimationScaleService_CreateEstimationScale": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/estimation-scales", status: 201, reply: estimationScaleView,
		request: object(map[string]shape{"name": text, "kind": scaleKind, "values": newEstimationValues})},
	"EstimationScaleService_UpdateEstimationScale": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/estimation-scales/{scaleId}", status: 200, reply: estimationScaleView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "values?": newEstimationValues})},
	"EstimationScaleService_DeleteEstimationScale": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/estimation-scales/{scaleId}", status: 204},

	"RelationshipKindService_ListRelationshipKinds": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/relationship-kinds", status: 200, reply: new(arrayOf(*relationshipKindView))},
	"RelationshipKindService_CreateRelationshipKind": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/relationship-kinds", status: 201, reply: relationshipKindView,
		request: object(map[string]shape{"name": text, "inverseName?": text, "isDirectional?": boolean})},
	"RelationshipKindService_UpdateRelationshipKind": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/relationship-kinds/{kindId}", status: 200, reply: relationshipKindView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "inverseName?": text})},
	"RelationshipKindService_DeleteRelationshipKind": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/relationship-kinds/{kindId}", status: 204},

	"AttachmentService_ListAttachments": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments", status: 200, reply: attachmentsView},
	"AttachmentService_CreateAttachment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments", status: 201, reply: attachmentUpload,
		request: object(map[string]shape{"name": text, "contentType": text, "sizeBytes": integer})},
	"AttachmentService_ConfirmAttachment":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/confirmation", status: 200, reply: attachmentView},
	"AttachmentService_RenewUploadLink":    {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/upload-link", status: 200, reply: attachmentUpload},
	"AttachmentService_CancelUpload":       {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}", status: 204},
	"AttachmentService_CreateDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/attachments/{attachmentId}/download-link", status: 200, reply: attachmentDownload},
	"CommentService_ListCommentThreads": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comment-threads", status: 200, reply: commentThreadsView,
		query: map[string]shape{"cursor": text, "limit": integer}},
	"CommentService_GetCommentThread": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/thread", status: 200, reply: commentThreadView},
	"CommentService_ListCommentReplies": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/replies", status: 200, reply: commentRepliesView,
		query: map[string]shape{"cursor": text, "limit": integer}},
	"CommentService_CreateComment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments", status: 201, reply: commentView,
		request: object(map[string]shape{"body": text, "threadId?": id})},
	"CommentService_UpdateComment": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}", status: 200, reply: commentView,
		request: object(map[string]shape{"updatedAt": instant, "body": text})},
	"CommentService_DeleteComment": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}", status: 204},
	"TimeEntryService_ListTimeEntries": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries", status: 200, reply: timeEntriesView,
		query: map[string]shape{"cursor": text, "limit": integer}},
	"TimeEntryService_ListOpenTimers": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/timers", status: 200, reply: new(openTimers)},
	"TimeEntryService_CreateTimeEntry": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries", status: 201, reply: timeEntryView,
		request: object(map[string]shape{"description": text, "intervals": timeSpans})},
	"TimeEntryService_StartTimer": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/timers", status: 201, reply: timeEntryView,
		request: object(map[string]shape{"description?": text})},
	"TimeEntryService_PauseTimer": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}/pause", status: 200, reply: timeEntryView,
		request: object(map[string]shape{"updatedAt": instant})},
	"TimeEntryService_ResumeTimer": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}/resume", status: 200, reply: timeEntryView,
		request: object(map[string]shape{"updatedAt": instant})},
	"TimeEntryService_StopTimer": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}/stop", status: 200, reply: timeEntryView,
		request: object(map[string]shape{"updatedAt": instant, "description?": text})},
	"TimeEntryService_UpdateTimeEntry": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}", status: 200, reply: timeEntryView,
		request: object(map[string]shape{"updatedAt": instant, "description?": text, "intervals?": timeSpans})},
	"TimeEntryService_DeleteTimeEntry":     {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/time-entries/{entryId}", status: 204},
	"CommentService_AddCommentReaction":    {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/reactions/{reaction}", status: 200, reply: commentView},
	"CommentService_RemoveCommentReaction": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/reactions/{reaction}", status: 200, reply: commentView},
	"CommentService_PinCommentThread":      {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/pin", status: 200, reply: commentThreadView},
	"CommentService_UnpinCommentThread":    {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/pin", status: 200, reply: commentThreadView},
	"CommentService_ResolveCommentThread":  {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/resolution", status: 200, reply: commentThreadView},
	"CommentService_ReopenCommentThread":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/resolution", status: 200, reply: commentThreadView},
	"CommentService_AssignComment": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment", status: 200, reply: commentView,
		request: object(map[string]shape{"userId": id})},
	"CommentService_UnassignComment":           {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment", status: 200, reply: commentView},
	"CommentService_CompleteCommentAssignment": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment/completion", status: 200, reply: commentView},
	"CommentService_ReopenCommentAssignment":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/assignment/completion", status: 200, reply: commentView},
	"CommentService_ConvertComment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/work-items", status: 201, reply: workItemView,
		request: object(map[string]shape{"conversionKey": id, "listId": id, "title": text, "statusId?": id, "typeId?": id, "priorityId?": text, "estimateId?": text, "description?": text, "labelIds?": arrayOf(id),
			"assignees?": arrayOf(id), "primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "parentId?": text})},
	"PageCommentService_ListPageCommentThreads": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comment-threads", status: 200, reply: commentThreadsView,
		query: map[string]shape{"cursor": text, "limit": integer}},
	"PageCommentService_GetPageCommentThread": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/thread", status: 200, reply: commentThreadView},
	"PageCommentService_ListPageCommentReplies": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/replies", status: 200, reply: commentRepliesView,
		query: map[string]shape{"cursor": text, "limit": integer}},
	"PageCommentService_CreatePageComment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments", status: 201, reply: commentView,
		request: object(map[string]shape{"body": text, "threadId?": id, "passage?": *pageSelection})},
	"PageCommentService_UpdatePageComment": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}", status: 200, reply: commentView,
		request: object(map[string]shape{"updatedAt": instant, "body": text})},
	"PageCommentService_DeletePageComment":         {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}", status: 204},
	"PageCommentService_AddPageCommentReaction":    {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/reactions/{reaction}", status: 200, reply: commentView},
	"PageCommentService_RemovePageCommentReaction": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/reactions/{reaction}", status: 200, reply: commentView},
	"PageCommentService_PinPageCommentThread":      {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/pin", status: 200, reply: commentThreadView},
	"PageCommentService_UnpinPageCommentThread":    {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/pin", status: 200, reply: commentThreadView},
	"PageCommentService_ResolvePageCommentThread":  {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/resolution", status: 200, reply: commentThreadView},
	"PageCommentService_ReopenPageCommentThread":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/resolution", status: 200, reply: commentThreadView},
	"PageCommentService_AssignPageComment": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/assignment", status: 200, reply: commentView,
		request: object(map[string]shape{"userId": id})},
	"PageCommentService_UnassignPageComment":           {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/assignment", status: 200, reply: commentView},
	"PageCommentService_CompletePageCommentAssignment": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/assignment/completion", status: 200, reply: commentView},
	"PageCommentService_ReopenPageCommentAssignment":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/assignment/completion", status: 200, reply: commentView},
	"PageCommentService_ConvertPageComment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/comments/{commentId}/work-items", status: 201, reply: workItemView,
		request: object(map[string]shape{"conversionKey": id, "listId": id, "title": text, "statusId?": id, "typeId?": id, "priorityId?": text, "estimateId?": text, "description?": text, "labelIds?": arrayOf(id),
			"assignees?": arrayOf(id), "primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "parentId?": text})},
	"PageCommentService_CreatePageWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/work-items", status: 201, reply: workItemView,
		request: object(map[string]shape{"passage": *pageSelection, "conversionKey": id, "listId": id, "title": text, "statusId?": id, "typeId?": id, "priorityId?": text, "estimateId?": text, "description?": text, "labelIds?": arrayOf(id),
			"assignees?": arrayOf(id), "primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "parentId?": text})},
	"PageCommentService_GetPagePassage":      {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/passages/{passageId}", status: 200, reply: passageView},
	"PageCommentService_GetPageSubscription": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/subscription", status: 200, reply: object(map[string]shape{"isFollowing": boolean})},
	"PageCommentService_FollowPage":          {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/subscription", status: 200, reply: object(map[string]shape{"isFollowing": boolean})},
	"PageCommentService_UnfollowPage":        {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/pages/{pageId}/subscription", status: 200, reply: object(map[string]shape{"isFollowing": boolean})},
	"WorkItemService_FollowWorkItem":         {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/subscription", status: 200, reply: object(map[string]shape{"isFollowing": boolean})},
	"WorkItemService_UnfollowWorkItem":       {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/subscription", status: 200, reply: object(map[string]shape{"isFollowing": boolean})},
	"InboxService_ListInboxEntries": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/inbox", status: 200, reply: inboxEntriesView,
		query: map[string]shape{"view": inboxView, "cursor": text, "limit": integer}},
	"InboxService_GetInboxCounts": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/inbox/counts", status: 200, reply: inboxCounted},
	"InboxService_UpdateInbox": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/inbox", status: 200, reply: inboxCounted,
		request: object(map[string]shape{"notificationIds?": arrayOf(id), "groupKeys?": arrayOf(text), "view?": inboxView, "until?": instant, "isRead?": boolean, "isArchived?": boolean,
			"snooze?": *object(map[string]shape{"until?": instant})})},
	"InboxService_MarkInboxRead": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/inbox/read-all", status: 200, reply: inboxCounted,
		request: object(map[string]shape{"view?": inboxView, "until": instant})},
	"ReminderService_ListReminders": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/reminders", status: 200, reply: object(map[string]shape{"items": arrayOf(*reminderView), "nextCursor?": text}),
		query: map[string]shape{"cursor": text, "limit": integer}},
	"ReminderService_CreateReminder": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/reminders", status: 201, reply: reminderView,
		request: object(map[string]shape{"note?": text, "localTime": text, "timeZone": text, "source?": *reminderTarget})},
	"ReminderService_UpdateReminder": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/reminders/{reminderId}", status: 200, reply: reminderView,
		request: object(map[string]shape{"note?": text, "localTime?": text, "timeZone?": text, "source?": *reminderTarget})},
	"ReminderService_CancelReminder":                      {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/reminders/{reminderId}", status: 204},
	"NotificationSettingsService_GetNotificationSettings": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/notification-settings", status: 200, reply: notificationSettingsView},
	"NotificationSettingsService_UpdateNotificationSettings": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/notification-settings", status: 200, reply: notificationSettingsView,
		request: object(map[string]shape{"events?": eventDeliveries, "quietHours?": *object(map[string]shape{"hours?": *quietHours}), "digestHour?": integer, "timeZone?": text})},
	"NotificationSettingsService_ReplaceProjectNotificationSettings": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/notification-settings/projects/{projectId}", status: 200,
		reply: notificationSettingsView, request: object(map[string]shape{"events": eventDeliveries})},
	"RelationshipService_ListRelationships": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships", status: 200, reply: relationshipsView},
	"RelationshipService_QueryWorkItemLinks": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-link-query", status: 200,
		reply:   new(arrayOf(*object(map[string]shape{"id": id, "kindId": id, "fromId": id, "toId": id, "canDelete": boolean}))),
		request: object(map[string]shape{"itemIds": arrayOf(id)})},
	"RelationshipService_CreateRelationship": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships", status: 201, reply: relationshipView,
		request: object(map[string]shape{"kindId": id, "direction": relationshipDirection, "itemId": id})},
	"RelationshipService_DeleteRelationship": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/relationships/{relationshipId}", status: 204},

	"ProjectWorkItemService_GetWorkItemSettings": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-settings", status: 200, reply: workItemSettings},
	"ProjectWorkItemService_SelectWorkItemTypes": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-types", status: 200, reply: workItemSettings,
		request: object(map[string]shape{"updatedAt": instant, "restricted": boolean, "typeIds?": arrayOf(id)})},
	"ProjectWorkItemService_SelectEstimationScale": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/estimation", status: 200, reply: workItemSettings,
		request: object(map[string]shape{"updatedAt": instant, "scaleId": text})},
	"ReportingDashboardService_CreateDashboard":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/reporting-dashboards", status: 201, request: object(map[string]shape{"name": text, "scope": dashboardScope, "projectId?": id, "widgets": widgetPlacements}), reply: dashboardSummary},
	"ReportingDashboardService_ListDashboards":   {method: "GET", path: "/api/v1/workspaces/{workspaceId}/reporting-dashboards", status: 200, reply: object(map[string]shape{"dashboards": arrayOf(*dashboardSummary)})},
	"ReportingDashboardService_GetDashboard":     {method: "GET", path: "/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", status: 200, reply: object(map[string]shape{"dashboard": *dashboardSummary, "widgets": arrayOf(*dashboardWidget)})},
	"ReportingDashboardService_ReplaceDashboard": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", status: 200, request: object(map[string]shape{"name": text, "scope": dashboardScope, "projectId?": id, "widgets": widgetPlacements, "revision": integer}), reply: dashboardSummary},
	"ReportingDashboardService_DeleteDashboard":  {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", status: 204},
	"AnalyticsService_RunAnalytics":              {method: "POST", path: "/api/v1/workspaces/{workspaceId}/analytics", status: 200, request: reportQuery, reply: analyticsResult},
	"AnalyticsService_ListReports":               {method: "GET", path: "/api/v1/workspaces/{workspaceId}/reports", status: 200, reply: object(map[string]shape{"reports": arrayOf(*reportSummary)})},
	"AnalyticsService_CreateReport":              {method: "POST", path: "/api/v1/workspaces/{workspaceId}/reports", status: 201, request: object(map[string]shape{"name": text, "presentation": reportPresentation, "query": *reportQuery}), reply: reportSummary},
	"AnalyticsService_GetReport":                 {method: "GET", path: "/api/v1/workspaces/{workspaceId}/reports/{reportId}", status: 200, reply: object(map[string]shape{"report": *reportSummary, "query": *reportQuery, "result": *analyticsResult})},
	"AnalyticsService_DeleteReport":              {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/reports/{reportId}", status: 204},
	"ProgressService_GetProjectProgress":         {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/progress", status: 200, reply: itemProgress},
	"CycleService_ListCycles":                    {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles", status: 200, reply: new(arrayOf(*cycleView))},
	"CycleService_CreateCycle": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles", status: 201, reply: cycleView,
		request: object(map[string]shape{"name": text, "description?": text, "ownerId?": text, "startDate": text, "endDate": text})},
	"CycleService_GetCycle": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}", status: 200, reply: cycleView},
	"CycleService_UpdateCycle": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}", status: 200, reply: cycleView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "ownerId?": text, "startDate?": text, "endDate?": text})},
	"CycleService_DeleteCycle": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}", status: 204},
	"CycleService_StartCycle":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/start", status: 200, reply: cycleView},
	"CycleService_CloseCycle": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/close", status: 200, reply: cycleClosureView,
		request: object(map[string]shape{"destinationId?": id})},
	"CycleService_TransferCycle": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/transfer", status: 200, reply: cycleClosureView,
		request: object(map[string]shape{"destinationId": id})},
	"CycleService_GetCycleReport": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/report", status: 200, reply: cycleReportView},
	"CycleService_ListCycleResults": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/results", status: 200, reply: cycleResultPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"CycleService_ListCycleItems": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items", status: 200, reply: workItemPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"CycleService_AddCycleItems": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items", status: 200, reply: cycleView,
		request: object(map[string]shape{"itemIds": arrayOf(id)})},
	"CycleService_RemoveCycleItem":  {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycles/{cycleId}/items/{itemId}", status: 204},
	"CycleService_GetCycleSettings": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycle-settings", status: 200, reply: cycleSettingsView},
	"CycleService_UpdateCycleSettings": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/cycle-settings", status: 200, reply: cycleSettingsView,
		request: object(map[string]shape{"updatedAt": instant, "allowsParallelCycles": boolean})},
	"ModuleService_ListModules": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules", status: 200, reply: new(arrayOf(*moduleView)),
		query: map[string]shape{"archived": boolean}},
	"ModuleService_CreateModule": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules", status: 201, reply: moduleView,
		request: object(map[string]shape{"name": text, "description?": text, "leadId?": text, "memberIds?": arrayOf(id), "status?": moduleStatus, "startDate?": text, "dueDate?": text, "links?": moduleLinks})},
	"ModuleService_GetModule": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}", status: 200, reply: moduleView},
	"ModuleService_UpdateModule": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}", status: 200, reply: moduleView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "leadId?": text, "memberIds?": arrayOf(id), "status?": moduleStatus, "startDate?": text, "dueDate?": text, "links?": moduleLinks})},
	"ModuleService_DeleteModule":    {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}", status: 204},
	"ModuleService_ArchiveModule":   {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/archive", status: 200, reply: moduleView, request: revision},
	"ModuleService_UnarchiveModule": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/unarchive", status: 200, reply: moduleView, request: revision},
	"ModuleService_ListModuleItems": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/items", status: 200, reply: workItemPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"ModuleService_AddModuleItems": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/items", status: 200, reply: moduleView,
		request: object(map[string]shape{"itemIds": arrayOf(id)})},
	"ModuleService_RemoveModuleItem": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/modules/{moduleId}/items/{itemId}", status: 204},
	"IntakeFormService_ListIntakeForms": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms", status: 200, reply: new(arrayOf(*intakeFormView)),
		query: map[string]shape{"archived": boolean}},
	"IntakeFormService_CreateIntakeForm": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms", status: 201, reply: intakeFormView,
		request: object(map[string]shape{"name": text, "description?": text, "listId": id, "questions?": newIntakeQuestions, "attachments?": attachmentRule})},
	"IntakeFormService_GetIntakeForm": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}", status: 200, reply: intakeFormView},
	"IntakeFormService_UpdateIntakeForm": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}", status: 200, reply: intakeFormView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "listId?": id, "questions?": newIntakeQuestions, "attachments?": attachmentRule})},
	"IntakeFormService_ArchiveIntakeForm":          {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/archive", status: 200, reply: intakeFormView, request: revision},
	"IntakeFormService_UnarchiveIntakeForm":        {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/unarchive", status: 200, reply: intakeFormView, request: revision},
	"IntakeFormService_PublishIntakeForm":          {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/publish", status: 200, reply: intakeFormView},
	"IntakeFormService_WithdrawIntakeForm":         {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/withdraw", status: 200, reply: intakeFormView},
	"IntakeFormService_ListIntakeFormPublications": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/publications", status: 200, reply: &publicationHistory},
	"PublicIntakeService_ReadPublicIntakeForm": {method: "POST", path: "/api/v1/public/intake-forms/read", public: true, status: 200,
		reply: object(map[string]shape{"name": text, "description": text, "attachments": attachmentRule,
			"fileLimits?": *object(map[string]shape{"maxFiles": integer, "maxFileBytes": integer, "allowedTypes": arrayOf(text)}),
			"questions": arrayOf(*object(map[string]shape{"id": id, "type": askedType, "label": text, "help": text, "isRequired": boolean, "options": arrayOf(*object(map[string]shape{"id": id, "name": text, "color": text})),
				"currency?": text, "decimals?": integer, "min?": text, "max?": text, "defaultValue": anyValue}))}),
		request: object(map[string]shape{"token": text})},
	"PublicIntakeService_SubmitPublicIntakeForm": {method: "POST", path: "/api/v1/public/intake-forms/submit", public: true, status: 200,
		reply:   object(map[string]shape{"isSubmitted": boolean, "draftToken?": text}),
		request: object(map[string]shape{"token": text, "requestKey": id, "title": text, "answers?": mapOf(anyValue), "withAttachments?": boolean})},
	"PublicIntakeService_CreatePublicIntakeUpload": {method: "POST", path: "/api/v1/public/intake-forms/create-upload", public: true, status: 200, reply: attachmentUpload,
		request: object(map[string]shape{"token": text, "draftToken": text, "name": text, "contentType": text, "sizeBytes": integer})},
	"PublicIntakeService_ConfirmPublicIntakeUpload": {method: "POST", path: "/api/v1/public/intake-forms/confirm-upload", public: true, status: 200,
		reply: object(map[string]shape{"id": id, "name": text}), request: object(map[string]shape{"token": text, "draftToken": text, "id": id})},
	"PublicIntakeService_FinishPublicIntakeRequest": {method: "POST", path: "/api/v1/public/intake-forms/finish", public: true, status: 200,
		reply: object(map[string]shape{"isSubmitted": boolean}), request: object(map[string]shape{"token": text, "requestKey": id, "draftToken": text})},
	"IntakeRequestService_CreateIntakeRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}/requests", status: 201, reply: intakeRequestView,
		request: object(map[string]shape{"requestKey": id, "title": text, "answers?": mapOf(anyValue), "withAttachments?": boolean})},
	"IntakeRequestService_SubmitIntakeRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/submit", status: 200, reply: intakeRequestView},
	"IntakeRequestService_ListIntakeRequests": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*intakeRequestSummary), "total": integer, "page": integer, "limit": integer}),
		query: map[string]shape{"formId": id, "mine": boolean, "statuses": arrayOf(triageKind), "unsubmitted": boolean, "query": text, "page": integer, "limit": integer}},
	"IntakeReviewService_TriageIntakeRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/triage", status: 200, reply: intakeRequestView,
		request: object(map[string]shape{"updatedAt": instant, "status": oneOf("submitted", "under_review", "needs_information", "snoozed", "duplicate", "rejected"), "message?": text, "snoozedUntil?": instant,
			"duplicateRequestId?": id, "duplicateItemId?": id})},
	"IntakeReviewService_AcceptIntakeRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/accept", status: 200,
		reply:   object(map[string]shape{"request": *intakeRequestView, "isCreated": boolean}),
		request: object(map[string]shape{"updatedAt": instant, "title?": text, "listId?": id, "statusId?": id, "description?": text, "customFields?": mapOf(anyValue)})},
	"IntakeReviewService_ListIntakeMessages": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/messages", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*intakeMessageView), "total": integer, "page": integer, "limit": integer}), query: map[string]shape{"page": integer, "limit": integer}},
	"IntakeReviewService_CreateIntakeMessage": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/messages", status: 201, reply: intakeMessageView, request: object(map[string]shape{"body": text})},
	"IntakeReviewService_ListIntakeHistory": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/history", status: 200, reply: new(arrayOf(*object(map[string]shape{
		"id": id, "kind": oneOf("moved", "asked", "answered", "snoozed", "resumed", "expired", "marked_duplicate", "rejected", "reopened", "accepted"), "statusBefore": triageKind, "statusAfter": triageKind,
		"actor?": *object(map[string]shape{"id": id, "name": text}), "message": text, "snoozedUntil?": instant, "createdAt": instant,
	})))},
	"TriageStatusService_ListTriageStatuses": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/triage-statuses", status: 200, reply: new(arrayOf(*triageStatusView))},
	"TriageStatusService_UpdateTriageStatus": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/triage-statuses/{statusId}", status: 200, reply: triageStatusView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text})},
	"TriageStatusService_ArrangeTriageStatuses": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/triage-statuses/order", status: 200, reply: new(arrayOf(*triageStatusView)),
		request: object(map[string]shape{"ids": arrayOf(id), "expectedIds": arrayOf(id)})},
	"IntakeRequestService_GetIntakeRequest":         {method: "GET", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}", status: 200, reply: intakeRequestView},
	"IntakeAttachmentService_ListIntakeAttachments": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments", status: 200, reply: attachmentsView},
	"IntakeAttachmentService_CreateIntakeAttachment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments", status: 201, reply: attachmentUpload,
		request: object(map[string]shape{"name": text, "contentType": text, "sizeBytes": integer})},
	"IntakeAttachmentService_ConfirmIntakeAttachment":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments/{attachmentId}/confirmation", status: 200, reply: attachmentView},
	"IntakeAttachmentService_RenewIntakeUploadLink":    {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments/{attachmentId}/upload-link", status: 200, reply: attachmentUpload},
	"IntakeAttachmentService_CancelIntakeUpload":       {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments/{attachmentId}", status: 204},
	"IntakeAttachmentService_CreateIntakeDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}/attachments/{attachmentId}/download-link", status: 200, reply: attachmentDownload},
	"ProjectWorkItemService_CreateLabel": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels", status: 201, reply: labelView,
		request: object(map[string]shape{"name": text, "color": text})},
	"ProjectWorkItemService_UpdateLabel": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels/{labelId}", status: 200, reply: labelView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text})},
	"ProjectWorkItemService_DeleteLabel": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels/{labelId}", status: 204},

	"CustomFieldService_ListCustomFields": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/custom-fields", status: 200, reply: new(arrayOf(*customFieldView))},
	"CustomFieldService_CreateCustomField": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/custom-fields", status: 201, reply: customFieldView,
		request: object(map[string]shape{"key": text, "name": text, "type": fieldType, "description?": text, "config?": newFieldConfig})},
	"CustomFieldService_GetCustomField": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/custom-fields/{fieldId}", status: 200, reply: customFieldView},
	"CustomFieldService_UpdateCustomField": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/custom-fields/{fieldId}", status: 200, reply: customFieldView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "config?": newFieldConfig})},
	"CustomFieldService_DeleteCustomField": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/custom-fields/{fieldId}", status: 204},

	"FieldActivationService_GetProjectFields":     {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/fields", status: 200, reply: fieldConfigurationView},
	"FieldActivationService_ReplaceProjectFields": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/fields", status: 200, reply: fieldConfigurationView, request: newFieldConfiguration},
	"FieldActivationService_GetListFields":        {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/fields", status: 200, reply: fieldConfigurationView},
	"FieldActivationService_ReplaceListFields":    {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/fields", status: 200, reply: fieldConfigurationView, request: newFieldConfiguration},

	"WorkItemService_GetWorkItemForm": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/work-item-form", status: 200, reply: workItemForm,
		query: map[string]shape{"templateId": id, "draftId": id}},
	"WorkItemService_ListAssignableMembers": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/assignable-members", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*object(map[string]shape{"id": id, "name": text, "email": text})), "total": integer, "page": integer, "limit": integer}),
		query: map[string]shape{"query": text, "page": integer, "limit": integer}},
	"WorkItemService_ListWorkItems": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*workItemView), "total": integer, "page": integer, "limit": integer, "nextCursor?": text}),
		query: map[string]shape{"projectId": id, "folderId": id, "listId": id, "query": text, "archived": boolean, "page": integer, "limit": integer, "cursor": text}},
	"WorkItemService_QueryWorkItems": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-query", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*workItemView), "total": integer, "nextCursor?": text,
			"groups":      arrayOf(*object(map[string]shape{"value": text, "count": integer, "items?": arrayOf(*workItemView), "nextCursor?": text})),
			"references?": arrayOf(*object(map[string]shape{"id": id, "key": text, "title": text}))}),
		request: object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id, "query?": text, "archived?": boolean, "filter?": *workItemExpression,
			"sorts?": arrayOf(*object(map[string]shape{"field": text, "descending?": boolean})), "groupBy?": text, "group?": text, "timeZone?": text, "cursor?": text, "limit?": integer,
			"fields?": arrayOf(text), "groupLimit?": integer, "itemIds?": arrayOf(id), "schedule?": *object(map[string]shape{"from?": text, "to?": text, "undated?": boolean}), "myWork?": myWorkGroup})},
	"WorkItemService_GetMyWorkCounts": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/my-work/counts", status: 200, query: map[string]shape{"timeZone": text},
		reply: object(map[string]shape{"today": integer, "overdue": integer, "upcoming": integer, "noDueDate": integer, "created": integer, "subscribed": integer, "delegated": integer, "completed": integer})},
	"WorkItemService_CreateWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items", status: 201, reply: workItemView,
		request: object(map[string]shape{"listId": id, "title": text, "statusId?": id, "typeId?": id, "priorityId?": text, "estimateId?": text, "description?": text, "labelIds?": arrayOf(id),
			"assignees?": arrayOf(id), "primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "parentId?": text, "draftId?": id})},
	"WorkItemService_GetWorkItem":  {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}", status: 200, reply: workItemView},
	"WorkItemService_FindWorkItem": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-addresses/{key}", status: 200, reply: workItemView},
	"WorkItemService_UpdateWorkItem": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}", status: 200, reply: workItemView,
		request: object(map[string]shape{"updatedAt": instant, "title?": text, "typeId?": id, "priorityId?": text, "estimateId?": text, "description?": text, "labelIds?": arrayOf(id),
			"assignees?": arrayOf(id), "primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue),
			"statusId?": id, "expectedStatusId?": id, "confirmed?": boolean})},
	"WorkItemService_UpdateWorkItems": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-edits", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*workItemView), "changedCount": integer}),
		request: object(map[string]shape{"items": arrayOf(*object(map[string]shape{"id": id, "updatedAt": instant, "expectedStatusId?": id})),
			"changes": *object(map[string]shape{"title?": text, "typeId?": id, "priorityId?": text, "description?": text, "labelIds?": arrayOf(id), "assignees?": arrayOf(id),
				"primaryAssigneeId?": text, "startDate?": text, "dueDate?": text, "reviewLink?": text, "customFields?": mapOf(anyValue), "statusId?": id, "confirmed?": boolean, "estimateId?": text,
				"addLabelIds?": arrayOf(id), "removeLabelIds?": arrayOf(id), "addAssigneeIds?": arrayOf(id), "removeAssigneeIds?": arrayOf(id)})})},
	"WorkItemService_ChangeWorkItemParent": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/parent", status: 200, reply: workItemView,
		request: object(map[string]shape{"updatedAt": instant, "parentId": text})},
	"WorkItemService_ArchiveWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/archive", status: 200, reply: workItemView,
		request: object(map[string]shape{"updatedAt": instant})},
	"WorkItemService_UnarchiveWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/unarchive", status: 200, reply: workItemView,
		request: object(map[string]shape{"updatedAt": instant})},
	"WorkItemService_ListSubItems": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/sub-items", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*workItemView), "total": integer, "page": integer, "limit": integer, "hiddenCount": integer, "finishedCount": integer}),
		query: map[string]shape{"page": integer, "limit": integer}},
	"WorkItemDraftService_ListWorkItemDrafts": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-drafts", status: 200, reply: new(arrayOf(*workItemDraftView))},
	"WorkItemDraftService_CreateWorkItemDraft": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-drafts", status: 201, reply: workItemDraftView,
		request: object(map[string]shape{"listId?": text, "templateId?": text, "values?": *savedItemValues})},
	"WorkItemDraftService_GetWorkItemDraft": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", status: 200, reply: workItemDraftView},
	"WorkItemDraftService_UpdateWorkItemDraft": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", status: 200, reply: workItemDraftView,
		request: object(map[string]shape{"updatedAt": instant, "listId?": text, "templateId?": text, "values?": *savedItemValues})},
	"WorkItemDraftService_DeleteWorkItemDraft": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-item-drafts/{draftId}", status: 204},
	"SearchService_SearchWorkspace": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/search", status: 200,
		request: object(map[string]shape{"query?": text, "recentIds?": arrayOf(id)}),
		reply: object(map[string]shape{"total": integer, "results": arrayOf(*object(map[string]shape{
			"id": id, "kind": oneOf("project", "folder", "list", "work_item", "page", "comment", "member", "cycle", "module", "view"),
			"title": text, "key": text, "snippet": text, "projectId": text, "itemId": text, "pageId": text, "folderId": text, "listId": text, "inMyWork": boolean, "memberPosition": integer,
		}))})},
	"SavedViewService_ListSavedViews": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-views", status: 200, reply: new(arrayOf(*savedViewView)),
		query: map[string]shape{"projectId": id, "folderId": id, "listId": id, "inMyWork": boolean}},
	"SavedViewService_CreateSavedView": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-views", status: 201, reply: savedViewView,
		request: object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id, "name": text, "visibility?": savedViewVisibility, "layout": savedViewLayout, "inMyWork?": boolean, "definition?": *savedViewDefinition})},
	"SavedViewService_ReplaceSavedViewOrder": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-item-views/order", status: 200, reply: new(arrayOf(*savedViewView)),
		request: object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id, "inMyWork?": boolean, "ids": arrayOf(id)})},
	"SavedViewService_GetSavedView": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}", status: 200, reply: savedViewView},
	"SavedViewService_UpdateSavedView": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}", status: 200, reply: savedViewView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "visibility?": savedViewVisibility, "layout?": savedViewLayout, "definition?": *savedViewDefinition})},
	"SavedViewService_DuplicateSavedView": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}/duplicate", status: 201, reply: savedViewView,
		request: object(map[string]shape{"name?": text})},
	"SavedViewService_DeleteSavedView":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}", status: 204},
	"SavedViewService_PublishSavedView":  {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}/publish", status: 200, reply: savedViewView},
	"SavedViewService_WithdrawSavedView": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}/withdraw", status: 200, reply: savedViewView},
	"SavedViewService_ListSavedViewPublications": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-views/{viewId}/publications", status: 200,
		reply: &publicationHistory},
	"PublicViewService_ReadPublicView": {method: "POST", path: "/api/v1/public/views/read", public: true, status: 200,
		reply: object(map[string]shape{"name": text, "layout": savedViewLayout, "groupBy": text, "total": integer, "items": arrayOf(publicItemView), "nextCursor?": text,
			"columns": arrayOf(*object(map[string]shape{"key": text, "kind": oneOf("text", "choice", "date", "moment", "number", "flag"), "name?": text, "currency?": text, "isPercentage": boolean})),
			"options": *object(map[string]shape{"scale?": oneOf("day", "week", "month", "quarter"), "columnWidths": mapOf(integer)}),
			"groups":  arrayOf(*object(map[string]shape{"value": text, "choice?": publicChoiceView, "count": integer, "items": arrayOf(publicItemView), "nextCursor?": text}))}),
		request: object(map[string]shape{"token": text, "group?": text, "cursor?": text})},
	"AutomationService_ListAutomationRules": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/automation-rules", status: 200, reply: new(arrayOf(*automationRuleView)),
		query: map[string]shape{"projectId": id, "folderId": id, "listId": id}},
	"AutomationService_CreateAutomationRule": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/automation-rules", status: 201, reply: automationRuleView,
		request: object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id, "name": text, "enabled?": boolean, "definition": *automationDefinition, "grants": workspaceGrants, "exclusions?": arrayOf(*automationBranch)})},
	"AutomationService_PreviewAutomationRule": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/automation-rules/preview", status: 200, reply: automationMatches,
		request: object(map[string]shape{"projectId?": id, "folderId?": id, "listId?": id, "filter?": *workItemExpression, "timeZone?": text, "grants": workspaceGrants, "exclusions?": arrayOf(*automationBranch), "limit?": integer})},
	"AutomationService_IssueIncomingWebhook":   {method: "POST", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/incoming", status: 201, request: object(map[string]shape{"itemId": id}), reply: object(map[string]shape{"secret": text})},
	"AutomationService_RevokeIncomingWebhook":  {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/incoming", status: 204},
	"AutomationService_ReceiveIncomingWebhook": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/incoming/events", status: 200, request: object(map[string]shape{"eventId": id}), reply: object(map[string]shape{"runId": id})},
	"AutomationService_GetAutomationRule":      {method: "GET", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", status: 200, reply: automationRuleView},
	"AutomationService_UpdateAutomationRule": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", status: 200, reply: automationRuleView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "enabled?": boolean, "definition?": *automationDefinition, "grants?": workspaceGrants})},
	"AutomationService_DeleteAutomationRule": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}", status: 204},
	"AutomationService_ListAutomationMatches": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/matches", status: 200, reply: automationMatches,
		query: map[string]shape{"limit": integer}},
	"AutomationService_ExcludeFromAutomationRule": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/exclusions", status: 200, reply: automationRuleView, request: automationBranch},
	"AutomationService_IncludeInAutomationRule": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/exclusions", status: 200, reply: automationRuleView,
		query: map[string]shape{"projectId": id, "folderId": id, "listId": id}},
	"AutomationService_PreviewAutomationEvent": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/automation-preview", status: 200,
		reply:   new(arrayOf(*object(map[string]shape{"rule": *automationRuleView, "outcome": oneOf("matched", "disabled", "excluded", "broken", "other_event", "conditions_not_met", "withheld")}))),
		request: object(map[string]shape{"event": *automationEvent})},
	"AutomationService_ListAutomationRuleRuns": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/runs", status: 200, reply: automationRunPage,
		query: map[string]shape{"cursor": id, "limit": integer}},
	"AutomationService_ListWorkItemAutomationRuns": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/automation-runs", status: 200, reply: automationRunPage,
		query: map[string]shape{"cursor": id, "limit": integer}},
	"AutomationService_GetAutomationRun": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/automation-runs/{runId}", status: 200, reply: automationRunDetails},
	"ApprovalService_ListApprovalRequests": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*approvalView), "nextCursor?": id, "canRequest": boolean}), query: map[string]shape{"cursor": id, "limit": integer}},
	"ApprovalService_CreateApprovalRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests", status: 201, reply: approvalView,
		request: object(map[string]shape{"fromStatusId": id, "toStatusId": id, "steps?": approvalSteps})},
	"ApprovalService_GetApprovalRequest": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}", status: 200, reply: approvalView},
	"ApprovalService_ListApprovalSubmissions": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/submissions", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*approvalSubmitted), "nextCursor?": integer}), query: map[string]shape{"cursor": integer, "limit": integer}},
	"ApprovalService_ResubmitApprovalRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/submissions", status: 201, reply: approvalView,
		request: object(map[string]shape{"submission": integer, "steps?": approvalSteps})},
	"ApprovalService_DecideApprovalRequest": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/decisions", status: 201, reply: approvalView,
		request: object(map[string]shape{"submission": integer, "step": integer, "decision": oneOf("approved", "rejected"), "reason?": text})},
	"ApprovalService_WithdrawApprovalRequest": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/withdrawal", status: 200, reply: approvalView,
		request: object(map[string]shape{"submission": integer})},
	"ApprovalService_ListApprovalReviewers": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-reviewers", status: 200,
		reply: object(map[string]shape{"people": arrayOf(*object(map[string]shape{"id": id, "name": text, "email": email})), "total": integer, "page": integer, "limit": integer,
			"roles": arrayOf(*object(map[string]shape{"id": id, "name": text, "peopleCount": integer}))}),
		query: map[string]shape{"query": text, "page": integer, "limit": integer}},
	"WorkItemTemplateService_ListWorkItemTemplates": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-templates", status: 200, reply: new(arrayOf(*workItemTemplateView)),
		query: map[string]shape{"listId": id}},
	"WorkItemTemplateService_CreateWorkItemTemplate": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-templates", status: 201, reply: workItemTemplateView,
		request: object(map[string]shape{"projectId?": text, "name": text, "description?": text, "values?": *savedItemValues})},
	"WorkItemTemplateService_UpdateWorkItemTemplate": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/work-item-templates/{templateId}", status: 200, reply: workItemTemplateView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "values?": *savedItemValues})},
	"WorkItemTemplateService_DeleteWorkItemTemplate": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/work-item-templates/{templateId}", status: 204},
	"TimesheetService_GetTimesheet": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/timesheet", status: 200, reply: timesheetView,
		query: map[string]shape{"from": text, "to": text, "projectId": id, "personId": id, "timeZone": text}},
	"FileExportService_ListReportSchedules": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/report-schedules", status: 200, reply: object(map[string]shape{"schedules": arrayOf(*reportScheduleView)})},
	"FileExportService_CreateReportSchedule": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/report-schedules", status: 201, reply: reportScheduleView,
		request: object(map[string]shape{"format": timesheetFormat, "reportId?": id, "dashboardId?": id, "widgetId?": id, "frequency": reportFrequency, "weekday?": reportWeekday, "timeOfDay": text, "timeZone?": text})},
	"FileExportService_UpdateReportSchedule": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/report-schedules/{scheduleId}", status: 200, request: object(map[string]shape{"paused": boolean}), reply: reportScheduleView},
	"FileExportService_DeleteReportSchedule": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/report-schedules/{scheduleId}", status: 204},
	"FileExportService_ListReportExports":    {method: "GET", path: "/api/v1/workspaces/{workspaceId}/report-exports", status: 200, reply: new(arrayOf(*fileExportView))},
	"FileExportService_CreateReportExport": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/report-exports", status: 201, reply: fileExportView,
		request: object(map[string]shape{"format": timesheetFormat, "reportId?": id, "dashboardId?": id, "widgetId?": id})},
	"FileExportService_CreateReportDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/report-exports/{exportId}/download-link", status: 200, reply: attachmentDownload},
	"FileExportService_ListAuditExports":         {method: "GET", path: "/api/v1/audit-exports", status: 200, reply: new(arrayOf(*fileExportView))},
	"FileExportService_CreateAuditExport": {method: "POST", path: "/api/v1/audit-exports", status: 201, reply: fileExportView,
		request: object(map[string]shape{"format": oneOf("csv", "json"), "from?": text, "to?": text})},
	"FileExportService_CreateAuditDownloadLink": {method: "POST", path: "/api/v1/audit-exports/{exportId}/download-link", status: 200, reply: attachmentDownload},
	"FileExportService_ListWorkItemExports":     {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-exports", status: 200, reply: new(arrayOf(*fileExportView))},
	"FileExportService_CreateWorkItemExport": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-exports", status: 201, reply: fileExportView, request: object(map[string]shape{"format": oneOf("csv", "xlsx", "json"), "projectId?": id, "listId?": id, "folderId?": id, "query?": text, "archived?": boolean,
		"filter?": *workItemExpression, "sorts?": arrayOf(*object(map[string]shape{"field": text, "descending?": boolean})), "timeZone?": text, "myWork?": myWorkGroup})},
	"FileExportService_CreateWorkItemDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-exports/{exportId}/download-link", status: 200, reply: attachmentDownload},
	"TimesheetService_ListTimesheetExports":        {method: "GET", path: "/api/v1/workspaces/{workspaceId}/timesheet-exports", status: 200, reply: new(arrayOf(*timesheetExportView))},
	"TimesheetService_CreateTimesheetExport": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/timesheet-exports", status: 201, reply: timesheetExportView,
		request: object(map[string]shape{"format": timesheetFormat, "from": text, "to": text, "projectId?": id, "personId?": id, "timeZone?": text})},
	"TimesheetService_CreateTimesheetDownloadLink": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/timesheet-exports/{exportId}/download-link", status: 200, reply: attachmentDownload},
	"RecurringWorkItemService_ListRecurringWorkItems": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items", status: 200, reply: new(arrayOf(*recurringWorkItemView)),
		query: map[string]shape{"listId": id}},
	"RecurringWorkItemService_GetRecurringWorkItem": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}", status: 200, reply: recurringWorkItemView},
	"RecurringWorkItemService_PreviewRecurringWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/preview", status: 200,
		reply:   object(map[string]shape{"dates": arrayOf(*recurringDate)}),
		request: object(map[string]shape{"listId": id, "recurrence": *recurrence, "timeZone": text, "startDate": text, "endDate?": text, "timeOfDay": text, "values?": *savedItemValues})},
	"RecurringWorkItemService_CreateRecurringWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items", status: 201, reply: recurringWorkItemView,
		request: object(map[string]shape{"listId": id, "name": text, "recurrence": *recurrence, "timeZone": text, "startDate": text, "endDate?": text, "timeOfDay": text, "values": *savedItemValues})},
	"RecurringWorkItemService_UpdateRecurringWorkItem": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}", status: 200, reply: recurringWorkItemView,
		request: object(map[string]shape{"updatedAt": instant, "listId?": id, "name?": text, "recurrence?": *recurrence, "timeZone?": text, "startDate?": text, "endDate?": text, "timeOfDay?": text, "values?": *savedItemValues})},
	"RecurringWorkItemService_PauseRecurringWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/pause", status: 200, reply: recurringWorkItemView,
		request: object(map[string]shape{"updatedAt": instant})},
	"RecurringWorkItemService_ResumeRecurringWorkItem": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/resume", status: 200, reply: recurringWorkItemView,
		request: object(map[string]shape{"updatedAt": instant})},
	"RecurringWorkItemService_DeleteRecurringWorkItem": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}", status: 204},
	"RecurringWorkItemService_ListRecurringWorkItemOccurrences": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/occurrences", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*recurringOccurrence), "nextCursor?": text}), query: map[string]shape{"cursor": text, "limit": integer}},
	"RecurringWorkItemService_RetryRecurringWorkItemOccurrence": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/recurring-work-items/{scheduleId}/occurrences/{occurrenceId}/retry", status: 200,
		reply: recurringOccurrence},
	"WorkItemMoveService_PreviewWorkItemMove": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-moves/preview", status: 200, reply: moveImpactView,
		request: object(map[string]shape{"listId": id, "itemIds": arrayOf(id)})},
	"WorkItemMoveService_MoveWorkItems": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/work-item-moves", status: 200,
		reply: object(map[string]shape{"items": arrayOf(*workItemView), "movedCount": integer}),
		request: object(map[string]shape{"revision": text, "listId": id, "items": arrayOf(*object(map[string]shape{"id": id, "updatedAt": instant})), "statusReplacements?": statusReplacements,
			"typeReplacements?": arrayOf(*object(map[string]shape{"typeId": id, "replacementId": id})), "fieldValues?": mapOf(anyValue), "acceptDiscarded?": boolean})},
	"WorkItemService_ListWorkItemActivities": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/activities", status: 200, reply: workItemActivities,
		query: map[string]shape{"cursor": id, "limit": integer}},

	"WorkflowService_ListWorkflows": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/workflows", status: 200, reply: workflowPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"WorkflowService_CreateWorkflow": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows", status: 201, reply: workflowView,
		request: object(map[string]shape{"name": text, "description?": text, "statuses?": arrayOf(*newWorkflowStatus)})},
	"WorkflowService_GetWorkflow": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", status: 200, reply: workflowView},
	"WorkflowService_UpdateWorkflow": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "childrenPolicy?": childrenPolicy})},
	"WorkflowService_DeleteWorkflow": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", status: 204},
	"WorkflowService_AddWorkflowStatus": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/statuses", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "name": text, "color": text, "categoryId": id})},
	"WorkflowService_UpdateWorkflowStatus": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/statuses/{statusId}", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "color?": text, "categoryId?": id})},
	"WorkflowService_ArrangeWorkflowStatuses": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/status-order", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "ids": arrayOf(id)})},
	"TreeService_GetListWorkflow": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/workflow", status: 200,
		reply: listWorkflowView},
	"WorkflowService_PreviewStatusRetirement": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/retirement-preview", status: 200, reply: workflowImpact,
		request: object(map[string]shape{"statusIds": arrayOf(id)})},
	"WorkflowService_RetireStatuses": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/retirement", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "impactRevision": text,
			"statuses": arrayOf(*object(map[string]shape{"statusId": id, "replacementId?": id}))})},
	"ProjectService_GetProjectWorkflowImpact": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/workflow-impact", status: 200, reply: workflowImpact,
		query: map[string]shape{"workflowId": text}, queryRequired: true},
	"TreeService_GetListWorkflowImpact": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/lists/{listId}/workflow-impact", status: 200, reply: workflowImpact,
		query: map[string]shape{"workflowId": text}, queryRequired: true},
	"WorkflowService_AddWorkflowTransition": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "fromStatusId": id, "toStatusId": id})},
	"WorkflowService_DeleteWorkflowTransition": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions/{transitionId}", status: 204},
	"WorkflowService_UpdateTransitionRequirements": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions/{transitionId}/requirements", status: 200, reply: workflowView,
		request: object(map[string]shape{"updatedAt": instant, "requirements": arrayOf(*object(map[string]shape{"kind": requirementKind, "key?": text, "name?": text,
			"approval?": *object(map[string]shape{"steps": approvalSteps, "materialFields?": arrayOf(*object(map[string]shape{"kind": oneOf("field", "custom_field"), "key": text}))})}))})},
	"WorkflowService_CheckTransition": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transition-checks", status: 200, reply: transitionCheckView,
		request: object(map[string]shape{"fromStatusId": id, "toStatusId": id, "listId?": id, "itemId?": id, "confirmed?": boolean, "item": *proposedItem})},
	"WorkflowService_GetTransitionGrants": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/grants", status: 200, reply: transitionGrants},
	"WorkflowService_UpdateTransitionGrants": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/grants", status: 200, reply: transitionGrants,
		request: object(map[string]shape{"changes": arrayOf(*object(map[string]shape{
			"roleId": id, "transitionId": id, "conditions": arrayOf(grantCondition), "expectedConditions": arrayOf(grantCondition)}))})},

	"ProjectService_ArchiveProject":   {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/archive", status: 200, reply: projectView, request: revision},
	"ProjectService_UnarchiveProject": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}/unarchive", status: 200, reply: projectView, request: revision},
	"ProjectService_ListProjects": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects", status: 200, reply: projectPage,
		query: map[string]shape{"archived": boolean, "page": integer, "limit": integer}},
	"ProjectService_CreateProject": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/projects", status: 201, reply: projectView,
		request: object(map[string]shape{"name": text, "identifier": text, "description?": text, "icon?": text, "visibility?": projectVisibility,
			"leadId?": text, "defaultAssigneeId?": text, "timeZone?": text, "listName?": text, "workflowId?": text})},
	"ProjectService_GetProject":  {method: "GET", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}", status: 200, reply: projectView},
	"ProjectService_FindProject": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/project-addresses/{identifier}", status: 200, reply: projectView},
	"ProjectService_UpdateProject": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/projects/{projectId}", status: 200, reply: projectView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "identifier?": text, "description?": text, "icon?": text,
			"visibility?": projectVisibility, "leadId?": text, "defaultAssigneeId?": text, "timeZone?": text, "workflowId?": text,
			"statusReplacements?": statusReplacements, "impactRevision?": text,
			"features?": arrayOf(*object(map[string]shape{"key": featureKey, "enabled": boolean})), "timeTracking?": boolean})},

	"WorkItemDisplayService_GetWorkItemDisplay":     {method: "GET", path: "/api/v1/workspaces/{workspaceId}/work-item-display", status: 200, reply: workItemDisplay},
	"WorkItemDisplayService_ReplaceWorkItemDisplay": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/work-item-display", status: 200, reply: workItemDisplay, request: workItemDisplay},
	"NavigationService_GetNavigation":               {method: "GET", path: "/api/v1/workspaces/{workspaceId}/navigation", status: 200, reply: navigationView},
	"NavigationService_UpdateNavigation": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/navigation", status: 200, reply: navigationView,
		request: object(map[string]shape{"sidebarWidth?": integer, "collapsed?": boolean, "collapsedGroups?": arrayOf(text),
			"hiddenSections?": arrayOf(text), "sectionOrder?": arrayOf(text), "favorites?": favorites,
			"expandedBranches?": arrayOf(id)})},

	"MembershipService_ListMembers": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/members", status: 200, reply: memberPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"MembershipService_RemoveMember":   {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/members/{userId}", status: 204},
	"MembershipService_LeaveWorkspace": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/leave", status: 204},
	"MembershipService_ListWorkspaceInvitations": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/invitations", status: 200, reply: workspaceInvitationPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"MembershipService_IssueWorkspaceInvitation": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/invitations", status: 201, reply: workspaceInvitationView,
		request: object(map[string]shape{"email": email, "assignments?": arrayOf(*object(map[string]shape{"scopeId": id, "roleIds": arrayOf(id)}))})},
	"MembershipService_WithdrawWorkspaceInvitation": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/invitations/{invitationId}", status: 204},
	"MembershipService_ListReceivedInvitations": {method: "GET", path: "/api/v1/workspace-invitations", status: 200, reply: receivedInvitationPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"MembershipService_AcceptWorkspaceInvitation": {method: "POST", path: "/api/v1/workspace-invitations/{invitationId}/accept", status: 200, reply: workspaceView},

	"WorkspaceRoleService_ListWorkspacePermissions": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/permissions", status: 200, reply: &workspacePermissions},
	"WorkspaceRoleService_ListWorkspaceRoles": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/roles", status: 200, reply: workspaceRolePage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"WorkspaceRoleService_GetWorkspaceRole": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/roles/{roleId}", status: 200, reply: workspaceRoleView},
	"WorkspaceRoleService_CreateWorkspaceRole": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/roles", status: 201, reply: workspaceRoleView,
		request: object(map[string]shape{"name": text, "description?": text, "grants": workspaceGrants})},
	"WorkspaceRoleService_DuplicateWorkspaceRole": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/roles/{roleId}/duplicate", status: 201, reply: workspaceRoleView,
		request: object(map[string]shape{"name": text})},
	"WorkspaceRoleService_UpdateWorkspaceRole": {method: "PATCH", path: "/api/v1/workspaces/{workspaceId}/roles/{roleId}", status: 200, reply: workspaceRoleView,
		request: object(map[string]shape{"updatedAt": instant, "name?": text, "description?": text, "grants?": workspaceGrants})},
	"WorkspaceRoleService_DeleteWorkspaceRole": {method: "DELETE", path: "/api/v1/workspaces/{workspaceId}/roles/{roleId}", status: 204},
	"WorkspaceRoleService_ListScopeAssignments": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments", status: 200, reply: scopeAssignmentPage,
		query: map[string]shape{"page": integer, "limit": integer}},
	"WorkspaceRoleService_ReplaceScopeAssignment": {method: "PUT", path: "/api/v1/workspaces/{workspaceId}/scopes/{scopeId}/assignments/{userId}", status: 200, reply: scopeAssignmentView,
		request: object(map[string]shape{"roleIds": arrayOf(id), "expectedRoleIds": arrayOf(id)})},
	"WorkspaceRoleService_GetEffectivePermissions": {method: "GET", path: "/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", status: 200, reply: effectivePermissions,
		query: map[string]shape{"resourceKind": scopeKind, "resourceId": id}, queryRequired: true},
	"WorkspaceRoleService_PreviewAssignment": {method: "POST", path: "/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", status: 200, reply: effectivePermissions,
		request: object(map[string]shape{"resourceKind": scopeKind, "resourceId": id, "proposed": *object(map[string]shape{"scopeId": id, "roleIds": arrayOf(id)})})},
}

// testContract compares the running API and its published description with
// operations, each on its own, so the two cannot agree on the same mistake.
func testContract(t *testing.T) {
	mailpit, err := tc.Run(t.Context(), support.Image(t, "mailpit"), tc.WithExposedPorts("1025/tcp", "8025/tcp"),
		tc.WithWaitStrategy(wait.ForHTTP("/livez").WithPort("8025/tcp")))
	tc.CleanupContainer(t, mailpit)
	if err != nil {
		t.Fatal(err)
	}
	smtp, err := mailpit.PortEndpoint(t.Context(), "1025/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	inbox, err := mailpit.PortEndpoint(t.Context(), "8025/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("live invitations", testInvitationResponses)
	startStorage(t)
	addr, _, _ := startServer(t, "SMTP_ADDR="+smtp, "EMAIL_VERIFICATION_ENABLED=true", "VAPID_PRIVATE_KEY="+vapidKey, "THROTTLE_LIMIT=100000",
		"AUTH_THROTTLE_LOGIN=1000/1m", "AUTH_THROTTLE_REGISTER=1000/1m", "AUTH_THROTTLE_MAIL=1000/1m", "AUTH_THROTTLE_RESET=1000/1m")
	base := "http://" + addr
	t.Run("published description", func(t *testing.T) { testDescription(t, base) })
	t.Run("live responses", func(t *testing.T) { testResponses(t, base, inbox) })
}

// apiClient sends requests to a running API and checks every reply against
// operations.
type apiClient struct {
	base string
	// called holds the operations that answered successfully.
	called map[string]bool
}

// request holds what one call sends besides its operation.
type request struct {
	params []string // path parameters in order
	query  string
	token  string
	body   string
	cookie *http.Cookie
}

func (c *apiClient) send(t *testing.T, name string, in request) (*http.Response, []byte) {
	t.Helper()
	op, ok := operations[name]
	if !ok {
		t.Fatalf("unknown operation %s", name)
	}
	path := op.path
	for _, param := range in.params {
		open, end := strings.Index(path, "{"), strings.Index(path, "}")
		path = path[:open] + param + path[end+1:]
	}
	var headers []string
	if in.token != "" {
		headers = append(headers, "Authorization", "Bearer "+in.token)
	}
	if in.cookie != nil {
		headers = append(headers, "Cookie", in.cookie.Name+"="+in.cookie.Value)
	}
	return send(t, op.method, c.base+path+in.query, in.body, headers...)
}

// ok requires the promised successful reply and returns its decoded body and
// its cookie, nil when the operation sets none.
func (c *apiClient) ok(t *testing.T, name string, in request) (any, *http.Cookie) {
	t.Helper()
	res, body := c.send(t, name, in)
	op := operations[name]
	c.called[name] = true
	if res.StatusCode != op.status {
		t.Fatalf("%s = %d %s, want %d", name, res.StatusCode, body, op.status)
	}
	cookies := res.Cookies()
	if !op.cookie && len(cookies) != 0 || op.cookie && len(cookies) != 1 {
		t.Fatalf("%s set %d cookies", name, len(cookies))
	}
	var cookie *http.Cookie
	if op.cookie {
		cookie = cookies[0]
		if cookie.Name != "refresh_token" || cookie.Path != "/api/v1/auth" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
			t.Errorf("%s set cookie %v", name, cookie)
		}
	}
	if op.reply == nil {
		if len(body) != 0 {
			t.Errorf("%s replied %s, want an empty body", name, body)
		}
		return nil, cookie
	}
	if op.reply.format == "binary" { // a file, whose content has scenarios of its own
		if got := res.Header.Get("Content-Disposition"); len(body) == 0 || !strings.HasPrefix(got, "attachment; ") {
			t.Errorf("%s replied %d bytes with the Content-Disposition %q, want a file", name, len(body), got)
		}
		return nil, cookie
	}
	return decode(t, name, res, body, *op.reply), cookie
}

// fail requires an error reply with the given code and, for a validation
// failure, one detail per field.
func (c *apiClient) fail(t *testing.T, name string, in request, status int, code string, fields ...string) {
	t.Helper()
	res, body := c.send(t, name, in)
	requireProblem(t, name, res, body, status, code, fields...)
}

func requireProblem(t *testing.T, name string, res *http.Response, body []byte, status int, code string, fields ...string) {
	t.Helper()
	if res.StatusCode != status {
		t.Fatalf("%s = %d %s, want %d", name, res.StatusCode, body, status)
	}
	got := decode(t, name, res, body, *problem).(map[string]any)
	if got["statusCode"] != float64(status) || got["errorCode"] != code {
		t.Errorf("%s failed with %s, want %d %s", name, body, status, code)
	}
	var reported []string
	if details, ok := got["details"].([]any); ok {
		for _, detail := range details {
			reported = append(reported, detail.(map[string]any)["field"].(string))
		}
	}
	if !slices.Equal(reported, fields) {
		t.Errorf("%s reported fields %v, want %v", name, reported, fields)
	}
}

// decode returns the JSON body, which must have the wanted shape.
func decode(t *testing.T, name string, res *http.Response, body []byte, want shape) any {
	t.Helper()
	if got := res.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("%s Content-Type = %q", name, got)
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("%s: %v in %s", name, err, body)
	}
	if err := checkValue("body", value, want); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

// checkValue reports how a decoded JSON value differs from want.
func checkValue(at string, value any, want shape) error {
	if value == nil {
		if want.nullable {
			return nil
		}
		return fmt.Errorf("%s is null", at)
	}
	mismatch := fmt.Errorf("%s = %v, want %s %s", at, value, want.kind, want.format)
	var errs []error
	switch want.kind {
	case "":
	case "object":
		got, ok := value.(map[string]any)
		if !ok {
			return mismatch
		}
		expected := map[string]bool{}
		for key, field := range want.fields {
			name, optional := strings.CutSuffix(key, "?")
			expected[name] = true
			if child, ok := got[name]; ok {
				errs = append(errs, checkValue(at+"."+name, child, field))
			} else if !optional {
				errs = append(errs, fmt.Errorf("%s.%s is missing", at, name))
			}
		}
		for name, child := range got {
			switch {
			case expected[name]:
			case want.values != nil:
				errs = append(errs, checkValue(at+"."+name, child, *want.values))
			default:
				errs = append(errs, fmt.Errorf("%s.%s is unexpected", at, name))
			}
		}
	case "array":
		got, ok := value.([]any)
		if !ok {
			return mismatch
		}
		for i, item := range got {
			errs = append(errs, checkValue(at+"."+strconv.Itoa(i), item, *want.items))
		}
	case "number":
		if _, ok := value.(float64); !ok {
			return mismatch
		}
	case "integer":
		if got, ok := value.(float64); !ok || got != math.Trunc(got) {
			return mismatch
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return mismatch
		}
	case "string":
		got, ok := value.(string)
		if !ok || want.enum != nil && !slices.Contains(want.enum, got) {
			return mismatch
		}
		var err error
		switch want.format {
		case "uuid":
			err = uuid.Validate(got)
		case "date-time":
			_, err = time.Parse(time.RFC3339Nano, got)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", at, err)
		}
	default:
		return fmt.Errorf("%s: unsupported shape %q", at, want.kind)
	}
	return errors.Join(errs...)
}

// field returns the string stored under name in a decoded object.
func field(t *testing.T, value any, name string) string {
	t.Helper()
	got, ok := value.(map[string]any)[name].(string)
	if !ok || got == "" {
		t.Fatalf("no %s in %v", name, value)
	}
	return got
}

func testResponses(t *testing.T, base, inbox string) {
	c := &apiClient{base: base, called: map[string]bool{}}
	const (
		member   = "contract@example.test"
		password = "first-password"
		changed  = "second-password"
		reset    = "third-password"
	)
	unknown := uuid.NewString()
	login := func(address, password string) (string, *http.Cookie) {
		t.Helper()
		body, cookie := c.ok(t, "AuthService_Login", request{body: `{"email":"` + address + `","password":"` + password + `"}`})
		if cookie.Value != field(t, body, "refreshToken") || cookie.MaxAge != 30*24*60*60 {
			t.Fatalf("login cookie = %v, want the refresh token for 30 days", cookie)
		}
		return field(t, body, "accessToken"), cookie
	}

	for _, name := range []string{"HealthService_Live", "HealthService_Check", "HealthService_Check2"} {
		c.ok(t, name, request{})
	}
	res, body := send(t, "GET", base+"/api/v1/nowhere", "")
	requireProblem(t, "unknown route", res, body, 404, "NOT_FOUND")

	// Admission, as the seeded administrator and as a visitor.
	admin, _ := login("admin@example.test", "test-admin-secret")
	admission := func(mode, domains string) request {
		return request{token: admin, body: `{"registrationMode":"` + mode + `","approvedDomains":` + domains + `,"localSignInEnabled":true}`}
	}
	c.ok(t, "SettingsService_GetGeneralSettings", request{token: admin})
	c.fail(t, "SettingsService_UpdateGeneralSettings", request{token: admin}, 400, "VALIDATION_FAILED", "emailNotifications", "pushNotifications", "trashDays", "versionDays")
	c.ok(t, "SettingsService_UpdateGeneralSettings", request{token: admin, body: `{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}`})
	c.ok(t, "SettingsService_GetAdmissionSettings", request{token: admin})
	c.fail(t, "SettingsService_UpdateAdmissionSettings", request{token: admin}, 400, "VALIDATION_FAILED", "approvedDomains", "localSignInEnabled", "registrationMode")
	c.ok(t, "SettingsService_UpdateAdmissionSettings", admission("approved_domains", `["other.test"]`))
	c.ok(t, "AuthService_GetAdmission", request{})
	c.fail(t, "AuthService_Register", request{body: `{"email":"` + member + `","password":"` + password + `","name":"Contract"}`}, 403, "AUTH_EMAIL_DOMAIN_NOT_ALLOWED")
	c.ok(t, "SettingsService_UpdateAdmissionSettings", admission("open", "[]"))

	// Registration, verification and recovery.
	registration := request{body: `{"email":"` + member + `","password":"` + password + `","name":"Contract"}`}
	c.ok(t, "AuthService_Register", registration)
	c.fail(t, "AuthService_Register", registration, 409, "USER_EMAIL_TAKEN")
	c.fail(t, "AuthService_Register", request{}, 400, "VALIDATION_FAILED", "email", "name", "password")
	c.fail(t, "AuthService_Register", request{body: "{"}, 400, "BAD_REQUEST")
	c.fail(t, "AuthService_Login", request{body: `{"email":"` + member + `","password":"` + password + `"}`}, 403, "AUTH_EMAIL_NOT_VERIFIED")
	verification := request{body: `{"token":"` + mailedToken(t, inbox, member, "/verify-email") + `"}`}
	c.ok(t, "AuthService_VerifyEmail", verification)
	c.fail(t, "AuthService_VerifyEmail", verification, 400, "AUTH_INVALID_TOKEN")
	for _, address := range []string{member, "nobody@example.test"} {
		c.ok(t, "AuthService_ResendVerification", request{body: `{"email":"` + address + `"}`})
		c.ok(t, "AuthService_ForgotPassword", request{body: `{"email":"` + address + `"}`})
	}

	// Sessions and the refresh cookie.
	c.fail(t, "AuthService_Login", request{body: `{"email":"` + member + `","password":"wrong-password"}`}, 401, "AUTH_INVALID_CREDENTIALS")
	first, cookie := login(member, password)
	pair, rotated := c.ok(t, "AuthService_Refresh", request{cookie: cookie})
	if rotated.Value == cookie.Value || rotated.Value != field(t, pair, "refreshToken") || rotated.MaxAge != 30*24*60*60 {
		t.Errorf("refresh cookie = %v, want a rotated token for 30 days", rotated)
	}
	c.ok(t, "AuthService_Refresh", request{body: `{"refreshToken":"` + rotated.Value + `"}`})
	c.fail(t, "AuthService_Refresh", request{}, 401, "AUTH_INVALID_REFRESH_TOKEN")
	c.ok(t, "AuthService_GetProfile", request{token: first})
	c.fail(t, "AuthService_GetProfile", request{}, 401, "AUTH_UNAUTHENTICATED")
	c.ok(t, "AuthService_UpdateProfile", request{token: first, body: `{"name":"Renamed"}`})
	subscription := request{token: first, body: (&pushService{Server: &httptest.Server{URL: "https://push.example"}, browser: newBrowser(t), secret: []byte("sixteen byte key")}).subscription("/contract")}
	c.ok(t, "PushService_SavePushSubscription", subscription)
	c.fail(t, "PushService_SavePushSubscription", request{token: first}, 400, "VALIDATION_FAILED", "endpoint", "keys")
	c.ok(t, "PushService_DeletePushSubscription", request{token: first})
	c.ok(t, "PreferencesService_GetPreferences", request{token: first})
	c.ok(t, "PreferencesService_UpdatePreferences", request{token: first, body: `{"theme":"dark","timeZone":"Asia/Jakarta"}`})
	c.fail(t, "PreferencesService_UpdatePreferences", request{token: first, body: `{"theme":"sepia","timeZone":"nowhere"}`}, 400, "VALIDATION_FAILED", "theme", "timeZone")
	c.ok(t, "AuthService_SelectIdentity", request{token: first, body: `{"identityType":"staff"}`})
	c.fail(t, "AuthService_SelectIdentity", request{token: first, body: `{"identityType":"administrator"}`}, 403, "AUTH_IDENTITY_UNAVAILABLE")
	c.fail(t, "AuthService_SelectIdentity", request{token: first, body: `{"identityType":"owner"}`}, 400, "VALIDATION_FAILED", "identityType")
	c.fail(t, "AuthService_SelectIdentity", request{body: `{"identityType":"staff"}`}, 401, "AUTH_UNAUTHENTICATED")
	login(member, password)
	sessions, _ := c.ok(t, "SessionService_ListMySessions", request{token: first})
	if len(sessions.([]any)) != 2 {
		t.Fatalf("sessions = %v, want 2", sessions)
	}
	c.ok(t, "SessionService_RevokeMySession", request{token: first, params: []string{field(t, sessions.([]any)[0], "id")}})
	c.fail(t, "SessionService_RevokeMySession", request{token: first, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "SessionService_RevokeOtherSessions", request{token: first})
	c.fail(t, "AuthService_ChangePassword", request{token: first, body: `{"currentPassword":"wrong-password","newPassword":"` + changed + `"}`}, 400, "AUTH_INVALID_CURRENT_PASSWORD")
	c.ok(t, "AuthService_ChangePassword", request{token: first, body: `{"currentPassword":"` + password + `","newPassword":"` + changed + `"}`})
	recovery := request{body: `{"token":"` + mailedToken(t, inbox, member, "/reset-password") + `","password":"` + reset + `"}`}
	c.ok(t, "AuthService_ResetPassword", recovery)
	c.fail(t, "AuthService_ResetPassword", recovery, 400, "AUTH_INVALID_TOKEN")
	second, _ := login(member, reset)
	c.fail(t, "RoleService_ListRoles", request{token: second}, 403, "AUTH_FORBIDDEN")
	if _, cleared := c.ok(t, "AuthService_Logout", request{token: second}); cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Errorf("logout cookie = %v, want it cleared", cleared)
	}

	// Roles, users and their sessions, as the seeded administrator.
	granted, _ := c.ok(t, "PermissionService_ListPermissions", request{token: admin})
	if len(granted.([]any)) != 19 {
		t.Errorf("permissions = %v, want all 19", granted)
	}
	role, _ := c.ok(t, "RoleService_CreateRole", request{token: admin, body: `{"name":"contract-reader","permissions":["users:read"]}`})
	roleID := []string{field(t, role, "id")}
	c.fail(t, "RoleService_CreateRole", request{token: admin, body: `{"name":"contract-reader","permissions":[]}`}, 409, "ROLE_NAME_TAKEN")
	c.fail(t, "RoleService_CreateRole", request{token: admin, body: `{"name":"other","permissions":["users:fly"]}`}, 400, "VALIDATION_FAILED", "permissions")
	c.ok(t, "RoleService_GetRole", request{token: admin, params: roleID})
	c.fail(t, "RoleService_GetRole", request{token: admin, params: []string{"not-a-uuid"}}, 400, "BAD_REQUEST")
	c.ok(t, "RoleService_ListRoles", request{token: admin})
	c.ok(t, "RoleService_UpdateRole", request{token: admin, params: roleID, body: `{"description":"Reads users","permissions":["users:read","roles:read"]}`})

	created, _ := c.ok(t, "UserService_CreateUser", request{token: admin,
		body: `{"email":"managed@example.test","name":"Managed","password":"` + password + `","emailVerified":true,"roleIds":["` + roleID[0] + `"]}`})
	userID := []string{field(t, created, "id")}
	c.ok(t, "UserService_GetUser", request{token: admin, params: userID})
	c.fail(t, "UserService_GetUser", request{token: admin, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "UserService_UpdateUser", request{token: admin, params: userID, body: `{"name":"Still managed","roleIds":[]}`})
	page, _ := c.ok(t, "UserService_ListUsers", request{token: admin, query: "?page=1&limit=1&search=managed"})
	if got := page.(map[string]any); got["total"] != 1.0 || got["page"] != 1.0 || got["limit"] != 1.0 || len(got["items"].([]any)) != 1 {
		t.Errorf("user page = %v, want the managed user on a page of 1", got)
	}
	c.fail(t, "UserService_ListUsers", request{token: admin, query: "?limit=101&sort=name"}, 400, "VALIDATION_FAILED", "limit", "sort")
	login("managed@example.test", password)
	devices, _ := c.ok(t, "SessionService_ListUserSessions", request{token: admin, params: userID})
	if len(devices.([]any)) != 1 {
		t.Fatalf("managed sessions = %v, want 1", devices)
	}
	all, _ := c.ok(t, "SessionService_ListSessions", request{token: admin, query: "?limit=1"})
	if newest := all.(map[string]any)["items"].([]any); len(newest) != 1 || field(t, newest[0], "id") != field(t, devices.([]any)[0], "id") {
		t.Errorf("newest session = %v, want the managed user's", newest)
	}
	c.fail(t, "SessionService_ListSessions", request{token: admin, query: "?limit=101&sort=name"}, 400, "VALIDATION_FAILED", "limit", "sort")
	c.ok(t, "SessionService_RevokeUserSession", request{token: admin, params: []string{userID[0], field(t, devices.([]any)[0], "id")}})
	devices, _ = c.ok(t, "SessionService_ListUserSessions", request{token: admin, params: userID})
	if len(devices.([]any)) != 0 {
		t.Errorf("managed sessions = %v, want an empty array", devices)
	}
	c.ok(t, "UserService_SetUserIdentity", request{token: admin, params: []string{userID[0], "staff"}, body: `{"enabled":false}`})
	c.fail(t, "UserService_SetUserIdentity", request{token: admin, params: []string{unknown, "staff"}, body: `{"enabled":false}`}, 404, "NOT_FOUND")
	c.fail(t, "UserService_SetUserIdentity", request{token: admin, params: []string{userID[0], "owner"}}, 400, "VALIDATION_FAILED", "enabled", "identityType")
	c.ok(t, "UserService_DeleteUser", request{token: admin, params: userID})

	// Workspaces, created by the administrator and used by their owner.
	creation := request{token: admin, body: `{"name":"Contract","slug":"contract","ownerEmail":"` + member + `"}`}
	created, _ = c.ok(t, "WorkspaceService_CreateWorkspace", creation)
	workspaceID := []string{field(t, created, "id")}
	c.fail(t, "WorkspaceService_CreateWorkspace", creation, 409, "WORKSPACE_SLUG_TAKEN")
	c.fail(t, "WorkspaceService_CreateWorkspace", request{token: admin}, 400, "VALIDATION_FAILED", "name", "slug")
	c.fail(t, "WorkspaceService_CreateWorkspace", request{token: admin, body: `{"name":"Contract","slug":"admin","ownerEmail":"` + member + `"}`}, 409, "WORKSPACE_SLUG_RESERVED")
	c.fail(t, "WorkspaceService_CreateWorkspace", request{token: admin, body: `{"name":"Contract","slug":"other","ownerEmail":"nobody@example.test"}`}, 409, "WORKSPACE_OWNER_INELIGIBLE")
	c.ok(t, "WorkspaceService_ListInstallationWorkspaces", request{token: admin, query: "?page=1&limit=1"})
	owner, _ := login(member, reset)
	receiver, _ := c.ok(t, "WebhookService_CreateWebhook", request{token: owner, params: workspaceID, body: `{"url":"https://127.0.0.1/notify","groups":["project"]}`})
	receiverID := []string{workspaceID[0], field(t, receiver, "id")}
	c.ok(t, "WebhookService_ListWebhooks", request{token: owner, params: workspaceID})
	c.ok(t, "WebhookService_ListWebhookEvents", request{token: owner, params: receiverID})
	c.ok(t, "WebhookService_RotateWebhook", request{token: owner, params: receiverID})

	personal, _ := c.ok(t, "PersonalTokenService_IssuePersonalToken", request{token: owner, params: workspaceID, body: `{"name":"Build","actions":["items.read"],"expiresAt":"2099-01-01T00:00:00Z"}`})
	c.ok(t, "PersonalTokenService_ListPersonalTokens", request{token: owner, params: workspaceID})
	c.ok(t, "PersonalTokenService_RevokePersonalToken", request{token: owner, params: []string{workspaceID[0], field(t, personal.(map[string]any)["token"], "id")}})
	c.ok(t, "WorkspaceService_ListWorkspaces", request{token: owner, query: "?page=1&limit=1"})
	c.ok(t, "WorkspaceService_GetWorkspace", request{token: owner, params: workspaceID})
	c.fail(t, "WorkspaceService_GetWorkspace", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	c.fail(t, "WorkspaceService_GetWorkspace", request{token: owner, params: []string{"not-a-uuid"}}, 400, "BAD_REQUEST")
	update := request{token: owner, params: workspaceID, body: `{"updatedAt":"` + field(t, created, "updatedAt") + `","slug":"contract-renamed"}`}
	c.ok(t, "WorkspaceService_UpdateWorkspace", update)
	c.fail(t, "WorkspaceService_UpdateWorkspace", update, 409, "WORKSPACE_CHANGED")
	c.fail(t, "WorkspaceService_UpdateWorkspace", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "updatedAt")
	c.ok(t, "WorkspaceService_FindWorkspace", request{token: owner, params: []string{"contract"}})
	c.ok(t, "NavigationService_GetNavigation", request{token: owner, params: workspaceID})
	c.ok(t, "NavigationService_UpdateNavigation", request{token: owner, params: workspaceID,
		body: `{"collapsedGroups":["work"],"favorites":[{"type":"destination","id":"settings"}],"expandedBranches":["01930000-0000-7000-8000-00000000dead"]}`})
	c.fail(t, "NavigationService_UpdateNavigation", request{token: owner, params: workspaceID, body: `{"favorites":[{"type":"destination","id":"nowhere"}]}`},
		400, "VALIDATION_FAILED", "favorites")
	c.fail(t, "NavigationService_GetNavigation", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "WorkItemDisplayService_GetWorkItemDisplay", request{token: owner, params: workspaceID})
	c.ok(t, "WorkItemDisplayService_ReplaceWorkItemDisplay", request{token: owner, params: workspaceID, body: `{"presentation":"modal","propertyOrder":["status"],"collapsedSections":["activity"]}`})
	c.fail(t, "WorkItemDisplayService_ReplaceWorkItemDisplay", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "collapsedSections", "presentation", "propertyOrder")
	c.fail(t, "WorkspaceService_FindWorkspace", request{token: owner, params: []string{"Contract"}}, 400, "VALIDATION_FAILED", "slug")

	// Projects of the workspace.
	newProject := request{token: owner, params: workspaceID, body: `{"name":"Contract","identifier":"CON","visibility":"private"}`}
	planned, _ := c.ok(t, "ProjectService_CreateProject", newProject)
	var webhookEventID string
	support.Poll(t, 15*time.Second, "refused receiver", func() bool {
		history, _ := c.ok(t, "WebhookService_ListWebhookEvents", request{token: owner, params: receiverID})
		items := history.(map[string]any)["items"].([]any)
		if len(items) != 1 || field(t, items[0], "state") != "failed" {
			return false
		}
		webhookEventID = field(t, items[0], "id")
		return true
	})
	c.ok(t, "WebhookService_RedeliverWebhookEvent", request{token: owner, params: append(slices.Clone(receiverID), webhookEventID)})
	c.ok(t, "WebhookService_DisableWebhook", request{token: owner, params: receiverID})
	c.fail(t, "ProjectService_CreateProject", newProject, 409, "PROJECT_IDENTIFIER_TAKEN")
	c.fail(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "identifier", "name")
	projectID := []string{workspaceID[0], field(t, planned, "id")}
	c.ok(t, "ProjectService_ListProjects", request{token: owner, params: workspaceID, query: "?archived=false&page=1&limit=1"})
	c.ok(t, "ProjectService_GetProject", request{token: owner, params: projectID})
	c.fail(t, "ProjectService_GetProject", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.fail(t, "ProjectService_GetProject", request{token: owner, params: []string{workspaceID[0], "CON"}}, 400, "BAD_REQUEST")
	c.ok(t, "ProjectService_FindProject", request{token: owner, params: []string{workspaceID[0], "con"}})
	planning := request{token: owner, params: projectID, body: `{"updatedAt":"` + field(t, planned, "updatedAt") + `","name":"Planned"}`}
	c.ok(t, "ProjectService_UpdateProject", planning)
	c.fail(t, "ProjectService_UpdateProject", planning, 409, "PROJECT_CHANGED")
	c.fail(t, "ProjectService_UpdateProject", request{token: owner, params: projectID, body: `{"features":[{"key":"views"}]}`}, 400, "VALIDATION_FAILED", "features", "updatedAt")

	// Folders and lists of the project.
	changing := func(from any, members string) string {
		return strings.TrimSuffix(`{"updatedAt":"`+field(t, from, "updatedAt")+`",`+members, ",") + `}`
	}
	folder, _ := c.ok(t, "TreeService_CreateFolder", request{token: owner, params: projectID, body: `{"name":"Folder"}`})
	folderID := []string{workspaceID[0], field(t, folder, "id")}
	c.fail(t, "TreeService_CreateFolder", request{token: owner, params: projectID, body: `{"parentId":"root"}`}, 400, "VALIDATION_FAILED", "name", "parentId")
	list, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: projectID, body: `{"name":"List","icon":"list","parentId":"` + folderID[1] + `"}`})
	listID := []string{workspaceID[0], field(t, list, "id")}
	c.fail(t, "TreeService_CreateList", request{token: owner, params: projectID, body: `{"name":"List","parentId":"` + listID[1] + `"}`}, 400, "VALIDATION_FAILED", "parentId")
	c.ok(t, "TreeService_GetTree", request{token: owner, params: workspaceID})
	c.fail(t, "TreeService_GetTree", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "TreeService_ListProjectLists", request{token: owner, params: projectID, query: "?page=1&limit=1"})
	c.fail(t, "TreeService_ListProjectLists", request{token: owner, params: projectID, query: "?page=0"}, 400, "VALIDATION_FAILED", "page")
	c.ok(t, "TreeService_GetFolder", request{token: owner, params: folderID})
	c.fail(t, "TreeService_GetFolder", request{token: owner, params: listID}, 404, "NOT_FOUND")
	c.ok(t, "TreeService_GetList", request{token: owner, params: listID})
	c.fail(t, "TreeService_GetList", request{token: owner, params: []string{workspaceID[0], "list"}}, 400, "BAD_REQUEST")
	editing := request{token: owner, params: folderID, body: changing(folder, `"name":"Renamed"`)}
	folder, _ = c.ok(t, "TreeService_UpdateFolder", editing)
	c.fail(t, "TreeService_UpdateFolder", editing, 409, "TREE_CHANGED")
	editing = request{token: owner, params: listID, body: changing(list, `"icon":""`)}
	list, _ = c.ok(t, "TreeService_UpdateList", editing)
	c.fail(t, "TreeService_UpdateList", editing, 409, "TREE_CHANGED")
	c.fail(t, "TreeService_MoveFolder", request{token: owner, params: folderID, body: changing(folder, `"parentId":"`+folderID[1]+`"`)}, 409, "MOVE_INTO_DESCENDANT")
	c.ok(t, "TreeService_MoveList", request{token: owner, params: listID, body: changing(list, `"parentId":""`)})
	c.fail(t, "TreeService_MoveList", request{token: owner, params: listID, body: "{}"}, 400, "VALIDATION_FAILED", "parentId", "updatedAt")
	c.ok(t, "TreeService_MoveFolder", request{token: owner, params: folderID, body: changing(folder, `"parentId":"","beforeId":"`+listID[1]+`"`)})
	folder, _ = c.ok(t, "TreeService_GetFolder", request{token: owner, params: folderID})
	restricting := request{token: owner, params: folderID, body: changing(folder, `"restricted":true`)}
	c.ok(t, "TreeService_RestrictFolder", restricting)
	c.fail(t, "TreeService_RestrictFolder", restricting, 409, "TREE_CHANGED")
	c.fail(t, "TreeService_RestrictFolder", request{token: owner, params: folderID, body: "{}"}, 400, "VALIDATION_FAILED", "restricted", "updatedAt")
	near, _ := c.ok(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID, body: `{"name":"Near","identifier":"NEAR"}`})
	near, _ = c.ok(t, "TreeService_CreateFolder", request{token: owner, params: []string{workspaceID[0], field(t, near, "id")}, body: `{"name":"Near"}`})
	list, _ = c.ok(t, "TreeService_GetList", request{token: owner, params: listID})
	c.fail(t, "TreeService_MoveList", request{token: owner, params: listID, body: changing(list, `"parentId":"`+field(t, near, "id")+`"`)}, 409, "MOVE_OUTSIDE_PROJECT")

	// Pages of the project.
	inRoot := `"parentKind":"project","parentId":"` + projectID[1] + `"`
	document, _ := c.ok(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"title":"Page","icon":"book",` + inRoot + `}`})
	documentID := []string{workspaceID[0], field(t, document, "id")}
	inDocument := `"parentKind":"page","parentId":"` + documentID[1] + `"`
	lower, _ := c.ok(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"title":"Below","visibility":"private",` + inDocument + `}`})
	c.fail(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"visibility":"published"}`}, 400, "VALIDATION_FAILED", "parentId", "parentKind", "title", "visibility")
	c.fail(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"title":"Page","parentKind":"folder","parentId":"` + unknown + `"}`}, 400, "VALIDATION_FAILED", "parentId")
	c.ok(t, "PageService_GetPage", request{token: owner, params: []string{workspaceID[0], field(t, lower, "id")}})
	c.fail(t, "PageService_GetPage", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "PageService_GetPageContent", request{token: owner, params: documentID})
	c.fail(t, "PageService_GetPageContent", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "PageService_ListMentionableMembers", request{token: owner, params: documentID, query: "?query=&page=1&limit=1"})
	c.fail(t, "PageService_ListMentionableMembers", request{token: owner, params: documentID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.fail(t, "PageService_ListMentionableMembers", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	kept, _ := c.ok(t, "PageVersionService_CreatePageVersion", request{token: owner, params: documentID, body: `{"name":"Empty"}`})
	c.fail(t, "PageVersionService_CreatePageVersion", request{token: owner, params: documentID, body: `{"name":"Another"}`}, 409, "PAGE_VERSION_NAMED")
	c.fail(t, "PageVersionService_CreatePageVersion", request{token: owner, params: documentID, body: `{}`}, 400, "VALIDATION_FAILED", "name")
	versionID := []string{documentID[0], documentID[1], field(t, kept, "id")}
	noVersion := []string{documentID[0], documentID[1], unknown}
	c.ok(t, "PageVersionService_ListPageVersions", request{token: owner, params: documentID, query: "?page=1&limit=5"})
	c.fail(t, "PageVersionService_ListPageVersions", request{token: owner, params: documentID, query: "?limit=101"}, 400, "VALIDATION_FAILED", "limit")
	c.ok(t, "PageVersionService_GetPageVersion", request{token: owner, params: versionID})
	c.fail(t, "PageVersionService_GetPageVersion", request{token: owner, params: noVersion}, 404, "NOT_FOUND")
	c.ok(t, "PageVersionService_UpdatePageVersion", request{token: owner, params: versionID, body: `{"name":"Start"}`})
	c.fail(t, "PageVersionService_UpdatePageVersion", request{token: owner, params: versionID, body: `{}`}, 400, "VALIDATION_FAILED", "name")
	c.ok(t, "PageVersionService_ComparePageVersions", request{token: owner, params: documentID, query: "?from=" + versionID[2]})
	c.fail(t, "PageVersionService_ComparePageVersions", request{token: owner, params: documentID}, 400, "VALIDATION_FAILED", "from")
	c.ok(t, "PageVersionService_RestorePageVersion", request{token: owner, params: versionID})
	c.fail(t, "PageVersionService_RestorePageVersion", request{token: owner, params: noVersion}, 404, "NOT_FOUND")
	c.ok(t, "PageVersionService_DeletePageVersion", request{token: owner, params: versionID})
	c.fail(t, "PageVersionService_DeletePageVersion", request{token: owner, params: versionID}, 404, "NOT_FOUND")
	c.ok(t, "PageVersionService_GetPageVersionSettings", request{token: owner, params: workspaceID})
	c.ok(t, "PageVersionService_UpdatePageVersionSettings", request{token: owner, params: workspaceID, body: `{"retentionDays":14}`})
	c.fail(t, "PageVersionService_UpdatePageVersionSettings", request{token: owner, params: workspaceID, body: `{"retentionDays":0}`}, 400, "VALIDATION_FAILED", "retentionDays")
	c.ok(t, "PageService_ListPages", request{token: owner, params: workspaceID, query: "?query=page&page=1&limit=1"})
	c.fail(t, "PageService_ListPages", request{token: owner, params: workspaceID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.ok(t, "TreeService_GetTree", request{token: owner, params: workspaceID})
	editing = request{token: owner, params: documentID, body: changing(document, `"title":"Plan"`)}
	document, _ = c.ok(t, "PageService_UpdatePage", editing)
	c.fail(t, "PageService_UpdatePage", editing, 409, "PAGE_CHANGED")
	c.fail(t, "PageService_MovePage", request{token: owner, params: documentID, body: changing(document, inDocument)}, 409, "MOVE_INTO_DESCENDANT")
	c.fail(t, "PageService_MovePage", request{token: owner, params: documentID}, 400, "VALIDATION_FAILED", "parentId", "parentKind", "updatedAt")
	document, _ = c.ok(t, "PageService_MovePage", request{token: owner, params: documentID, body: changing(document, `"parentKind":"folder","parentId":"`+folderID[1]+`"`)})
	restricting = request{token: owner, params: documentID, body: changing(document, `"visibility":"restricted","people":[{"id":"`+field(t, document.(map[string]any)["owner"], "id")+`","permissions":["page.comment"]}]`)}
	c.ok(t, "PageService_SharePage", restricting)
	c.fail(t, "PageService_SharePage", restricting, 409, "PAGE_CHANGED")
	c.fail(t, "PageService_SharePage", request{token: owner, params: documentID}, 400, "VALIDATION_FAILED", "updatedAt", "visibility")
	c.ok(t, "PageService_GetPageSharing", request{token: owner, params: documentID})
	c.fail(t, "PageService_GetPageSharing", request{token: owner, params: []string{workspaceID[0], "page"}}, 400, "BAD_REQUEST")
	c.ok(t, "PageService_VisitPage", request{token: owner, params: documentID})
	c.fail(t, "PageService_VisitPage", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "PageService_ListRecentPages", request{token: owner, params: workspaceID, query: "?limit=5"})
	c.fail(t, "PageService_ListRecentPages", request{token: owner, params: workspaceID, query: "?limit=51"}, 400, "VALIDATION_FAILED", "limit")
	// The files of a page, and a template with them.
	inFolder := `"parentKind":"folder","parentId":"` + folderID[1] + `"`
	attached := request{token: owner, params: documentID, body: attachmentBody("notes.txt", "text/plain", 5)}
	c.fail(t, "PageAttachmentService_CreatePageAttachment", request{token: owner, params: documentID}, 400, "VALIDATION_FAILED", "contentType", "name", "sizeBytes")
	taken, _ := c.ok(t, "PageAttachmentService_CreatePageAttachment", attached)
	pageFileID := append(slices.Clone(documentID), field(t, taken, "id"))
	c.fail(t, "PageAttachmentService_ConfirmPageAttachment", request{token: owner, params: pageFileID}, 409, "ATTACHMENT_NOT_UPLOADED")
	c.ok(t, "PageAttachmentService_RenewPageUploadLink", request{token: owner, params: pageFileID})
	(upload{URL: field(t, taken, "url"), Headers: map[string]string{"Content-Type": "text/plain"}}).send(t, "hello")
	c.ok(t, "PageAttachmentService_ConfirmPageAttachment", request{token: owner, params: pageFileID})
	c.fail(t, "PageAttachmentService_CancelPageUpload", request{token: owner, params: pageFileID}, 409, "ATTACHMENT_COMPLETE")
	taken, _ = c.ok(t, "PageAttachmentService_CreatePageAttachment", attached)
	c.ok(t, "PageAttachmentService_CancelPageUpload", request{token: owner, params: append(slices.Clone(documentID), field(t, taken, "id"))})
	c.ok(t, "PageAttachmentService_ListPageAttachments", request{token: owner, params: documentID})
	c.ok(t, "PageAttachmentService_CreatePageDownloadLink", request{token: owner, params: pageFileID})
	contractTeam := team{identityAdmin: identityAdmin{base: c.base}, owner: owner}
	contractTeam.w.ID = workspaceID[0]
	contractTeam.openEditor(t, c.base, owner, wikiPage{ID: documentID[1]}).save(t, nodes(t, inLine(refer("pageReference", unknown), refer("pageReference", documentID[1]))+","+media("file", pageFileID[2])))
	c.ok(t, "PageService_GetPageContent", request{token: owner, params: documentID})
	c.ok(t, "PageService_ListPageReferences", request{token: owner, params: documentID})
	c.fail(t, "PageService_ListPageReferences", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	publishing := request{token: owner, params: documentID}
	c.fail(t, "PageService_PublishPage", publishing, 409, "PUBLIC_SHARING_DISABLED")
	c.ok(t, "SettingsService_GetPublicSharing", request{token: admin})
	c.fail(t, "SettingsService_UpdatePublicSharing", request{token: admin}, 400, "VALIDATION_FAILED", "enabled")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":true}`})
	public, _ := c.ok(t, "PageService_PublishPage", publishing)
	reading := `{"token":"` + field(t, public.(map[string]any)["publication"], "token") + `"`
	c.ok(t, "PublicPageService_ReadPublicPage", request{body: reading + "}"})
	c.fail(t, "PublicPageService_ReadPublicPage", request{}, 404, "NOT_FOUND")
	c.ok(t, "PublicPageService_CreatePublicPageDownloadLink", request{body: reading + `,"attachmentId":"` + pageFileID[2] + `"}`})
	c.fail(t, "PublicPageService_CreatePublicPageDownloadLink", request{body: reading + "}"}, 404, "NOT_FOUND")
	c.ok(t, "PageService_WithdrawPage", publishing)
	c.ok(t, "PageService_ListPagePublications", publishing)
	c.fail(t, "PageService_ListPagePublications", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":false}`})
	c.ok(t, "PageService_ExportPage", request{token: owner, params: documentID, query: "?format=markdown"})
	c.ok(t, "PageService_ExportPage", request{token: owner, params: documentID, query: "?format=pdf"})
	c.fail(t, "PageService_ExportPage", request{token: owner, params: documentID, query: "?format=html"}, 400, "VALIDATION_FAILED", "format")
	c.fail(t, "PageService_ExportPage", request{token: owner, params: []string{workspaceID[0], unknown}, query: "?format=pdf"}, 404, "NOT_FOUND")
	c.fail(t, "PageTemplateService_CreatePageTemplate", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "name")
	pageTemplate, _ := c.ok(t, "PageTemplateService_CreatePageTemplate", request{token: owner, params: workspaceID, body: `{"name":"Plan","description":"","projectId":"","pageId":"` + documentID[1] + `"}`})
	pageTemplateID := []string{workspaceID[0], field(t, pageTemplate, "id")}
	c.ok(t, "PageTemplateService_ListPageTemplates", request{token: owner, params: workspaceID, query: "?parentKind=folder&parentId=" + folderID[1]})
	c.fail(t, "PageTemplateService_ListPageTemplates", request{token: owner, params: workspaceID, query: "?parentKind=list&parentId=here"}, 400, "VALIDATION_FAILED", "parentId", "parentKind")
	started, _ := c.ok(t, "PageTemplateService_GetPageTemplateContent", request{token: owner, params: pageTemplateID, query: "?parentKind=folder&parentId=" + folderID[1]})
	references := started.(map[string]any)["references"].([]any)
	templateFileID := append(slices.Clone(pageTemplateID), field(t, references[len(references)-1], "id"))
	c.ok(t, "PageTemplateService_CreatePageTemplateDownloadLink", request{token: owner, params: templateFileID, body: `{` + inFolder + `}`})
	c.fail(t, "PageTemplateService_CreatePageTemplateDownloadLink", request{token: owner, params: append(slices.Clone(pageTemplateID), unknown)}, 404, "NOT_FOUND")
	c.ok(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"title":"Copy","templateId":"` + pageTemplateID[1] + `",` + inFolder + `}`})
	c.fail(t, "PageService_CreatePage", request{token: owner, params: workspaceID, body: `{"title":"Copy","templateId":"` + unknown + `",` + inFolder + `}`}, 400, "VALIDATION_FAILED", "templateId")
	revisingTemplate := request{token: owner, params: pageTemplateID, body: changing(pageTemplate, `"name":"Outline","content":{"type":"doc"}`)}
	c.ok(t, "PageTemplateService_UpdatePageTemplate", revisingTemplate)
	c.fail(t, "PageTemplateService_UpdatePageTemplate", revisingTemplate, 409, "PAGE_TEMPLATE_CHANGED")
	c.fail(t, "PageTemplateService_UpdatePageTemplate", request{token: owner, params: pageTemplateID}, 400, "VALIDATION_FAILED", "updatedAt")
	c.ok(t, "PageTemplateService_DeletePageTemplate", request{token: owner, params: pageTemplateID})
	c.fail(t, "PageTemplateService_DeletePageTemplate", request{token: owner, params: pageTemplateID}, 404, "NOT_FOUND")
	c.ok(t, "TrashService_DeletePage", request{token: owner, params: documentID})
	c.fail(t, "TrashService_DeletePage", request{token: owner, params: documentID}, 404, "NOT_FOUND")

	// The archive and the Trash.
	set, _ := c.ok(t, "ProjectService_GetProject", request{token: owner, params: projectID})
	archiving := request{token: owner, params: projectID, body: `{"updatedAt":"` + field(t, set, "updatedAt") + `"}`}
	set, _ = c.ok(t, "ProjectService_ArchiveProject", archiving)
	c.fail(t, "ProjectService_ArchiveProject", archiving, 409, "PROJECT_ARCHIVED")
	c.fail(t, "ProjectService_ArchiveProject", request{token: owner, params: projectID, body: "{}"}, 400, "VALIDATION_FAILED", "updatedAt")
	c.fail(t, "TreeService_CreateList", request{token: owner, params: projectID, body: `{"name":"Late"}`}, 409, "PROJECT_ARCHIVED")
	c.fail(t, "ProjectService_UnarchiveProject", archiving, 409, "PROJECT_CHANGED")
	c.ok(t, "ProjectService_UnarchiveProject", request{token: owner, params: projectID, body: `{"updatedAt":"` + field(t, set, "updatedAt") + `"}`})
	inside, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: projectID, body: `{"name":"Inside","parentId":"` + folderID[1] + `"}`})
	newest := func() []string {
		t.Helper()
		page, _ := c.ok(t, "TrashService_ListTrash", request{token: owner, params: workspaceID, query: "?page=1&limit=1"})
		return []string{workspaceID[0], field(t, page.(map[string]any)["items"].([]any)[0], "id")}
	}
	c.ok(t, "TrashService_DeleteList", request{token: owner, params: []string{workspaceID[0], field(t, inside, "id")}})
	insideID := newest()
	c.ok(t, "TrashService_DeleteFolder", request{token: owner, params: folderID})
	c.fail(t, "TrashService_DeleteFolder", request{token: owner, params: folderID}, 404, "NOT_FOUND")
	c.fail(t, "TrashService_RestoreDeletion", request{token: owner, params: insideID}, 409, "RESTORE_PARENT_UNAVAILABLE")
	c.fail(t, "TrashService_RestoreDeletion", request{token: owner, params: insideID, body: `{"parentId":"` + unknown + `"}`}, 400, "VALIDATION_FAILED", "parentId")
	c.fail(t, "TrashService_RestoreDeletion", request{token: owner, params: []string{workspaceID[0], "newest"}}, 400, "BAD_REQUEST")
	c.ok(t, "TrashService_RestoreDeletion", request{token: owner, params: insideID, body: `{"parentId":""}`})
	c.ok(t, "TrashService_DeleteProject", request{token: owner, params: projectID})
	purging := request{token: owner, params: newest()}
	c.ok(t, "TrashService_PurgeDeletion", purging)
	c.fail(t, "TrashService_PurgeDeletion", purging, 404, "NOT_FOUND")
	c.ok(t, "TrashService_GetTrashSettings", request{token: owner, params: workspaceID})
	c.ok(t, "TrashService_UpdateTrashSettings", request{token: owner, params: workspaceID, body: `{"retentionDays":14}`})
	c.fail(t, "TrashService_UpdateTrashSettings", request{token: owner, params: workspaceID, body: `{"retentionDays":0}`}, 400, "VALIDATION_FAILED", "retentionDays")

	// Status categories.
	newCategory := request{token: owner, params: workspaceID, body: `{"name":"Verification","color":"#0091ff","isStarted":true}`}
	category, _ := c.ok(t, "StatusCategoryService_CreateStatusCategory", newCategory)
	c.fail(t, "StatusCategoryService_CreateStatusCategory", newCategory, 409, "STATUS_CATEGORY_NAME_TAKEN")
	c.fail(t, "StatusCategoryService_CreateStatusCategory", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "color", "name")
	categoryID := []string{workspaceID[0], field(t, category, "id")}
	recoloring := request{token: owner, params: categoryID, body: `{"updatedAt":"` + field(t, category, "updatedAt") + `","color":"#000000"}`}
	c.ok(t, "StatusCategoryService_UpdateStatusCategory", recoloring)
	c.fail(t, "StatusCategoryService_UpdateStatusCategory", recoloring, 409, "STATUS_CATEGORY_CHANGED")
	c.ok(t, "StatusCategoryService_DeleteStatusCategory", request{token: owner, params: categoryID})
	c.fail(t, "StatusCategoryService_DeleteStatusCategory", request{token: owner, params: categoryID}, 404, "NOT_FOUND")
	listed, _ := c.ok(t, "StatusCategoryService_ListStatusCategories", request{token: owner, params: workspaceID})
	var order []string
	for _, item := range listed.([]any) {
		order = append(order, field(t, item, "id"))
	}
	turned := slices.Clone(order)
	slices.Reverse(turned)
	arranging := request{token: owner, params: workspaceID, body: orderBody(turned, order)}
	c.ok(t, "StatusCategoryService_ArrangeStatusCategories", arranging)
	c.fail(t, "StatusCategoryService_ArrangeStatusCategories", arranging, 409, "STATUS_CATEGORY_CHANGED")

	// Types and priorities share their rules, so each gets the same requests.
	for _, catalog := range []struct{ create, update, list, arrange, remove, code string }{
		{"WorkItemTypeService_CreateWorkItemType", "WorkItemTypeService_UpdateWorkItemType", "WorkItemTypeService_ListWorkItemTypes",
			"WorkItemTypeService_ArrangeWorkItemTypes", "WorkItemTypeService_DeleteWorkItemType", "WORK_ITEM_TYPE"},
		{"WorkItemPriorityService_CreateWorkItemPriority", "WorkItemPriorityService_UpdateWorkItemPriority", "WorkItemPriorityService_ListWorkItemPriorities",
			"WorkItemPriorityService_ArrangeWorkItemPriorities", "WorkItemPriorityService_DeleteWorkItemPriority", "WORK_ITEM_PRIORITY"},
	} {
		creating := request{token: owner, params: workspaceID, body: `{"name":"Blocker","icon":"flag","color":"#0091ff"}`}
		created, _ := c.ok(t, catalog.create, creating)
		c.fail(t, catalog.create, creating, 409, catalog.code+"_NAME_TAKEN")
		c.fail(t, catalog.create, request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "color", "name")
		createdID := []string{workspaceID[0], field(t, created, "id")}
		editing := request{token: owner, params: createdID, body: `{"updatedAt":"` + field(t, created, "updatedAt") + `","color":"#000000"}`}
		c.ok(t, catalog.update, editing)
		c.fail(t, catalog.update, editing, 409, catalog.code+"_CHANGED")
		c.ok(t, catalog.remove, request{token: owner, params: createdID})
		c.fail(t, catalog.remove, request{token: owner, params: createdID}, 404, "NOT_FOUND")
		choices, _ := c.ok(t, catalog.list, request{token: owner, params: workspaceID})
		var ids []string
		for _, item := range choices.([]any) {
			ids = append(ids, field(t, item, "id"))
		}
		reversed := slices.Clone(ids)
		slices.Reverse(reversed)
		ranking := request{token: owner, params: workspaceID, body: orderBody(reversed, ids)}
		c.ok(t, catalog.arrange, ranking)
		c.fail(t, catalog.arrange, ranking, 409, catalog.code+"_CHANGED")
	}

	// What the work items of a project can be.
	labelled, _ := c.ok(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID, body: `{"name":"Labelled","identifier":"LBL"}`})
	labelledID := []string{workspaceID[0], field(t, labelled, "id")}
	offered, _ := c.ok(t, "ProjectWorkItemService_GetWorkItemSettings", request{token: owner, params: labelledID})
	onlyType := field(t, offered.(map[string]any)["types"].([]any)[0], "id")
	selecting := request{token: owner, params: labelledID, body: `{"updatedAt":"` + field(t, offered, "updatedAt") + `","restricted":true,"typeIds":["` + onlyType + `"]}`}
	c.ok(t, "ProjectWorkItemService_SelectWorkItemTypes", selecting)
	c.fail(t, "ProjectWorkItemService_SelectWorkItemTypes", selecting, 409, "PROJECT_CHANGED")
	c.fail(t, "ProjectWorkItemService_SelectWorkItemTypes", request{token: owner, params: labelledID, body: "{}"}, 400, "VALIDATION_FAILED", "restricted", "updatedAt")
	c.fail(t, "WorkItemTypeService_DeleteWorkItemType", request{token: owner, params: []string{workspaceID[0], onlyType}}, 409, "WORK_ITEM_TYPE_IN_USE")
	labelling := request{token: owner, params: labelledID, body: `{"name":"Backend","color":"#0091ff"}`}
	label, _ := c.ok(t, "ProjectWorkItemService_CreateLabel", labelling)
	c.fail(t, "ProjectWorkItemService_CreateLabel", labelling, 409, "LABEL_NAME_TAKEN")
	labelID := append(slices.Clone(labelledID), field(t, label, "id"))
	relabelling := request{token: owner, params: labelID, body: `{"updatedAt":"` + field(t, label, "updatedAt") + `","name":"API"}`}
	c.ok(t, "ProjectWorkItemService_UpdateLabel", relabelling)
	c.fail(t, "ProjectWorkItemService_UpdateLabel", relabelling, 409, "LABEL_CHANGED")
	c.ok(t, "ProjectWorkItemService_GetWorkItemSettings", request{token: owner, params: labelledID})
	c.ok(t, "ProjectWorkItemService_DeleteLabel", request{token: owner, params: labelID})
	c.fail(t, "ProjectWorkItemService_DeleteLabel", request{token: owner, params: labelID}, 404, "NOT_FOUND")

	// Estimation, first with a scale of the team and then with one that sums hours.
	scaling := request{token: owner, params: workspaceID, body: `{"name":"Risk","kind":"CUSTOM","values":[{"label":"Low"},{"label":"High"}]}`}
	scale, _ := c.ok(t, "EstimationScaleService_CreateEstimationScale", scaling)
	c.fail(t, "EstimationScaleService_CreateEstimationScale", scaling, 409, "ESTIMATION_SCALE_NAME_TAKEN")
	c.fail(t, "EstimationScaleService_CreateEstimationScale", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "kind", "name", "values")
	scaleID := []string{workspaceID[0], field(t, scale, "id")}
	c.ok(t, "EstimationScaleService_ListEstimationScales", request{token: owner, params: workspaceID})
	low := field(t, scale.(map[string]any)["values"].([]any)[0], "id")
	rescaling := request{token: owner, params: scaleID, body: changing(scale, `"name":"Danger","values":[{"id":"`+low+`","label":"Lowest"},{"label":"Highest"}]`)}
	c.ok(t, "EstimationScaleService_UpdateEstimationScale", rescaling)
	c.fail(t, "EstimationScaleService_UpdateEstimationScale", rescaling, 409, "ESTIMATION_SCALE_CHANGED")
	estimatable, _ := c.ok(t, "ProjectWorkItemService_GetWorkItemSettings", request{token: owner, params: labelledID})
	choosing := request{token: owner, params: labelledID, body: changing(estimatable, `"scaleId":"`+scaleID[1]+`"`)}
	c.ok(t, "ProjectWorkItemService_SelectEstimationScale", choosing)
	c.fail(t, "ProjectWorkItemService_SelectEstimationScale", choosing, 409, "PROJECT_CHANGED")
	c.fail(t, "ProjectWorkItemService_SelectEstimationScale", request{token: owner, params: labelledID}, 400, "VALIDATION_FAILED", "scaleId", "updatedAt")
	c.fail(t, "EstimationScaleService_DeleteEstimationScale", request{token: owner, params: scaleID}, 409, "ESTIMATION_SCALE_IN_USE")
	c.ok(t, "ProgressService_GetProjectProgress", request{token: owner, params: labelledID})
	c.fail(t, "ProgressService_GetProjectProgress", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")

	// Custom fields, and which of them a project and a list have.
	defining := request{token: owner, params: workspaceID, body: `{"key":"environment","name":"Environment","type":"multi_select","config":{"options":[{"name":"Staging","color":"#0091ff"}]}}`}
	defined, _ := c.ok(t, "CustomFieldService_CreateCustomField", defining)
	c.fail(t, "CustomFieldService_CreateCustomField", defining, 409, "CUSTOM_FIELD_KEY_TAKEN")
	c.fail(t, "CustomFieldService_CreateCustomField", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "key", "name", "type")
	c.ok(t, "CustomFieldService_CreateCustomField", request{token: owner, params: workspaceID, body: `{"key":"budget","name":"Budget","type":"currency","config":{"currency":"IDR","decimals":0,"min":"0","max":"10"}}`})
	c.ok(t, "CustomFieldService_ListCustomFields", request{token: owner, params: workspaceID})
	fieldID := []string{workspaceID[0], field(t, defined, "id")}
	c.ok(t, "CustomFieldService_GetCustomField", request{token: owner, params: fieldID})
	redefining := request{token: owner, params: fieldID, body: `{"updatedAt":"` + field(t, defined, "updatedAt") + `","description":"Where it runs"}`}
	c.ok(t, "CustomFieldService_UpdateCustomField", redefining)
	c.fail(t, "CustomFieldService_UpdateCustomField", redefining, 409, "CUSTOM_FIELD_CHANGED")
	option := field(t, defined.(map[string]any)["config"].(map[string]any)["options"].([]any)[0], "id")
	fieldList, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: labelledID, body: `{"name":"Fields"}`})
	for _, place := range []struct {
		read, replace string
		params        []string
	}{
		{"FieldActivationService_GetProjectFields", "FieldActivationService_ReplaceProjectFields", labelledID},
		{"FieldActivationService_GetListFields", "FieldActivationService_ReplaceListFields", []string{workspaceID[0], field(t, fieldList, "id")}},
	} {
		current, _ := c.ok(t, place.read, request{token: owner, params: place.params})
		enabling := request{token: owner, params: place.params, body: `{"revision":"` + field(t, current, "revision") + `","fields":[{"fieldId":"` + fieldID[1] + `","isEnabled":true,"isRequired":true,"defaultValue":["` + option + `"]}]}`}
		enabled, _ := c.ok(t, place.replace, enabling)
		c.fail(t, place.replace, enabling, 409, "FIELD_CONFIGURATION_CHANGED")
		c.fail(t, place.replace, request{token: owner, params: place.params}, 400, "VALIDATION_FAILED", "fields", "revision")
		c.fail(t, "CustomFieldService_DeleteCustomField", request{token: owner, params: fieldID}, 409, "CUSTOM_FIELD_IN_USE")
		c.ok(t, place.replace, request{token: owner, params: place.params, body: `{"revision":"` + field(t, enabled, "revision") + `","fields":[]}`})
	}
	c.ok(t, "CustomFieldService_DeleteCustomField", request{token: owner, params: fieldID})
	c.fail(t, "CustomFieldService_DeleteCustomField", request{token: owner, params: fieldID}, 404, "NOT_FOUND")
	c.ok(t, "CustomFieldService_CreateCustomField", request{token: owner, params: workspaceID, body: `{"key":"qa_engineer","name":"QA engineer","type":"user"}`})

	// Work items.
	working, _ := c.ok(t, "WorkflowService_CreateWorkflow", request{token: owner, params: workspaceID, body: `{"name":"Working","statuses":[` + newStatus("Open", "#3e63dd", order[0]) + "," + newStatus("Reviewed", "#3e63dd", order[0]) + `]}`})
	itemProject, _ := c.ok(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID, body: `{"name":"Items","identifier":"ITEM","workflowId":"` + field(t, working, "id") + `"}`})
	itemProjectID := []string{workspaceID[0], field(t, itemProject, "id")}
	itemLabel, _ := c.ok(t, "ProjectWorkItemService_CreateLabel", request{token: owner, params: itemProjectID, body: `{"name":"Backend","color":"#0091ff"}`})
	itemList, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: itemProjectID, body: `{"name":"Items"}`})
	itemListID := []string{workspaceID[0], field(t, itemList, "id")}
	unfilled, _ := c.ok(t, "FieldActivationService_GetListFields", request{token: owner, params: itemListID})
	itemField, _ := c.ok(t, "CustomFieldService_CreateCustomField", request{token: owner, params: workspaceID, body: `{"key":"stage","name":"Stage","type":"checkbox"}`})
	c.ok(t, "FieldActivationService_ReplaceListFields", request{token: owner, params: itemListID, body: `{"revision":"` + field(t, unfilled, "revision") + `","fields":[{"fieldId":"` + field(t, itemField, "id") + `","isEnabled":true,"isRequired":false}]}`})
	hours, _ := c.ok(t, "EstimationScaleService_CreateEstimationScale", request{token: owner, params: workspaceID, body: `{"name":"Working hours","kind":"HOURS","values":[{"label":"Hour","amount":"1"},{"label":"Day","amount":"8"}]}`})
	hour := field(t, hours.(map[string]any)["values"].([]any)[0], "id")
	c.ok(t, "ProjectWorkItemService_SelectEstimationScale", request{token: owner, params: itemProjectID, body: changing(itemProject, `"scaleId":"`+field(t, hours, "id")+`"`)})
	form, _ := c.ok(t, "WorkItemService_GetWorkItemForm", request{token: owner, params: itemListID})
	members, _ := c.ok(t, "WorkItemService_ListAssignableMembers", request{token: owner, params: itemListID, query: "?query=&page=1&limit=1"})
	assigneeID := field(t, members.(map[string]any)["items"].([]any)[0], "id")
	c.fail(t, "WorkItemService_GetWorkItemForm", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	item, _ := c.ok(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"First","statusId":"` + field(t, form, "statusId") +
		`","typeId":"` + field(t, form, "typeId") + `","priorityId":"` + field(t, form, "priorityId") + `","estimateId":"` + hour + `","description":"Long","labelIds":["` + field(t, itemLabel, "id") + `"],"assignees":["` + assigneeID +
		`"],"primaryAssigneeId":"` + assigneeID + `","startDate":"2026-01-01","dueDate":"2026-01-02","reviewLink":"https://example.test","customFields":{"stage":true}}`})
	c.fail(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "listId", "title")
	c.ok(t, "ProgressService_GetProjectProgress", request{token: owner, params: itemProjectID})
	c.fail(t, "EstimationScaleService_UpdateEstimationScale", request{token: owner, params: []string{workspaceID[0], field(t, hours, "id")}, body: changing(hours, `"values":[{"label":"Hour","amount":"1"}]`)}, 409, "ESTIMATION_VALUE_IN_USE")
	itemID := []string{workspaceID[0], field(t, item, "id")}
	renaming := request{token: owner, params: itemID, body: changing(item, `"title":"Renamed","estimateId":"","description":"","labelIds":[],"assignees":[],"primaryAssigneeId":"","startDate":"","dueDate":"","reviewLink":"","priorityId":"","typeId":"`+field(t, item, "typeId")+`","customFields":{"stage":null},"statusId":"`+field(t, item, "statusId")+`","expectedStatusId":"`+field(t, item, "statusId")+`","confirmed":true`)}
	c.ok(t, "WorkItemService_UpdateWorkItem", renaming)
	c.fail(t, "WorkItemService_UpdateWorkItem", renaming, 409, "WORK_ITEM_CHANGED")
	c.fail(t, "WorkItemService_UpdateWorkItem", request{token: owner, params: itemID, body: changing(item, `"statusId":"`+field(t, item, "statusId")+`","expectedStatusId":"`+unknown+`"`)}, 409, "STATUS_CHANGED")
	several := request{token: owner, params: workspaceID, body: `{"items":[{"id":"` + itemID[1] + `","updatedAt":"` + field(t, item, "updatedAt") + `"}],"changes":{"title":"Renamed again"}}`}
	c.fail(t, "WorkItemService_UpdateWorkItems", several, 409, "WORK_ITEM_EDITS_REFUSED", "items.0")
	renamed, _ := c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: itemID})
	c.ok(t, "WorkItemService_UpdateWorkItems", request{token: owner, params: workspaceID, body: `{"items":[{"id":"` + itemID[1] + `","updatedAt":"` + field(t, renamed, "updatedAt") +
		`","expectedStatusId":"` + field(t, item, "statusId") + `"}],"changes":{"title":"Renamed","typeId":"` + field(t, item, "typeId") + `","priorityId":"","description":"Short","addLabelIds":["` + field(t, itemLabel, "id") +
		`"],"removeLabelIds":[],"addAssigneeIds":["` + assigneeID + `"],"removeAssigneeIds":[],"primaryAssigneeId":"` + assigneeID +
		`","startDate":"2026-01-01","dueDate":"2026-01-03","reviewLink":"","customFields":{"stage":false},"statusId":"` + field(t, item, "statusId") + `","confirmed":true}}`})
	c.fail(t, "WorkItemService_UpdateWorkItems", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "changes", "items")
	c.fail(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"First","customFields":{"stage":"yes"}}`}, 400, "VALIDATION_FAILED", "customFields.stage")
	c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: itemID})
	c.ok(t, "WorkItemService_FindWorkItem", request{token: owner, params: []string{workspaceID[0], "item-1"}})
	c.fail(t, "WorkItemService_FindWorkItem", request{token: owner, params: []string{workspaceID[0], "ITEM-2"}}, 404, "NOT_FOUND")
	c.ok(t, "WorkItemService_ListWorkItems", request{token: owner, params: workspaceID, query: "?projectId=" + itemProjectID[1] + "&listId=" + itemListID[1] + "&query=ren&page=1&limit=1"})
	querying := `{"projectId":"` + itemProjectID[1] + `","query":"ren","archived":false,"filter":{"any":[{"condition":{"field":"assignees","operator":"is_none_of","operands":[{"me":true}]}}]},"sorts":[{"field":"title","descending":true}],"groupBy":"status","group":"` +
		field(t, item, "statusId") + `","timeZone":"Asia/Jakarta","limit":1}`
	c.ok(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: querying})
	c.ok(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: `{"groupBy":"status","groupLimit":1,"fields":["stage"],"itemIds":["` + itemID[1] + `"],"schedule":{"undated":true}}`})
	c.ok(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: `{"schedule":{"from":"2026-01-01","to":"2026-01-31","undated":false}}`})
	c.fail(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: `{"filter":{"all":[{"condition":{"field":"nowhere","operator":"is_empty"}}]},"groupBy":"title"}`}, 400, "VALIDATION_FAILED",
		"filter.all.0.condition.field", "groupBy")
	c.ok(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: `{"myWork":"created"}`})
	c.fail(t, "WorkItemService_QueryWorkItems", request{token: owner, params: workspaceID, body: `{"myWork":"other"}`}, 400, "VALIDATION_FAILED", "myWork")
	c.ok(t, "WorkItemService_GetMyWorkCounts", request{token: owner, params: workspaceID, query: "?timeZone=Asia/Jakarta"})
	c.fail(t, "WorkItemService_GetMyWorkCounts", request{token: owner, params: workspaceID, query: "?timeZone=Asia/Nowhere"}, 400, "VALIDATION_FAILED", "timeZone")
	c.fail(t, "WorkItemService_GetMyWorkCounts", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	entries, _ := c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=1"})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?cursor=" + field(t, entries, "nextCursor")})
	c.ok(t, "ProjectService_GetProject", request{token: owner, params: itemProjectID})

	// Cycles, of which two become active, and the work item in one of them.
	cycles := itemProjectID
	scheduling := request{token: owner, params: cycles, body: `{"name":"January","description":"Ours","ownerId":"` + assigneeID + `","startDate":"2027-01-01","endDate":"2027-01-31"}`}
	january, _ := c.ok(t, "CycleService_CreateCycle", scheduling)
	c.fail(t, "CycleService_CreateCycle", scheduling, 409, "CYCLES_OVERLAP")
	c.fail(t, "CycleService_CreateCycle", request{token: owner, params: cycles}, 400, "VALIDATION_FAILED", "endDate", "name", "startDate")
	cycleSettings, _ := c.ok(t, "CycleService_GetCycleSettings", request{token: owner, params: cycles})
	overlapping := request{token: owner, params: cycles, body: changing(cycleSettings, `"allowsParallelCycles":true`)}
	cycleSettings, _ = c.ok(t, "CycleService_UpdateCycleSettings", overlapping)
	c.fail(t, "CycleService_UpdateCycleSettings", overlapping, 409, "PROJECT_CHANGED")
	c.fail(t, "CycleService_UpdateCycleSettings", request{token: owner, params: cycles}, 400, "VALIDATION_FAILED", "allowsParallelCycles", "updatedAt")
	parallel, _ := c.ok(t, "CycleService_CreateCycle", scheduling)
	c.fail(t, "CycleService_UpdateCycleSettings", request{token: owner, params: cycles, body: changing(cycleSettings, `"allowsParallelCycles":false`)}, 409, "PARALLEL_CYCLES_IN_USE")
	januaryID, parallelID := append(slices.Clone(cycles), field(t, january, "id")), append(slices.Clone(cycles), field(t, parallel, "id"))
	replanning := request{token: owner, params: januaryID, body: changing(january, `"name":"First","description":"","ownerId":"","startDate":"2027-01-02","endDate":"2027-01-30"`)}
	c.ok(t, "CycleService_UpdateCycle", replanning)
	c.fail(t, "CycleService_UpdateCycle", replanning, 409, "CYCLE_CHANGED")
	committing := request{token: owner, params: januaryID, body: `{"itemIds":["` + itemID[1] + `"]}`}
	c.ok(t, "CycleService_AddCycleItems", committing)
	c.fail(t, "CycleService_AddCycleItems", request{token: owner, params: januaryID}, 400, "VALIDATION_FAILED", "itemIds")
	c.ok(t, "CycleService_StartCycle", request{token: owner, params: januaryID})
	c.ok(t, "AnalyticsService_RunAnalytics", request{token: owner, params: workspaceID, body: `{"projectId":"` + januaryID[1] + `","cycleId":"` + januaryID[2] + `","measure":"burndown"}`})
	savedReport, _ := c.ok(t, "AnalyticsService_CreateReport", request{token: owner, params: workspaceID, body: `{"name":"Volume","presentation":"number","query":{"measure":"count","groupBy":"status"}}`})
	c.ok(t, "AnalyticsService_ListReports", request{token: owner, params: workspaceID})
	reportID := append(slices.Clone(workspaceID), field(t, savedReport, "id"))
	c.ok(t, "AnalyticsService_GetReport", request{token: owner, params: reportID})
	dashboard, _ := c.ok(t, "ReportingDashboardService_CreateDashboard", request{token: owner, params: workspaceID, body: `{"name":"Review","scope":"personal","widgets":[{"reportId":"` + reportID[1] + `","width":2}]}`})
	dashboardID := []string{workspaceID[0], field(t, dashboard, "id")}
	c.ok(t, "ReportingDashboardService_ListDashboards", request{token: owner, params: workspaceID})
	c.ok(t, "ReportingDashboardService_GetDashboard", request{token: owner, params: dashboardID})
	c.ok(t, "ReportingDashboardService_ReplaceDashboard", request{token: owner, params: dashboardID, body: `{"name":"Review","scope":"project","projectId":"` + januaryID[1] + `","widgets":[],"revision":1}`})
	c.fail(t, "ReportingDashboardService_ReplaceDashboard", request{token: owner, params: dashboardID, body: `{"name":"Editing","scope":"workspace","widgets":[],"revision":1}`}, 409, "DASHBOARD_CHANGED")
	c.ok(t, "ReportingDashboardService_DeleteDashboard", request{token: owner, params: dashboardID})
	c.fail(t, "FileExportService_CreateReportExport", request{token: owner, params: workspaceID, body: `{"format":"json","reportId":"` + reportID[1] + `"}`}, 400, "VALIDATION_FAILED", "format")
	reportFile, _ := c.ok(t, "FileExportService_CreateReportExport", request{token: owner, params: workspaceID, body: `{"format":"csv","reportId":"` + reportID[1] + `"}`})
	support.Poll(t, generationLimit, "the saved report", func() bool {
		history, _ := c.ok(t, "FileExportService_ListReportExports", request{token: owner, params: workspaceID})
		return field(t, history.([]any)[0], "state") == "ready"
	})
	c.ok(t, "FileExportService_CreateReportDownloadLink", request{token: owner, params: []string{workspaceID[0], field(t, reportFile, "id")}})
	scheduled, _ := c.ok(t, "FileExportService_CreateReportSchedule", request{token: owner, params: workspaceID, body: `{"format":"xlsx","frequency":"daily","timeOfDay":"10:30","reportId":"` + reportID[1] + `"}`})
	c.ok(t, "FileExportService_ListReportSchedules", request{token: owner, params: workspaceID})
	reportScheduleID := []string{workspaceID[0], field(t, scheduled, "id")}
	c.ok(t, "FileExportService_UpdateReportSchedule", request{token: owner, params: reportScheduleID, body: `{"paused":true}`})
	c.ok(t, "FileExportService_DeleteReportSchedule", request{token: owner, params: reportScheduleID})
	c.ok(t, "AnalyticsService_DeleteReport", request{token: owner, params: reportID})
	c.fail(t, "AnalyticsService_RunAnalytics", request{token: owner, params: workspaceID, body: `{"measure":"unknown"}`}, 400, "VALIDATION_FAILED", "measure")
	c.fail(t, "CycleService_StartCycle", request{token: owner, params: januaryID}, 409, "CYCLE_NOT_PLANNED")
	c.fail(t, "CycleService_DeleteCycle", request{token: owner, params: januaryID}, 409, "CYCLE_NOT_PLANNED")
	c.ok(t, "CycleService_StartCycle", request{token: owner, params: parallelID})
	committing.params = parallelID
	c.fail(t, "CycleService_AddCycleItems", committing, 409, "WORK_ITEM_IN_ACTIVE_CYCLE", "cycleId")
	c.ok(t, "CycleService_GetCycle", request{token: owner, params: januaryID})
	c.ok(t, "CycleService_ListCycles", request{token: owner, params: cycles})
	c.ok(t, "CycleService_ListCycleItems", request{token: owner, params: januaryID, query: "?page=1&limit=1"})
	c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: itemID})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=1"})
	withdrawing := request{token: owner, params: append(slices.Clone(januaryID), itemID[1])}
	c.ok(t, "CycleService_RemoveCycleItem", withdrawing)
	c.fail(t, "CycleService_RemoveCycleItem", withdrawing, 404, "NOT_FOUND")
	// Both close, and the work of one goes to the next cycle.
	committing.params = januaryID
	c.ok(t, "CycleService_AddCycleItems", committing)
	c.fail(t, "CycleService_ListCycleResults", request{token: owner, params: januaryID}, 409, "CYCLE_NOT_CLOSED")
	c.ok(t, "CycleService_GetCycleReport", request{token: owner, params: januaryID})
	upcoming, _ := c.ok(t, "CycleService_CreateCycle", request{token: owner, params: cycles, body: `{"name":"February","startDate":"2027-02-01","endDate":"2027-02-28"}`})
	carrying := request{token: owner, params: januaryID, body: `{"destinationId":"` + field(t, upcoming, "id") + `"}`}
	c.fail(t, "CycleService_TransferCycle", carrying, 409, "CYCLE_NOT_CLOSED")
	c.fail(t, "CycleService_CloseCycle", request{token: owner, params: append(slices.Clone(cycles), field(t, upcoming, "id"))}, 409, "CYCLE_NOT_ACTIVE")
	c.ok(t, "CycleService_CloseCycle", request{token: owner, params: januaryID})
	c.fail(t, "CycleService_TransferCycle", request{token: owner, params: januaryID}, 400, "VALIDATION_FAILED", "destinationId")
	c.ok(t, "CycleService_TransferCycle", carrying)
	c.fail(t, "CycleService_TransferCycle", request{token: owner, params: januaryID, body: `{"destinationId":"` + parallelID[2] + `"}`}, 409, "CYCLE_ALREADY_TRANSFERRED")
	c.ok(t, "CycleService_CloseCycle", carrying)
	c.ok(t, "CycleService_GetCycle", request{token: owner, params: januaryID})
	c.ok(t, "CycleService_GetCycleReport", request{token: owner, params: januaryID})
	c.ok(t, "CycleService_ListCycleResults", request{token: owner, params: januaryID, query: "?page=1&limit=1"})
	unwanted, _ := c.ok(t, "CycleService_CreateCycle", scheduling)
	unwantedID := request{token: owner, params: append(slices.Clone(cycles), field(t, unwanted, "id"))}
	c.ok(t, "CycleService_DeleteCycle", unwantedID)
	c.fail(t, "CycleService_GetCycle", unwantedID, 404, "NOT_FOUND")

	// A module with everything that it can have, and the work item in it.
	described := `"description":"Ours","leadId":"` + assigneeID + `","memberIds":["` + assigneeID + `"],"status":"IN_PROGRESS","startDate":"2027-01-01","dueDate":"2027-01-31","links":[{"title":"Brief","url":"https://example.test"}]`
	payments, _ := c.ok(t, "ModuleService_CreateModule", request{token: owner, params: cycles, body: `{"name":"Payments",` + described + `}`})
	c.fail(t, "ModuleService_CreateModule", request{token: owner, params: cycles}, 400, "VALIDATION_FAILED", "name")
	paymentsID := append(slices.Clone(cycles), field(t, payments, "id"))
	revising := request{token: owner, params: paymentsID, body: changing(payments, `"name":"Billing",`+described)}
	payments, _ = c.ok(t, "ModuleService_UpdateModule", revising)
	c.fail(t, "ModuleService_UpdateModule", revising, 409, "MODULE_CHANGED")
	c.fail(t, "ModuleService_AddModuleItems", request{token: owner, params: paymentsID}, 400, "VALIDATION_FAILED", "itemIds")
	c.ok(t, "ModuleService_AddModuleItems", request{token: owner, params: paymentsID, body: `{"itemIds":["` + itemID[1] + `"]}`})
	c.ok(t, "ModuleService_ListModules", request{token: owner, params: cycles})
	c.ok(t, "ModuleService_ListModuleItems", request{token: owner, params: paymentsID, query: "?page=1&limit=1"})
	c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: itemID})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=1"})
	settingAside := request{token: owner, params: paymentsID, body: `{"updatedAt":"` + field(t, payments, "updatedAt") + `"}`}
	c.ok(t, "ModuleService_ArchiveModule", settingAside)
	c.fail(t, "ModuleService_ArchiveModule", settingAside, 409, "MODULE_ARCHIVED")
	c.fail(t, "ModuleService_UnarchiveModule", settingAside, 409, "MODULE_CHANGED")
	c.fail(t, "ModuleService_ArchiveModule", request{token: owner, params: paymentsID, body: "{}"}, 400, "VALIDATION_FAILED", "updatedAt")
	c.ok(t, "ModuleService_ListModules", request{token: owner, params: cycles, query: "?archived=true"})
	payments, _ = c.ok(t, "ModuleService_GetModule", request{token: owner, params: paymentsID})
	c.ok(t, "ModuleService_UnarchiveModule", request{token: owner, params: paymentsID, body: `{"updatedAt":"` + field(t, payments, "updatedAt") + `"}`})
	ungrouping := request{token: owner, params: append(slices.Clone(paymentsID), itemID[1])}
	c.ok(t, "ModuleService_RemoveModuleItem", ungrouping)
	c.fail(t, "ModuleService_RemoveModuleItem", ungrouping, 404, "NOT_FOUND")
	c.ok(t, "ModuleService_DeleteModule", request{token: owner, params: paymentsID})
	c.fail(t, "ModuleService_GetModule", request{token: owner, params: paymentsID}, 404, "NOT_FOUND")

	// Forms and requests, with a file and an answer of every shape.
	questioning := `"description":"Tell us","attachments":"required","questions":[{"type":"select","label":"Which","help":"One","isRequired":true,"config":{"options":[{"name":"High","color":"#ff0000"}]}},{"type":"number","label":"Count","config":{"decimals":1,"min":"0","max":"9"},"defaultValue":"1"},{"fieldId":"` + field(t, itemField, "id") + `","label":"Staged","defaultValue":true}]`
	bugs, _ := c.ok(t, "IntakeFormService_CreateIntakeForm", request{token: owner, params: cycles, body: `{"name":"Bugs","listId":"` + itemListID[1] + `",` + questioning + `}`})
	c.fail(t, "IntakeFormService_CreateIntakeForm", request{token: owner, params: cycles}, 400, "VALIDATION_FAILED", "listId", "name")
	bugsID := append(slices.Clone(cycles), field(t, bugs, "id"))
	redesigning := request{token: owner, params: bugsID, body: changing(bugs, `"name":"Defects","listId":"`+itemListID[1]+`",`+questioning)}
	bugs, _ = c.ok(t, "IntakeFormService_UpdateIntakeForm", redesigning)
	c.fail(t, "IntakeFormService_UpdateIntakeForm", redesigning, 409, "INTAKE_FORM_CHANGED")
	c.ok(t, "IntakeFormService_ListIntakeForms", request{token: owner, params: cycles})
	which := bugs.(map[string]any)["questions"].([]any)[0]
	answer := `"` + field(t, which, "id") + `":"` + field(t, which.(map[string]any)["config"].(map[string]any)["options"].([]any)[0], "id") + `"`
	reporting := func(rest string) request {
		return request{token: owner, params: bugsID, body: `{"requestKey":"` + uuid.NewString() + `","title":"Broken","answers":{` + answer + `}` + rest + `}`}
	}
	c.fail(t, "IntakeRequestService_CreateIntakeRequest", request{token: owner, params: bugsID}, 400, "VALIDATION_FAILED", "requestKey", "title")
	c.fail(t, "IntakeRequestService_CreateIntakeRequest", reporting(""), 409, "INTAKE_ATTACHMENT_REQUIRED")
	reported, _ := c.ok(t, "IntakeRequestService_CreateIntakeRequest", reporting(`,"withAttachments":true`))
	reportedID := []string{workspaceID[0], field(t, reported, "id")}
	c.fail(t, "IntakeRequestService_SubmitIntakeRequest", request{token: owner, params: reportedID}, 409, "INTAKE_ATTACHMENT_REQUIRED")
	sending := request{token: owner, params: reportedID, body: attachmentBody("trace.txt", "text/plain", 5)}
	c.fail(t, "IntakeAttachmentService_CreateIntakeAttachment", request{token: owner, params: reportedID}, 400, "VALIDATION_FAILED", "contentType", "name", "sizeBytes")
	taken, _ = c.ok(t, "IntakeAttachmentService_CreateIntakeAttachment", sending)
	c.ok(t, "IntakeAttachmentService_CancelIntakeUpload", request{token: owner, params: append(slices.Clone(reportedID), field(t, taken, "id"))})
	taken, _ = c.ok(t, "IntakeAttachmentService_CreateIntakeAttachment", sending)
	traceID := request{token: owner, params: append(slices.Clone(reportedID), field(t, taken, "id"))}
	c.fail(t, "IntakeAttachmentService_ConfirmIntakeAttachment", traceID, 409, "ATTACHMENT_NOT_UPLOADED")
	c.ok(t, "IntakeAttachmentService_RenewIntakeUploadLink", traceID)
	(upload{URL: field(t, taken, "url"), Headers: map[string]string{"Content-Type": "text/plain"}}).send(t, "hello")
	c.ok(t, "IntakeAttachmentService_ConfirmIntakeAttachment", traceID)
	c.ok(t, "IntakeAttachmentService_CreateIntakeDownloadLink", traceID)
	c.ok(t, "IntakeAttachmentService_ListIntakeAttachments", request{token: owner, params: reportedID})
	c.ok(t, "IntakeRequestService_SubmitIntakeRequest", request{token: owner, params: reportedID})
	c.ok(t, "IntakeRequestService_GetIntakeRequest", request{token: owner, params: reportedID})
	c.fail(t, "IntakeRequestService_GetIntakeRequest", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?mine=true&page=1&limit=1&formId=" + bugsID[2]})
	c.ok(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?statuses=submitted&statuses=accepted"})
	c.ok(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?unsubmitted=true"})
	c.fail(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?statuses=closed"}, 400, "VALIDATION_FAILED", "statuses")
	c.reviewIntake(t, owner, workspaceID[0], reportedID)
	c.ok(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?query=broken"})
	c.fail(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: cycles, query: "?limit=101"}, 400, "VALIDATION_FAILED", "limit")
	closing := request{token: owner, params: bugsID, body: `{"updatedAt":"` + field(t, bugs, "updatedAt") + `"}`}
	c.ok(t, "IntakeFormService_ArchiveIntakeForm", closing)
	c.fail(t, "IntakeFormService_ArchiveIntakeForm", closing, 409, "INTAKE_FORM_ARCHIVED")
	c.fail(t, "IntakeRequestService_CreateIntakeRequest", reporting(`,"withAttachments":true`), 409, "INTAKE_FORM_ARCHIVED")
	c.ok(t, "IntakeFormService_ListIntakeForms", request{token: owner, params: cycles, query: "?archived=true"})
	bugs, _ = c.ok(t, "IntakeFormService_GetIntakeForm", request{token: owner, params: bugsID})
	c.ok(t, "IntakeFormService_UnarchiveIntakeForm", request{token: owner, params: bugsID, body: `{"updatedAt":"` + field(t, bugs, "updatedAt") + `"}`})
	c.publishIntake(t, admin, owner, bugsID, answer)

	// Drafts and templates, with every value that they can hold.
	saved := `{"title":"Saved","statusId":"` + field(t, form, "statusId") + `","typeId":"` + field(t, form, "typeId") + `","priorityId":"` + field(t, form, "priorityId") + `","estimateId":"` + hour + `","description":"Long","labelIds":["` +
		field(t, itemLabel, "id") + `"],"assignees":["` + assigneeID + `"],"primaryAssigneeId":"` + assigneeID + `","startDate":"2026-01-01","dueDate":"2026-01-02","reviewLink":"https://example.test","customFields":{"stage":true}`
	template, _ := c.ok(t, "WorkItemTemplateService_CreateWorkItemTemplate", request{token: owner, params: workspaceID, body: `{"projectId":"` + itemProjectID[1] + `","name":"Report","description":"Ours","values":` + saved + `}}`})
	c.fail(t, "WorkItemTemplateService_CreateWorkItemTemplate", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "name")
	c.fail(t, "WorkItemTemplateService_CreateWorkItemTemplate", request{token: owner, params: workspaceID, body: `{"name":"Report","values":{"customFields":{"stage":"yes"}}}`}, 400, "VALIDATION_FAILED", "values.customFields.stage")
	templateID := []string{workspaceID[0], field(t, template, "id")}
	c.ok(t, "WorkItemTemplateService_ListWorkItemTemplates", request{token: owner, params: workspaceID, query: "?listId=" + itemListID[1]})
	c.fail(t, "WorkItemTemplateService_ListWorkItemTemplates", request{token: owner, params: workspaceID, query: "?listId=" + unknown}, 404, "NOT_FOUND")
	draft, _ := c.ok(t, "WorkItemDraftService_CreateWorkItemDraft", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","templateId":"` + templateID[1] + `","values":` + saved + `,"parentId":"` + itemID[1] + `"}}`})
	c.fail(t, "WorkItemDraftService_CreateWorkItemDraft", request{token: owner, params: workspaceID, body: `{"listId":"here"}`}, 400, "VALIDATION_FAILED", "listId")
	draftID := []string{workspaceID[0], field(t, draft, "id")}
	c.ok(t, "WorkItemDraftService_ListWorkItemDrafts", request{token: owner, params: workspaceID})
	c.ok(t, "WorkItemDraftService_GetWorkItemDraft", request{token: owner, params: draftID})
	c.ok(t, "WorkItemService_GetWorkItemForm", request{token: owner, params: itemListID, query: "?draftId=" + draftID[1] + "&templateId=" + templateID[1]})
	redrafting := request{token: owner, params: draftID, body: changing(draft, `"listId":"","templateId":"","values":{"statusId":"`+unknown+`","customFields":{"missing":null}}`)}
	c.ok(t, "WorkItemDraftService_UpdateWorkItemDraft", redrafting)
	c.fail(t, "WorkItemDraftService_UpdateWorkItemDraft", redrafting, 409, "WORK_ITEM_DRAFT_CHANGED")
	c.ok(t, "WorkItemService_GetWorkItemForm", request{token: owner, params: itemListID, query: "?draftId=" + draftID[1]})
	c.fail(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"Used","draftId":"` + unknown + `"}`}, 409, "WORK_ITEM_DRAFT_USED")
	c.ok(t, "WorkItemDraftService_DeleteWorkItemDraft", request{token: owner, params: draftID})
	c.fail(t, "WorkItemDraftService_DeleteWorkItemDraft", request{token: owner, params: draftID}, 404, "NOT_FOUND")
	c.fail(t, "WorkItemDraftService_GetWorkItemDraft", request{token: owner, params: draftID}, 404, "NOT_FOUND")
	retemplating := request{token: owner, params: templateID, body: changing(template, `"name":"Bug","description":"","values":{"title":"Bug"}`)}
	c.ok(t, "WorkItemTemplateService_UpdateWorkItemTemplate", retemplating)
	c.fail(t, "WorkItemTemplateService_UpdateWorkItemTemplate", retemplating, 409, "WORK_ITEM_TEMPLATE_CHANGED")
	c.ok(t, "WorkItemTemplateService_DeleteWorkItemTemplate", request{token: owner, params: templateID})
	c.fail(t, "WorkItemTemplateService_DeleteWorkItemTemplate", request{token: owner, params: templateID}, 404, "NOT_FOUND")

	// A schedule with every member, and one without the optional ones.
	calendar := `"listId":"` + itemListID[1] + `","recurrence":{"pattern":"custom","interval":2,"unit":"week","weekdays":["monday"]},"timeZone":"Europe/Berlin","startDate":"2040-01-01","endDate":"2040-12-31","timeOfDay":"09:30"`
	c.ok(t, "RecurringWorkItemService_PreviewRecurringWorkItem", request{token: owner, params: workspaceID, body: `{` + calendar + `,"values":` + saved + `}}`})
	c.fail(t, "RecurringWorkItemService_PreviewRecurringWorkItem", request{token: owner, params: workspaceID, body: `{` + strings.Replace(calendar, "custom", "daily", 1) + `}`}, 400, "VALIDATION_FAILED",
		"recurrence.interval", "recurrence.unit", "recurrence.weekdays")
	schedule, _ := c.ok(t, "RecurringWorkItemService_CreateRecurringWorkItem", request{token: owner, params: workspaceID, body: `{` + calendar + `,"name":"Report","values":` + saved + `}}`})
	c.ok(t, "RecurringWorkItemService_CreateRecurringWorkItem", request{token: owner, params: workspaceID,
		body: `{"listId":"` + itemListID[1] + `","name":"Quarter","recurrence":{"pattern":"quarterly","quarterMonth":1,"day":31},"timeZone":"UTC","startDate":"2040-01-01","timeOfDay":"00:00","values":{"title":"Report"}}`})
	c.fail(t, "RecurringWorkItemService_CreateRecurringWorkItem", request{token: owner, params: workspaceID, body: `{` + calendar + `,"name":"Report","values":{"customFields":{"stage":"yes"}}}`}, 400, "VALIDATION_FAILED",
		"values.customFields.stage", "values.title")
	scheduleID := []string{workspaceID[0], field(t, schedule, "id")}
	c.ok(t, "RecurringWorkItemService_ListRecurringWorkItems", request{token: owner, params: workspaceID, query: "?listId=" + itemListID[1]})
	c.fail(t, "RecurringWorkItemService_ListRecurringWorkItems", request{token: owner, params: workspaceID, query: "?listId=" + unknown}, 404, "NOT_FOUND")
	rescheduling := request{token: owner, params: scheduleID, body: changing(schedule, `"name":"Late report","recurrence":{"pattern":"monthly","day":1},"timeZone":"UTC","startDate":"2041-01-01","endDate":"","timeOfDay":"10:00","values":{"title":"Report"}`)}
	schedule, _ = c.ok(t, "RecurringWorkItemService_UpdateRecurringWorkItem", rescheduling)
	c.fail(t, "RecurringWorkItemService_UpdateRecurringWorkItem", rescheduling, 409, "RECURRING_WORK_ITEM_CHANGED")
	seenSchedule := func() request {
		return request{token: owner, params: scheduleID, body: `{"updatedAt":"` + field(t, schedule, "updatedAt") + `"}`}
	}
	schedule, _ = c.ok(t, "RecurringWorkItemService_PauseRecurringWorkItem", seenSchedule())
	c.fail(t, "RecurringWorkItemService_PauseRecurringWorkItem", request{token: owner, params: scheduleID}, 400, "VALIDATION_FAILED", "updatedAt")
	schedule, _ = c.ok(t, "RecurringWorkItemService_ResumeRecurringWorkItem", seenSchedule())
	c.fail(t, "RecurringWorkItemService_ResumeRecurringWorkItem", request{token: owner, params: scheduleID, body: `{"updatedAt":"2026-01-01T00:00:00Z"}`}, 409, "RECURRING_WORK_ITEM_CHANGED")
	c.ok(t, "RecurringWorkItemService_GetRecurringWorkItem", request{token: owner, params: scheduleID})
	// One date brings a work item. Another one fails on a label that is gone.
	cfg, err := conf.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := support.OpenState(t, cfg)
	job := uuid.NewString()
	state.QueueJob(t, job)
	c.ok(t, "SystemService_ListAuditEvents", request{token: admin})
	c.fail(t, "SystemService_ListAuditEvents", request{token: owner}, 403, "AUTH_FORBIDDEN")
	c.ok(t, "SystemService_GetSystemHealth", request{token: admin})
	c.fail(t, "SystemService_GetSystemHealth", request{token: owner}, 403, "AUTH_FORBIDDEN")
	c.ok(t, "JobService_ListJobs", request{token: admin, query: "?state=pending"})
	cancelJob := request{token: admin, params: []string{job}, body: `{"action":"cancel"}`}
	c.ok(t, "JobService_ChangeJob", cancelJob)
	c.fail(t, "JobService_ChangeJob", cancelJob, 409, "JOB_CHANGED")
	occurring := func(scheduleID []string) any {
		t.Helper()
		state.MakeOccurrenceDue(t, scheduleID[1])
		var found []any
		support.Poll(t, 30*time.Second, "an occurrence", func() bool {
			page, _ := c.ok(t, "RecurringWorkItemService_ListRecurringWorkItemOccurrences", request{token: owner, params: scheduleID, query: "?limit=1"})
			found = page.(map[string]any)["items"].([]any)
			return len(found) == 1
		})
		return found[0]
	}
	occurred := occurring(scheduleID)
	c.ok(t, "RecurringWorkItemService_RetryRecurringWorkItemOccurrence", request{token: owner, params: append(slices.Clone(scheduleID), field(t, occurred, "id"))})
	c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: []string{workspaceID[0], field(t, occurred.(map[string]any)["item"], "id")}})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: []string{workspaceID[0], field(t, occurred.(map[string]any)["item"], "id")}})
	c.fail(t, "RecurringWorkItemService_ListRecurringWorkItemOccurrences", request{token: owner, params: scheduleID, query: "?cursor=other"}, 400, "VALIDATION_FAILED", "cursor")
	c.fail(t, "RecurringWorkItemService_RetryRecurringWorkItemOccurrence", request{token: owner, params: append(slices.Clone(scheduleID), unknown)}, 404, "NOT_FOUND")
	passing, _ := c.ok(t, "ProjectWorkItemService_CreateLabel", request{token: owner, params: itemProjectID, body: `{"name":"Passing","color":"#0091ff"}`})
	failing, _ := c.ok(t, "RecurringWorkItemService_CreateRecurringWorkItem", request{token: owner, params: workspaceID, body: `{` + calendar + `,"name":"Failing","values":{"title":"Report","labelIds":["` + field(t, passing, "id") + `"]}}`})
	c.ok(t, "ProjectWorkItemService_DeleteLabel", request{token: owner, params: append(slices.Clone(itemProjectID), field(t, passing, "id"))})
	failingID := []string{workspaceID[0], field(t, failing, "id")}
	failed := append(slices.Clone(failingID), field(t, occurring(failingID), "id"))
	c.ok(t, "RecurringWorkItemService_RetryRecurringWorkItemOccurrence", request{token: owner, params: failed})
	failing, _ = c.ok(t, "RecurringWorkItemService_GetRecurringWorkItem", request{token: owner, params: failingID})
	c.ok(t, "RecurringWorkItemService_PauseRecurringWorkItem", request{token: owner, params: failingID, body: `{"updatedAt":"` + field(t, failing, "updatedAt") + `"}`})
	c.fail(t, "RecurringWorkItemService_RetryRecurringWorkItemOccurrence", request{token: owner, params: failed}, 409, "RECURRING_WORK_ITEM_PAUSED")
	c.ok(t, "RecurringWorkItemService_DeleteRecurringWorkItem", request{token: owner, params: scheduleID})
	c.fail(t, "RecurringWorkItemService_DeleteRecurringWorkItem", request{token: owner, params: scheduleID}, 404, "NOT_FOUND")
	c.fail(t, "RecurringWorkItemService_GetRecurringWorkItem", request{token: owner, params: scheduleID}, 404, "NOT_FOUND")

	// What relationships can mean.
	naming := request{token: owner, params: workspaceID, body: `{"name":"Tests","inverseName":"Tested by","isDirectional":true}`}
	kind, _ := c.ok(t, "RelationshipKindService_CreateRelationshipKind", naming)
	c.fail(t, "RelationshipKindService_CreateRelationshipKind", naming, 409, "RELATIONSHIP_KIND_NAME_TAKEN")
	c.fail(t, "RelationshipKindService_CreateRelationshipKind", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "name")
	kindID := []string{workspaceID[0], field(t, kind, "id")}
	renamingKind := request{token: owner, params: kindID, body: changing(kind, `"name":"Checks","inverseName":"Checked by"`)}
	c.ok(t, "RelationshipKindService_UpdateRelationshipKind", renamingKind)
	c.fail(t, "RelationshipKindService_UpdateRelationshipKind", renamingKind, 409, "RELATIONSHIP_KIND_CHANGED")
	c.ok(t, "RelationshipKindService_ListRelationshipKinds", request{token: owner, params: workspaceID})

	// Saved views, with everything that they can hold.
	viewing := func(place string) string {
		return `{` + place + `"name":"Mine","visibility":"shared","layout":"board","definition":{"query":"s","archived":false,"filter":{"all":[{"condition":{"field":"assignees","operator":"is_any_of","operands":[{"me":true},{"text":"` + assigneeID + `"}]}},
			{"any":[{"condition":{"field":"due_date","operator":"equals","operands":[{"relativeDate":{"unit":"week","offset":1}}]}},{"condition":{"field":"stage","operator":"equals","operands":[{"boolean":true}]}}]}]},
			"sorts":[{"field":"priority","descending":true}],"groupBy":"status","properties":["title","stage"],"options":{"spreadsheet":{"columnWidths":{"title":300}},"calendar":{"scale":"week"},
			"gantt":{"scale":"day","links":[{"kindId":"` + kindID[1] + `","first":"outward"}]},"timeline":{"scale":"quarter"}}}}`
	}
	view, _ := c.ok(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: viewing(`"listId":"` + itemListID[1] + `",`)})
	c.ok(t, "SearchService_SearchWorkspace", request{token: owner, params: workspaceID, body: `{"query":"Mine"}`})
	c.fail(t, "SearchService_SearchWorkspace", request{token: owner, params: workspaceID, body: `{"query":"` + strings.Repeat("x", 201) + `"}`}, 400, "VALIDATION_FAILED", "query")
	c.fail(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: viewing(`"listId":"` + itemListID[1] + `","projectId":"` + itemProjectID[1] + `",`)}, 400, "VALIDATION_FAILED", "folderId", "listId", "projectId")
	const selection = `{"name":"Late","layout":"calendar","inMyWork":true,"definition":{"myWork":"overdue"}}`
	c.ok(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: selection})
	c.fail(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: strings.Replace(selection, `"inMyWork"`, `"visibility":"shared","inMyWork"`, 1)}, 400, "VALIDATION_FAILED", "visibility")
	c.fail(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: viewing(`"listId":"` + itemListID[1] + `","inMyWork":true,`)}, 400, "VALIDATION_FAILED", "inMyWork")
	c.ok(t, "SavedViewService_ListSavedViews", request{token: owner, params: workspaceID, query: "?inMyWork=true"})
	viewID := []string{workspaceID[0], field(t, view, "id")}
	c.ok(t, "SavedViewService_ListSavedViews", request{token: owner, params: workspaceID, query: "?listId=" + itemListID[1]})
	c.fail(t, "SavedViewService_ListSavedViews", request{token: owner, params: workspaceID, query: "?listId=" + unknown}, 404, "NOT_FOUND")
	c.ok(t, "SavedViewService_GetSavedView", request{token: owner, params: viewID})
	c.ok(t, "SavedViewService_DuplicateSavedView", request{token: owner, params: viewID, body: `{"name":"Copy"}`})
	c.ok(t, "SavedViewService_ReplaceSavedViewOrder", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","ids":["` + viewID[1] + `"]}`})
	c.fail(t, "SavedViewService_PublishSavedView", request{token: owner, params: viewID}, 409, "SAVED_VIEW_NOT_PUBLISHABLE")
	board, _ := c.ok(t, "SavedViewService_CreateSavedView", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","name":"Board","visibility":"shared","layout":"board","definition":{"options":{"calendar":{"scale":"week"}}}}`})
	boardID := request{token: owner, params: []string{workspaceID[0], field(t, board, "id")}}
	c.fail(t, "SavedViewService_PublishSavedView", boardID, 409, "PUBLIC_SHARING_DISABLED")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":true}`})
	published, _ := c.ok(t, "SavedViewService_PublishSavedView", boardID)
	viewToken := `{"token":"` + field(t, published.(map[string]any)["publication"], "token") + `"`
	c.ok(t, "PublicViewService_ReadPublicView", request{body: viewToken + "}"})
	c.fail(t, "PublicViewService_ReadPublicView", request{body: viewToken + `,"group":"x","cursor":"x"}`}, 404, "NOT_FOUND")
	c.fail(t, "PublicViewService_ReadPublicView", request{}, 404, "NOT_FOUND")
	c.ok(t, "SavedViewService_WithdrawSavedView", boardID)
	c.ok(t, "SavedViewService_ListSavedViewPublications", boardID)
	c.fail(t, "SavedViewService_ListSavedViewPublications", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":false}`})
	reshaping := request{token: owner, params: viewID, body: changing(view, `"name":"Ours","visibility":"personal","layout":"list","definition":{}`)}
	c.ok(t, "SavedViewService_UpdateSavedView", reshaping)
	c.fail(t, "SavedViewService_UpdateSavedView", reshaping, 409, "SAVED_VIEW_CHANGED")
	c.ok(t, "SavedViewService_DeleteSavedView", request{token: owner, params: viewID})
	c.fail(t, "SavedViewService_DeleteSavedView", request{token: owner, params: viewID}, 404, "NOT_FOUND")
	c.fail(t, "SavedViewService_DuplicateSavedView", request{token: owner, params: viewID}, 404, "NOT_FOUND")
	c.fail(t, "SavedViewService_GetSavedView", request{token: owner, params: viewID}, 404, "NOT_FOUND")

	// Automation rules, with every kind of trigger and action.
	const automationGrants = `"grants":[{"permission":"work_item.view","condition":"ALL","target":""},{"permission":"work_item.view_field","condition":"ALL","target":""},{"permission":"work_item.edit_field","condition":"ALL","target":""},{"permission":"comment.create","condition":"ALL","target":""}]`
	automating := func(place, trigger string) string {
		return `{` + place + `"name":"Handoff","enabled":true,"definition":{"trigger":` + trigger + `,"filter":{"any":[{"condition":{"field":"title","operator":"contains","operands":[{"text":"s"}]}}]},"timeZone":"Asia/Jakarta",
			"actions":[{"kind":"assign","userIds":["` + assigneeID + `"]},{"kind":"comment","text":"Ready"},{"kind":"notify","userIds":["` + assigneeID + `"]},{"kind":"set_due_date","days":1}]},` + automationGrants + `,"exclusions":[{"listId":"` + itemListID[1] + `"}]}`
	}
	handoff, _ := c.ok(t, "AutomationService_CreateAutomationRule", request{token: owner, params: workspaceID, body: automating("", `{"kind":"field.changed","field":"priority"}`)})
	c.fail(t, "AutomationService_CreateAutomationRule", request{token: owner, params: workspaceID, body: automating(`"listId":"`+itemListID[1]+`",`, `{"kind":"status.entered","fromStatusId":"`+assigneeID+`","toStatusId":"`+unknown+`"}`)},
		400, "VALIDATION_FAILED", "definition.trigger.fromStatusId", "definition.trigger.toStatusId", "exclusions.0")
	handoffID := []string{workspaceID[0], field(t, handoff, "id")}
	c.ok(t, "AutomationService_ListAutomationRules", request{token: owner, params: workspaceID, query: "?listId=" + itemListID[1]})
	c.fail(t, "AutomationService_ListAutomationRules", request{token: owner, params: workspaceID, query: "?listId=" + unknown}, 404, "NOT_FOUND")
	c.ok(t, "AutomationService_GetAutomationRule", request{token: owner, params: handoffID})
	incoming, _ := c.ok(t, "AutomationService_CreateAutomationRule", request{token: owner, params: workspaceID, body: `{"name":"Receive","enabled":true,"definition":{"trigger":{"kind":"webhook.received"},"actions":[{"kind":"comment","text":"Received"}]},` + automationGrants + `}`})
	incomingID := []string{workspaceID[0], field(t, incoming, "id")}
	issued, _ := c.ok(t, "AutomationService_IssueIncomingWebhook", request{token: owner, params: incomingID, body: `{"itemId":"` + itemID[1] + `"}`})
	c.ok(t, "AutomationService_ReceiveIncomingWebhook", request{token: field(t, issued, "secret"), params: incomingID, body: `{"eventId":"2ef19b09-7133-4213-a391-11241b865a91"}`})
	c.ok(t, "AutomationService_RevokeIncomingWebhook", request{token: owner, params: incomingID})
	c.ok(t, "AutomationService_DeleteAutomationRule", request{token: owner, params: incomingID})
	c.ok(t, "AutomationService_ListAutomationMatches", request{token: owner, params: handoffID, query: "?limit=5"})
	c.fail(t, "AutomationService_ListAutomationMatches", request{token: owner, params: handoffID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.ok(t, "AutomationService_PreviewAutomationRule", request{token: owner, params: workspaceID, body: `{"projectId":"` + itemProjectID[1] + `","timeZone":"UTC","limit":5,"exclusions":[],"filter":{"condition":{"field":"title","operator":"contains","operands":[{"text":"s"}]}},` + automationGrants + `}`})
	c.fail(t, "AutomationService_PreviewAutomationRule", request{token: owner, params: workspaceID, body: `{"grants":[]}`}, 400, "VALIDATION_FAILED", "grants")
	c.ok(t, "AutomationService_PreviewAutomationEvent", request{token: owner, params: itemID, body: `{"event":{"kind":"work_item.created"}}`})
	c.fail(t, "AutomationService_PreviewAutomationEvent", request{token: owner, params: itemID, body: `{"event":{"kind":"status.entered"}}`}, 400, "VALIDATION_FAILED", "event")
	c.ok(t, "AutomationService_IncludeInAutomationRule", request{token: owner, params: handoffID, query: "?listId=" + itemListID[1]})
	handoff, _ = c.ok(t, "AutomationService_ExcludeFromAutomationRule", request{token: owner, params: handoffID, body: `{"listId":"` + itemListID[1] + `"}`})
	c.fail(t, "AutomationService_ExcludeFromAutomationRule", request{token: owner, params: handoffID, body: `{}`}, 400, "VALIDATION_FAILED", "folderId", "listId", "projectId")
	revisingRule := request{token: owner, params: handoffID, body: changing(handoff, `"name":"Off","enabled":false,`+automationGrants)}
	c.ok(t, "AutomationService_UpdateAutomationRule", revisingRule)
	c.fail(t, "AutomationService_UpdateAutomationRule", revisingRule, 409, "AUTOMATION_RULE_CHANGED")
	retitling, _ := c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: itemID})
	greeting, _ := c.ok(t, "AutomationService_CreateAutomationRule", request{token: owner, params: workspaceID, body: `{"name":"Greeting","definition":{"trigger":{"kind":"field.changed","field":"description"},"actions":[{"kind":"comment","text":"Hello"}]},` + automationGrants + `}`})
	greetingID := []string{workspaceID[0], field(t, greeting, "id")}
	for _, description := range []string{"Longer", "Longest"} {
		retitling, _ = c.ok(t, "WorkItemService_UpdateWorkItem", request{token: owner, params: itemID, body: changing(retitling, `"description":"`+description+`"`)})
	}
	greeted, _ := c.ok(t, "AutomationService_ListAutomationRuleRuns", request{token: owner, params: greetingID, query: "?limit=1"})
	c.ok(t, "AutomationService_ListAutomationRuleRuns", request{token: owner, params: greetingID, query: "?cursor=" + field(t, greeted, "nextCursor")})
	c.fail(t, "AutomationService_ListAutomationRuleRuns", request{token: owner, params: greetingID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.fail(t, "AutomationService_ListAutomationRuleRuns", request{token: owner, params: greetingID, query: "?cursor=" + unknown}, 400, "VALIDATION_FAILED", "cursor")
	c.ok(t, "AutomationService_ListWorkItemAutomationRuns", request{token: owner, params: itemID, query: "?limit=1"})
	c.fail(t, "AutomationService_ListWorkItemAutomationRuns", request{token: owner, params: itemID, query: "?cursor=" + unknown}, 400, "VALIDATION_FAILED", "cursor")
	c.ok(t, "AutomationService_GetAutomationRun", request{token: owner, params: []string{workspaceID[0], field(t, greeted, "nextCursor")}})
	c.fail(t, "AutomationService_GetAutomationRun", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	c.ok(t, "AutomationService_DeleteAutomationRule", request{token: owner, params: greetingID})
	c.ok(t, "AutomationService_DeleteAutomationRule", request{token: owner, params: handoffID})
	c.fail(t, "AutomationService_DeleteAutomationRule", request{token: owner, params: handoffID}, 404, "NOT_FOUND")
	c.fail(t, "AutomationService_IncludeInAutomationRule", request{token: owner, params: handoffID, query: "?listId=" + itemListID[1]}, 404, "NOT_FOUND")
	c.fail(t, "AutomationService_GetAutomationRule", request{token: owner, params: handoffID}, 404, "NOT_FOUND")

	// Relationships between them.
	linkable, _ := c.ok(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"Second"}`})
	linkingItems := request{token: owner, params: itemID, body: linking(kindID[1], "inward", field(t, linkable, "id"))}
	linked, _ := c.ok(t, "RelationshipService_CreateRelationship", linkingItems)
	c.fail(t, "RelationshipService_CreateRelationship", linkingItems, 409, "RELATIONSHIP_EXISTS")
	c.fail(t, "RelationshipService_CreateRelationship", request{token: owner, params: itemID}, 400, "VALIDATION_FAILED", "direction", "itemId", "kindId")
	c.ok(t, "RelationshipService_ListRelationships", request{token: owner, params: itemID})
	c.ok(t, "RelationshipService_QueryWorkItemLinks", request{token: owner, params: workspaceID, body: `{"itemIds":["` + itemID[1] + `"]}`})
	c.fail(t, "RelationshipService_QueryWorkItemLinks", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "itemIds")
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=1"})
	c.fail(t, "RelationshipKindService_DeleteRelationshipKind", request{token: owner, params: kindID}, 409, "RELATIONSHIP_KIND_IN_USE")
	linkID := append(slices.Clone(itemID), field(t, linked, "id"))

	// A file in the object storage.
	attaching := request{token: owner, params: itemID, body: attachmentBody("notes.txt", "text/plain", 5)}
	c.fail(t, "AttachmentService_CreateAttachment", request{token: owner, params: itemID}, 400, "VALIDATION_FAILED", "contentType", "name", "sizeBytes")
	c.fail(t, "AttachmentService_CreateAttachment", request{token: owner, params: itemID, body: attachmentBody("a.exe", "application/x-msdownload", 5)}, 400, "ATTACHMENT_TYPE_NOT_ALLOWED")
	reserved, _ := c.ok(t, "AttachmentService_CreateAttachment", attaching)
	fileID := append(slices.Clone(itemID), field(t, reserved, "id"))
	c.fail(t, "AttachmentService_ConfirmAttachment", request{token: owner, params: fileID}, 409, "ATTACHMENT_NOT_UPLOADED")
	c.fail(t, "AttachmentService_CreateDownloadLink", request{token: owner, params: fileID}, 404, "NOT_FOUND")
	c.ok(t, "AttachmentService_RenewUploadLink", request{token: owner, params: fileID})
	(upload{URL: field(t, reserved, "url"), Headers: map[string]string{"Content-Type": "text/plain"}}).send(t, "hello")
	c.ok(t, "AttachmentService_ConfirmAttachment", request{token: owner, params: fileID})
	c.ok(t, "AttachmentService_ListAttachments", request{token: owner, params: itemID})
	c.ok(t, "AttachmentService_CreateDownloadLink", request{token: owner, params: fileID})
	c.fail(t, "AttachmentService_RenewUploadLink", request{token: owner, params: fileID}, 409, "ATTACHMENT_COMPLETE")
	c.fail(t, "AttachmentService_CancelUpload", request{token: owner, params: fileID}, 409, "ATTACHMENT_COMPLETE")
	// A discussion, with a mention and a file.
	commenting := request{token: owner, params: itemID, body: `{"body":"[@Me](mention:` + assigneeID + `) [notes](attachment:` + fileID[2] + `)"}`}
	c.fail(t, "CommentService_CreateComment", request{token: owner, params: itemID}, 400, "VALIDATION_FAILED", "body")
	commented, _ := c.ok(t, "CommentService_CreateComment", commenting)
	commentID := append(slices.Clone(itemID), field(t, commented, "id"))
	replying := request{token: owner, params: itemID, body: `{"body":"Yes","threadId":"` + commentID[2] + `"}`}
	c.ok(t, "CommentService_CreateComment", replying)
	c.ok(t, "CommentService_CreateComment", replying)
	revisingComment := request{token: owner, params: commentID, body: `{"updatedAt":"` + field(t, commented, "updatedAt") + `","body":"Ready"}`}
	c.ok(t, "CommentService_UpdateComment", revisingComment)
	c.fail(t, "CommentService_UpdateComment", revisingComment, 409, "COMMENT_CHANGED")
	c.fail(t, "CommentService_UpdateComment", request{token: owner, params: commentID}, 400, "VALIDATION_FAILED", "body", "updatedAt")
	reactionPath := append(slices.Clone(commentID), "heart")
	c.ok(t, "CommentService_AddCommentReaction", request{token: owner, params: reactionPath})
	c.fail(t, "CommentService_AddCommentReaction", request{token: owner, params: append(slices.Clone(commentID), "poop")}, 400, "VALIDATION_FAILED", "reaction")
	c.ok(t, "CommentService_PinCommentThread", request{token: owner, params: commentID})
	c.ok(t, "CommentService_ResolveCommentThread", request{token: owner, params: commentID})
	c.ok(t, "CommentService_CreateComment", commenting)
	c.ok(t, "CommentService_ListCommentThreads", request{token: owner, params: itemID, query: "?limit=1"})
	c.fail(t, "CommentService_ListCommentThreads", request{token: owner, params: itemID, query: "?cursor=other&limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.ok(t, "CommentService_AssignComment", request{token: owner, params: commentID, body: `{"userId":"` + assigneeID + `"}`})
	c.fail(t, "CommentService_AssignComment", request{token: owner, params: commentID, body: `{"userId":"` + unknown + `"}`}, 400, "VALIDATION_FAILED", "userId")
	c.fail(t, "CommentService_AssignComment", request{token: owner, params: commentID}, 400, "VALIDATION_FAILED", "userId")
	c.ok(t, "CommentService_CompleteCommentAssignment", request{token: owner, params: commentID})
	c.fail(t, "CommentService_ConvertComment", request{token: owner, params: commentID}, 400, "VALIDATION_FAILED", "conversionKey", "listId", "title")
	c.ok(t, "CommentService_ConvertComment", request{token: owner, params: commentID, body: `{"conversionKey":"` + unknown + `","listId":"` + itemListID[1] + `","title":"Converted"}`})
	c.ok(t, "CommentService_GetCommentThread", request{token: owner, params: commentID})
	c.ok(t, "CommentService_ReopenCommentAssignment", request{token: owner, params: commentID})
	c.ok(t, "CommentService_UnassignComment", request{token: owner, params: commentID})
	c.fail(t, "CommentService_CompleteCommentAssignment", request{token: owner, params: commentID}, 404, "NOT_FOUND")
	c.ok(t, "CommentService_ListCommentReplies", request{token: owner, params: commentID, query: "?limit=1"})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=4"})
	c.ok(t, "CommentService_RemoveCommentReaction", request{token: owner, params: reactionPath})
	c.ok(t, "CommentService_ReopenCommentThread", request{token: owner, params: commentID})
	c.ok(t, "CommentService_UnpinCommentThread", request{token: owner, params: commentID})
	c.ok(t, "CommentService_DeleteComment", request{token: owner, params: commentID})
	c.fail(t, "CommentService_DeleteComment", request{token: owner, params: commentID}, 404, "NOT_FOUND")
	// Time on the work item, by hand and with a timer.
	entering := request{token: owner, params: itemID, body: `{"description":"Call","intervals":[{"startedAt":"2026-03-02T09:00:00Z","endedAt":"2026-03-02T09:30:00Z"}]}`}
	c.fail(t, "TimeEntryService_CreateTimeEntry", request{token: owner, params: itemID}, 400, "VALIDATION_FAILED", "description", "intervals")
	c.fail(t, "TimeEntryService_CreateTimeEntry", entering, 409, "TIME_TRACKING_DISABLED")
	c.fail(t, "TimeEntryService_StartTimer", request{token: owner, params: itemID, body: `{}`}, 409, "TIME_TRACKING_DISABLED")
	timedProject := []string{itemID[0], field(t, item, "projectId")}
	timed, _ := c.ok(t, "ProjectService_GetProject", request{token: owner, params: timedProject})
	c.ok(t, "ProjectService_UpdateProject", request{token: owner, params: timedProject, body: `{"updatedAt":"` + field(t, timed, "updatedAt") + `","timeTracking":true}`})
	c.ok(t, "TimeEntryService_CreateTimeEntry", entering)
	clocked, _ := c.ok(t, "TimeEntryService_StartTimer", request{token: owner, params: itemID, body: `{"description":"Review"}`})
	entryID := append(slices.Clone(itemID), field(t, clocked, "id"))
	clocking := func(entry any) request {
		return request{token: owner, params: entryID, body: `{"updatedAt":"` + field(t, entry, "updatedAt") + `"}`}
	}
	c.fail(t, "TimeEntryService_StartTimer", request{token: owner, params: itemID, body: `{}`}, 409, "TIMER_ALREADY_OPEN")
	c.fail(t, "TimeEntryService_ResumeTimer", clocking(clocked), 409, "TIMER_NOT_PAUSED")
	c.fail(t, "TimeEntryService_PauseTimer", request{token: owner, params: entryID}, 400, "VALIDATION_FAILED", "updatedAt")
	held, _ := c.ok(t, "TimeEntryService_PauseTimer", clocking(clocked))
	c.fail(t, "TimeEntryService_PauseTimer", clocking(held), 409, "TIMER_NOT_RUNNING")
	c.fail(t, "TimeEntryService_ResumeTimer", clocking(clocked), 409, "TIME_ENTRY_CHANGED")
	c.ok(t, "TimeEntryService_ListOpenTimers", request{token: owner, params: itemID[:1]})
	continued, _ := c.ok(t, "TimeEntryService_ResumeTimer", clocking(held))
	c.ok(t, "TimeEntryService_ListTimeEntries", request{token: owner, params: itemID, query: "?limit=1"})
	c.fail(t, "TimeEntryService_ListTimeEntries", request{token: owner, params: itemID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	spans := `","intervals":[{"startedAt":"2026-03-02T09:00:00Z","endedAt":"2026-03-02T09:30:00Z"}]}`
	c.fail(t, "TimeEntryService_UpdateTimeEntry", request{token: owner, params: entryID, body: `{"updatedAt":"` + field(t, continued, "updatedAt") + spans}, 409, "TIMER_NOT_STOPPED")
	ended, _ := c.ok(t, "TimeEntryService_StopTimer", clocking(continued))
	c.ok(t, "TimeEntryService_UpdateTimeEntry", request{token: owner, params: entryID, body: `{"updatedAt":"` + field(t, ended, "updatedAt") + spans})
	c.ok(t, "TimeEntryService_DeleteTimeEntry", request{token: owner, params: entryID})
	c.fail(t, "TimeEntryService_DeleteTimeEntry", request{token: owner, params: entryID}, 404, "NOT_FOUND")
	// The time as a report and as a file.
	c.ok(t, "TimesheetService_GetTimesheet", request{token: owner, params: itemID[:1], query: "?from=2026-03-01&to=2026-03-31&timeZone=Asia/Jakarta"})
	c.fail(t, "TimesheetService_GetTimesheet", request{token: owner, params: itemID[:1], query: "?from=2026-03-01&to=2026-02-01"}, 400, "VALIDATION_FAILED", "to")
	c.fail(t, "TimesheetService_GetTimesheet", request{token: owner, params: []string{unknown}, query: "?from=2026-03-01&to=2026-03-31"}, 404, "NOT_FOUND")
	c.fail(t, "FileExportService_CreateAuditExport", request{token: owner, body: `{"format":"json"}`}, 403, "AUTH_FORBIDDEN")
	auditFile, _ := c.ok(t, "FileExportService_CreateAuditExport", request{token: admin, body: `{"format":"csv","from":"2000-02-01","to":"2000-02-02"}`})
	support.Poll(t, generationLimit, "the file of audit events", func() bool {
		history, _ := c.ok(t, "FileExportService_ListAuditExports", request{token: admin})
		return field(t, history.([]any)[0], "state") == "ready"
	})
	c.ok(t, "FileExportService_CreateAuditDownloadLink", request{token: admin, params: []string{field(t, auditFile, "id")}})
	c.fail(t, "FileExportService_CreateWorkItemExport", request{token: owner, params: itemID[:1], body: `{"format":"pdf"}`}, 400, "VALIDATION_FAILED", "format")
	exportedItems, _ := c.ok(t, "FileExportService_CreateWorkItemExport", request{token: owner, params: itemID[:1], body: `{"format":"json"}`})
	support.Poll(t, generationLimit, "the file of the work items", func() bool {
		history, _ := c.ok(t, "FileExportService_ListWorkItemExports", request{token: owner, params: itemID[:1]})
		return field(t, history.([]any)[0], "state") == "ready"
	})
	c.ok(t, "FileExportService_CreateWorkItemDownloadLink", request{token: owner, params: []string{itemID[0], field(t, exportedItems, "id")}})
	c.fail(t, "TimesheetService_CreateTimesheetExport", request{token: owner, params: itemID[:1], body: `{"from":"2026-03-01","to":"2026-03-31"}`}, 400, "VALIDATION_FAILED", "format")
	sheet, _ := c.ok(t, "TimesheetService_CreateTimesheetExport", request{token: owner, params: itemID[:1],
		body: `{"format":"csv","from":"2026-03-01","to":"2026-03-31","projectId":"` + timedProject[1] + `","personId":"` + unknown + `","timeZone":"Asia/Jakarta"}`})
	sheetID := []string{itemID[0], field(t, sheet, "id")}
	support.Poll(t, generationLimit, "the file of the timesheet", func() bool {
		sheets, _ := c.ok(t, "TimesheetService_ListTimesheetExports", request{token: owner, params: itemID[:1]})
		return field(t, sheets.([]any)[0], "state") == "ready"
	})
	c.ok(t, "TimesheetService_CreateTimesheetDownloadLink", request{token: owner, params: sheetID})
	c.fail(t, "TimesheetService_CreateTimesheetDownloadLink", request{token: owner, params: []string{itemID[0], unknown}}, 404, "NOT_FOUND")
	testPageCommentContract(t, c, contractTeam, owner, assigneeID, field(t, itemList, "projectId"), itemListID[1])
	abandoned, _ := c.ok(t, "AttachmentService_CreateAttachment", attaching)
	abandonedID := append(slices.Clone(itemID), field(t, abandoned, "id"))
	c.ok(t, "AttachmentService_CancelUpload", request{token: owner, params: abandonedID})
	c.fail(t, "AttachmentService_RenewUploadLink", request{token: owner, params: abandonedID}, 409, "ATTACHMENT_EXPIRED")
	c.ok(t, "RelationshipService_DeleteRelationship", request{token: owner, params: linkID})
	c.fail(t, "RelationshipService_DeleteRelationship", request{token: owner, params: linkID}, 404, "NOT_FOUND")
	c.ok(t, "RelationshipKindService_DeleteRelationshipKind", request{token: owner, params: kindID})
	c.fail(t, "RelationshipKindService_DeleteRelationshipKind", request{token: owner, params: kindID}, 404, "NOT_FOUND")

	// A hierarchy.
	nested, _ := c.ok(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"Third","parentId":"` + itemID[1] + `"}`})
	nestedID := []string{workspaceID[0], field(t, nested, "id")}
	c.ok(t, "WorkItemService_ListSubItems", request{token: owner, params: itemID, query: "?page=1&limit=1"})
	c.fail(t, "WorkItemService_ListSubItems", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	freeing := request{token: owner, params: nestedID, body: changing(nested, `"parentId":""`)}
	freed, _ := c.ok(t, "WorkItemService_ChangeWorkItemParent", freeing)
	c.fail(t, "WorkItemService_ChangeWorkItemParent", freeing, 409, "WORK_ITEM_CHANGED")
	c.fail(t, "WorkItemService_ChangeWorkItemParent", request{token: owner, params: nestedID, body: changing(freed, `"parentId":"`+nestedID[1]+`"`)}, 409, "WORK_ITEM_CYCLE")
	c.fail(t, "WorkItemService_ChangeWorkItemParent", request{token: owner, params: nestedID}, 400, "VALIDATION_FAILED", "parentId", "updatedAt")
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: itemID, query: "?limit=1"})

	// The archive and the Trash.
	shelving := request{token: owner, params: nestedID, body: changing(freed, "")}
	shelved, _ := c.ok(t, "WorkItemService_ArchiveWorkItem", shelving)
	c.fail(t, "WorkItemService_ArchiveWorkItem", shelving, 409, "WORK_ITEM_CHANGED")
	c.fail(t, "WorkItemService_ArchiveWorkItem", request{token: owner, params: nestedID, body: changing(shelved, "")}, 409, "WORK_ITEM_ARCHIVED")
	c.fail(t, "WorkItemService_ArchiveWorkItem", request{token: owner, params: nestedID}, 400, "VALIDATION_FAILED", "updatedAt")
	c.ok(t, "WorkItemService_ListWorkItems", request{token: owner, params: workspaceID, query: "?archived=true"})
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: nestedID, query: "?limit=1"})
	c.ok(t, "WorkItemService_UnarchiveWorkItem", request{token: owner, params: nestedID, body: changing(shelved, "")})
	c.fail(t, "WorkItemService_UnarchiveWorkItem", request{token: owner, params: nestedID}, 400, "VALIDATION_FAILED", "updatedAt")
	c.ok(t, "TrashService_DeleteWorkItem", request{token: owner, params: nestedID})
	c.fail(t, "TrashService_DeleteWorkItem", request{token: owner, params: nestedID}, 404, "NOT_FOUND")
	deletedItem, _ := c.ok(t, "TrashService_ListTrash", request{token: owner, params: workspaceID, query: "?page=1&limit=1"})
	c.ok(t, "TrashService_RestoreDeletion", request{token: owner, params: []string{workspaceID[0], field(t, deletedItem.(map[string]any)["items"].([]any)[0], "id")}})

	// A move to another project, with every decision that one can need.
	moveField, _ := c.ok(t, "CustomFieldService_CreateCustomField", request{token: owner, params: workspaceID, body: `{"key":"phase","name":"Phase","type":"text"}`})
	moveTypes, _ := c.ok(t, "WorkItemTypeService_ListWorkItemTypes", request{token: owner, params: workspaceID})
	moveType := field(t, moveTypes.([]any)[1], "id")
	arriving, _ := c.ok(t, "WorkflowService_CreateWorkflow", request{token: owner, params: workspaceID, body: `{"name":"Arriving","statuses":[` + newStatus("Here", "#3e63dd", order[0]) + `]}`})
	moveProject, _ := c.ok(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID, body: `{"name":"Moved","identifier":"MOVED","workflowId":"` + field(t, arriving, "id") + `"}`})
	moveProjectID := []string{workspaceID[0], field(t, moveProject, "id")}
	c.ok(t, "ProjectWorkItemService_SelectWorkItemTypes", request{token: owner, params: moveProjectID, body: changing(moveProject, `"restricted":true,"typeIds":["`+moveType+`"]`)})
	moveList, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: moveProjectID, body: `{"name":"Moved"}`})
	moveListID := []string{workspaceID[0], field(t, moveList, "id")}
	unfilled, _ = c.ok(t, "FieldActivationService_GetListFields", request{token: owner, params: moveListID})
	c.ok(t, "FieldActivationService_ReplaceListFields", request{token: owner, params: moveListID, body: `{"revision":"` + field(t, unfilled, "revision") + `","fields":[{"fieldId":"` + field(t, moveField, "id") + `","isEnabled":true,"isRequired":true}]}`})
	traveller, _ := c.ok(t, "WorkItemService_CreateWorkItem", request{token: owner, params: workspaceID, body: `{"listId":"` + itemListID[1] + `","title":"Traveller","labelIds":["` + field(t, itemLabel, "id") + `"]}`})
	moveImpact, _ := c.ok(t, "WorkItemMoveService_PreviewWorkItemMove", request{token: owner, params: workspaceID, body: `{"listId":"` + moveListID[1] + `","itemIds":["` + field(t, traveller, "id") + `"]}`})
	c.fail(t, "WorkItemMoveService_PreviewWorkItemMove", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "itemIds", "listId")
	moveRequest := `{"revision":"` + field(t, moveImpact, "revision") + `","listId":"` + moveListID[1] + `","items":[{"id":"` + field(t, traveller, "id") + `","updatedAt":"` + field(t, traveller, "updatedAt") + `"}]`
	c.fail(t, "WorkItemMoveService_MoveWorkItems", request{token: owner, params: workspaceID, body: moveRequest + `}`}, 409, "MOVE_MAPPING_REQUIRED",
		"acceptDiscarded", "fieldValues.phase", "statusReplacements", "typeReplacements")
	moving := request{token: owner, params: workspaceID, body: moveRequest + `,"statusReplacements":[{"statusId":"` + field(t, traveller, "statusId") + `","replacementId":"` + field(t, arriving.(map[string]any)["statuses"].([]any)[0], "id") +
		`"}],"typeReplacements":[{"typeId":"` + field(t, traveller, "typeId") + `","replacementId":"` + moveType + `"}],"fieldValues":{"phase":"One"},"acceptDiscarded":true}`}
	c.ok(t, "WorkItemMoveService_MoveWorkItems", moving)
	c.fail(t, "WorkItemMoveService_MoveWorkItems", moving, 409, "WORK_ITEM_CHANGED")
	c.fail(t, "WorkItemMoveService_MoveWorkItems", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "items", "listId", "revision")
	c.ok(t, "WorkItemService_ListWorkItemActivities", request{token: owner, params: []string{workspaceID[0], field(t, traveller, "id")}, query: "?limit=1"})

	spare, _ := c.ok(t, "EstimationScaleService_CreateEstimationScale", request{token: owner, params: workspaceID, body: `{"name":"Spare","kind":"T_SHIRT","values":[{"label":"S"}]}`})
	spareID := []string{workspaceID[0], field(t, spare, "id")}
	c.ok(t, "EstimationScaleService_DeleteEstimationScale", request{token: owner, params: spareID})
	c.fail(t, "EstimationScaleService_DeleteEstimationScale", request{token: owner, params: spareID}, 404, "NOT_FOUND")

	// Workflows, chosen for a project and a list.
	newWorkflow := request{token: owner, params: workspaceID, body: `{"name":"Delivery","description":"Ours","statuses":[` + newStatus("Open", "#3e63dd", order[0]) + `]}`}
	designed, _ := c.ok(t, "WorkflowService_CreateWorkflow", newWorkflow)
	c.fail(t, "WorkflowService_CreateWorkflow", newWorkflow, 409, "WORKFLOW_NAME_TAKEN")
	c.fail(t, "WorkflowService_CreateWorkflow", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "name")
	workflowID := []string{workspaceID[0], field(t, designed, "id")}
	adding := request{token: owner, params: workflowID, body: changing(designed, `"name":"Done","color":"#30a46c","categoryId":"`+order[0]+`"`)}
	designed, _ = c.ok(t, "WorkflowService_AddWorkflowStatus", adding)
	c.fail(t, "WorkflowService_AddWorkflowStatus", adding, 409, "WORKFLOW_CHANGED")
	c.fail(t, "WorkflowService_AddWorkflowStatus", request{token: owner, params: workflowID, body: changing(designed, `"name":"Done","color":"#30a46c","categoryId":"`+order[0]+`"`)}, 409, "STATUS_NAME_TAKEN")
	c.fail(t, "StatusCategoryService_DeleteStatusCategory", request{token: owner, params: []string{workspaceID[0], order[0]}}, 409, "STATUS_CATEGORY_IN_USE")
	var statusIDs []string
	for _, item := range designed.(map[string]any)["statuses"].([]any) {
		statusIDs = append(statusIDs, field(t, item, "id"))
	}
	slices.Reverse(statusIDs)
	designed, _ = c.ok(t, "WorkflowService_ArrangeWorkflowStatuses", request{token: owner, params: workflowID, body: changing(designed, `"ids":`+jsonList(statusIDs))})
	c.fail(t, "WorkflowService_ArrangeWorkflowStatuses", request{token: owner, params: workflowID, body: changing(designed, `"ids":[]`)}, 400, "VALIDATION_FAILED", "ids")
	statusID := append(slices.Clone(workflowID), statusIDs[0])
	designed, _ = c.ok(t, "WorkflowService_UpdateWorkflowStatus", request{token: owner, params: statusID, body: changing(designed, `"name":"Closed","categoryId":"`+order[1]+`"`)})
	c.fail(t, "WorkflowService_UpdateWorkflowStatus", request{token: owner, params: statusID, body: changing(designed, `"categoryId":"`+unknown+`"`)}, 400, "VALIDATION_FAILED", "categoryId")
	drawing := request{token: owner, params: workflowID, body: changing(designed, `"fromStatusId":"`+statusIDs[1]+`","toStatusId":"`+statusIDs[0]+`"`)}
	designed, _ = c.ok(t, "WorkflowService_AddWorkflowTransition", drawing)
	c.fail(t, "WorkflowService_AddWorkflowTransition", drawing, 409, "WORKFLOW_CHANGED")
	c.fail(t, "WorkflowService_AddWorkflowTransition", request{token: owner, params: workflowID,
		body: changing(designed, `"fromStatusId":"`+statusIDs[1]+`","toStatusId":"`+statusIDs[0]+`"`)}, 409, "TRANSITION_EXISTS")
	c.fail(t, "WorkflowService_AddWorkflowTransition", request{token: owner, params: workflowID,
		body: changing(designed, `"fromStatusId":"`+statusIDs[1]+`","toStatusId":"`+unknown+`"`)}, 400, "VALIDATION_FAILED", "toStatusId")
	transitionID := field(t, designed.(map[string]any)["transitions"].([]any)[0], "id")
	requiring := request{token: owner, params: append(slices.Clone(workflowID), transitionID), body: changing(designed, `"requirements":[{"kind":"custom_field","key":"qa_engineer","name":"QA engineer"},{"kind":"review_link"}]`)}
	designed, _ = c.ok(t, "WorkflowService_UpdateTransitionRequirements", requiring)
	reviewing := request{token: owner, params: requiring.params, body: changing(designed, `"requirements":[{"kind":"approval","approval":{"steps":[{"threshold":1,"userIds":["`+assigneeID+`"],"roleIds":[]}],"materialFields":[{"kind":"field","key":"title"},{"kind":"custom_field","key":"qa_engineer"}]}}]`)}
	designed, _ = c.ok(t, "WorkflowService_UpdateTransitionRequirements", reviewing)
	c.fail(t, "WorkflowService_UpdateTransitionRequirements", request{token: owner, params: requiring.params, body: changing(designed, `"requirements":[{"kind":"approval"}]`)}, 400, "VALIDATION_FAILED", "requirements.0.approval")
	c.ok(t, "WorkflowService_CheckTransition", request{token: owner, params: workflowID, body: `{"fromStatusId":"` + statusIDs[1] + `","toStatusId":"` + statusIDs[0] + `","item":{}}`})
	requiring.body = changing(designed, `"requirements":[{"kind":"custom_field","key":"qa_engineer","name":"QA engineer"},{"kind":"review_link"}]`)
	designed, _ = c.ok(t, "WorkflowService_UpdateTransitionRequirements", requiring)
	c.fail(t, "WorkflowService_UpdateTransitionRequirements", requiring, 409, "WORKFLOW_CHANGED")
	c.fail(t, "WorkflowService_UpdateTransitionRequirements", request{token: owner, params: requiring.params, body: changing(designed, `"requirements":[{"kind":"field"}]`)}, 400, "VALIDATION_FAILED", "requirements.0.key")
	c.ok(t, "WorkflowService_CheckTransition", request{token: owner, params: workflowID, body: `{"fromStatusId":"` + statusIDs[1] + `","toStatusId":"` + statusIDs[0] +
		`","confirmed":true,"item":{"fields":{"priority":"High"},"customFields":{"qa_engineer":"Ada"},"relationships":["blocks"],"reviewLink":"https://example.test",` +
		`"children":[{"title":"Child","statusId":"` + statusIDs[1] + `"}],"isCreatedByMe":true,"isAssignedToMe":false}}`})
	c.fail(t, "WorkflowService_CheckTransition", request{token: owner, params: workflowID}, 400, "VALIDATION_FAILED", "fromStatusId", "item", "toStatusId")
	granting, _ := c.ok(t, "WorkflowService_GetTransitionGrants", request{token: owner, params: workflowID})
	allowing := request{token: owner, params: workflowID, body: `{"changes":[{"roleId":"` + field(t, granting.(map[string]any)["roles"].([]any)[0], "id") +
		`","transitionId":"` + transitionID + `","conditions":["ALL"],"expectedConditions":[]}]}`}
	c.ok(t, "WorkflowService_UpdateTransitionGrants", allowing)
	c.fail(t, "WorkflowService_UpdateTransitionGrants", allowing, 409, "ROLE_CHANGED")
	c.fail(t, "WorkflowService_UpdateTransitionGrants", request{token: owner, params: workflowID}, 400, "VALIDATION_FAILED", "changes")
	c.ok(t, "WorkflowService_UpdateWorkflow", request{token: owner, params: workflowID, body: changing(designed, `"name":"Renamed"`)})
	c.ok(t, "WorkflowService_ListWorkflows", request{token: owner, params: workspaceID, query: "?page=1&limit=1"})
	c.ok(t, "WorkflowService_GetWorkflow", request{token: owner, params: workflowID})
	c.fail(t, "WorkflowService_GetWorkflow", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	flowing, _ := c.ok(t, "ProjectService_CreateProject", request{token: owner, params: workspaceID, body: `{"name":"Flowing","identifier":"FLOW","workflowId":"` + workflowID[1] + `"}`})
	flowingID := []string{workspaceID[0], field(t, flowing, "id")}
	c.fail(t, "WorkflowService_DeleteWorkflow", request{token: owner, params: workflowID}, 409, "WORKFLOW_IN_USE")
	flowingList, _ := c.ok(t, "TreeService_CreateList", request{token: owner, params: flowingID, body: `{"name":"Own","workflowId":"` + workflowID[1] + `"}`})
	flowingListID := []string{workspaceID[0], field(t, flowingList, "id")}
	c.ok(t, "TreeService_GetListWorkflow", request{token: owner, params: flowingListID})
	c.ok(t, "TreeService_UpdateList", request{token: owner, params: flowingListID, body: changing(flowingList, `"workflowId":""`)})
	c.ok(t, "TreeService_GetListWorkflowImpact", request{token: owner, params: flowingListID, query: "?workflowId="})
	c.fail(t, "TreeService_GetListWorkflowImpact", request{token: owner, params: flowingListID}, 400, "VALIDATION_FAILED", "workflowId")
	leaving, _ := c.ok(t, "ProjectService_GetProjectWorkflowImpact", request{token: owner, params: flowingID, query: "?workflowId="})
	c.fail(t, "ProjectService_GetProjectWorkflowImpact", request{token: owner, params: flowingID, query: "?workflowId=" + unknown}, 400, "VALIDATION_FAILED", "workflowId")
	c.fail(t, "ProjectService_UpdateProject", request{token: owner, params: flowingID, body: changing(flowing, `"workflowId":"","impactRevision":"outdated"`)}, 409, "IMPACT_CHANGED")
	c.ok(t, "ProjectService_UpdateProject", request{token: owner, params: flowingID,
		body: changing(flowing, `"workflowId":"","statusReplacements":[],"impactRevision":"`+field(t, leaving, "impactRevision")+`"`)})
	c.ok(t, "TreeService_GetListWorkflow", request{token: owner, params: flowingListID})
	c.fail(t, "TreeService_GetListWorkflow", request{token: owner, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	drawnID := append(slices.Clone(workflowID), transitionID)
	c.ok(t, "WorkflowService_DeleteWorkflowTransition", request{token: owner, params: drawnID})
	c.fail(t, "WorkflowService_DeleteWorkflowTransition", request{token: owner, params: drawnID}, 404, "NOT_FOUND")
	touched, _ := c.ok(t, "WorkflowService_PreviewStatusRetirement", request{token: owner, params: workflowID, body: `{"statusIds":["` + statusIDs[0] + `"]}`})
	c.fail(t, "WorkflowService_PreviewStatusRetirement", request{token: owner, params: workflowID}, 400, "VALIDATION_FAILED", "statusIds")
	current, _ := c.ok(t, "WorkflowService_GetWorkflow", request{token: owner, params: workflowID})
	retiring := request{token: owner, params: workflowID, body: changing(current, `"impactRevision":"`+field(t, touched, "impactRevision")+
		`","statuses":[{"statusId":"`+statusIDs[0]+`","replacementId":"`+statusIDs[1]+`"}]`)}
	c.ok(t, "WorkflowService_RetireStatuses", retiring)
	c.fail(t, "WorkflowService_RetireStatuses", retiring, 409, "WORKFLOW_CHANGED")
	c.ok(t, "WorkflowService_DeleteWorkflow", request{token: owner, params: workflowID})

	// Members, invited by the owner.
	guest, _ := c.ok(t, "UserService_CreateUser", request{token: admin,
		body: `{"email":"guest@example.test","name":"Guest","password":"` + password + `","emailVerified":true}`})
	guestToken, _ := login("guest@example.test", password)
	invite := request{token: owner, params: workspaceID, body: `{"email":"guest@example.test"}`}
	open, _ := c.ok(t, "MembershipService_IssueWorkspaceInvitation", invite)
	withdrawal := request{token: owner, params: []string{workspaceID[0], field(t, open, "id")}}
	c.ok(t, "MembershipService_WithdrawWorkspaceInvitation", withdrawal)
	c.fail(t, "MembershipService_WithdrawWorkspaceInvitation", withdrawal, 404, "NOT_FOUND")
	c.fail(t, "MembershipService_AcceptWorkspaceInvitation", request{token: guestToken, params: withdrawal.params[1:]}, 409, "WORKSPACE_INVITATION_CLOSED")
	open, _ = c.ok(t, "MembershipService_IssueWorkspaceInvitation", invite)
	c.ok(t, "MembershipService_ListReceivedInvitations", request{token: guestToken, query: "?page=1&limit=1"})
	c.ok(t, "MembershipService_AcceptWorkspaceInvitation", request{token: guestToken, params: []string{field(t, open, "id")}})
	c.ok(t, "MembershipService_ListWorkspaceInvitations", request{token: owner, params: workspaceID, query: "?page=1&limit=2"})
	c.ok(t, "MembershipService_ListMembers", request{token: guestToken, params: workspaceID, query: "?page=1&limit=2"})
	c.fail(t, "MembershipService_IssueWorkspaceInvitation", invite, 409, "WORKSPACE_MEMBER_EXISTS")
	c.fail(t, "MembershipService_IssueWorkspaceInvitation", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "email")
	c.ok(t, "MembershipService_LeaveWorkspace", request{token: guestToken, params: workspaceID})
	c.fail(t, "MembershipService_LeaveWorkspace", request{token: owner, params: workspaceID}, 409, "WORKSPACE_OWNER_PROTECTED")
	open, _ = c.ok(t, "MembershipService_IssueWorkspaceInvitation", invite)
	c.ok(t, "MembershipService_AcceptWorkspaceInvitation", request{token: guestToken, params: []string{field(t, open, "id")}})
	c.ok(t, "MembershipService_RemoveMember", request{token: owner, params: []string{workspaceID[0], field(t, guest, "id")}})
	succession := request{token: owner, params: workspaceID, body: `{"successorId":"` + field(t, guest, "id") + `"}`}
	c.fail(t, "WorkspaceService_TransferOwnership", succession, 409, "WORKSPACE_SUCCESSOR_INELIGIBLE")
	c.fail(t, "WorkspaceService_TransferOwnership", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "successorId")
	open, _ = c.ok(t, "MembershipService_IssueWorkspaceInvitation", invite)
	c.ok(t, "MembershipService_AcceptWorkspaceInvitation", request{token: guestToken, params: []string{field(t, open, "id")}})

	// Roles of the workspace, managed by the owner and assigned to the guest.
	c.ok(t, "WorkspaceRoleService_ListWorkspacePermissions", request{token: guestToken, params: workspaceID})
	c.fail(t, "WorkspaceRoleService_ListWorkspaceRoles", request{token: guestToken, params: workspaceID}, 403, "AUTH_FORBIDDEN")
	c.ok(t, "WorkspaceRoleService_ListWorkspaceRoles", request{token: owner, params: workspaceID, query: "?page=1&limit=4"})
	newRole := request{token: owner, params: workspaceID,
		body: `{"name":"Inviter","grants":[{"permission":"membership.invite","condition":"ALL","target":""},{"permission":"workspace.manage_roles","condition":"ALL"}]}`}
	inviter, _ := c.ok(t, "WorkspaceRoleService_CreateWorkspaceRole", newRole)
	c.fail(t, "WorkspaceRoleService_CreateWorkspaceRole", newRole, 409, "ROLE_NAME_TAKEN")
	c.fail(t, "WorkspaceRoleService_CreateWorkspaceRole", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "grants", "name")
	inviterID := []string{workspaceID[0], field(t, inviter, "id")}
	machine, _ := c.ok(t, "ServiceAccountService_IssueServiceAccount", request{token: owner, params: workspaceID, body: `{"name":"Build","actions":["items.read"],"expiresAt":"2099-01-01T00:00:00Z","assignments":[{"scopeId":"` + workspaceID[0] + `","roleIds":["` + inviterID[1] + `"]}]}`})
	c.ok(t, "ServiceAccountService_ListServiceAccounts", request{token: owner, params: workspaceID})
	c.ok(t, "ServiceAccountService_RevokeServiceAccount", request{token: owner, params: []string{workspaceID[0], field(t, machine.(map[string]any)["token"], "id")}})
	c.ok(t, "WorkspaceRoleService_GetWorkspaceRole", request{token: owner, params: inviterID})
	duplicate, _ := c.ok(t, "WorkspaceRoleService_DuplicateWorkspaceRole", request{token: owner, params: inviterID, body: `{"name":"Copy"}`})
	edit := request{token: owner, params: inviterID, body: `{"updatedAt":"` + field(t, inviter, "updatedAt") + `","description":"Invites"}`}
	c.ok(t, "WorkspaceRoleService_UpdateWorkspaceRole", edit)
	c.fail(t, "WorkspaceRoleService_UpdateWorkspaceRole", edit, 409, "ROLE_CHANGED")
	assignment := request{token: owner, params: []string{workspaceID[0], workspaceID[0], field(t, guest, "id")}, body: `{"roleIds":["` + inviterID[1] + `"],"expectedRoleIds":[]}`}
	c.ok(t, "WorkspaceRoleService_ReplaceScopeAssignment", assignment)
	c.fail(t, "WorkspaceRoleService_ReplaceScopeAssignment", assignment, 409, "ASSIGNMENTS_CHANGED")
	c.fail(t, "WorkspaceRoleService_CreateWorkspaceRole", request{token: guestToken, params: workspaceID,
		body: `{"name":"Broader","grants":[{"permission":"workspace.update","condition":"ALL","target":""}]}`}, 403, "DELEGATION_EXCEEDED")
	c.ok(t, "WorkspaceRoleService_ListScopeAssignments", request{token: owner, params: assignment.params[:2], query: "?page=1&limit=2"})
	previewed := request{token: guestToken, params: []string{workspaceID[0], field(t, guest, "id")}, query: "?resourceKind=workspace&resourceId=" + workspaceID[0]}
	c.ok(t, "WorkspaceRoleService_GetEffectivePermissions", previewed)
	previewed.query = "?resourceKind=project&resourceId=" + unknown
	c.fail(t, "WorkspaceRoleService_GetEffectivePermissions", previewed, 404, "NOT_FOUND")
	previewed.query = ""
	c.fail(t, "WorkspaceRoleService_GetEffectivePermissions", previewed, 400, "VALIDATION_FAILED", "resourceId", "resourceKind")
	proposal := request{token: owner, params: previewed.params, body: `{"resourceKind":"workspace","resourceId":"` + workspaceID[0] +
		`","proposed":{"scopeId":"` + workspaceID[0] + `","roleIds":["` + inviterID[1] + `"]}}`}
	c.ok(t, "WorkspaceRoleService_PreviewAssignment", proposal)
	proposal.body = ""
	c.fail(t, "WorkspaceRoleService_PreviewAssignment", proposal, 400, "VALIDATION_FAILED", "proposed", "resourceId", "resourceKind")
	conferring := request{token: owner, params: workspaceID,
		body: `{"email":"conferred@example.test","assignments":[{"scopeId":"` + workspaceID[0] + `","roleIds":["` + inviterID[1] + `"]}]}`}
	c.ok(t, "MembershipService_IssueWorkspaceInvitation", conferring)
	c.ok(t, "MembershipService_ListWorkspaceInvitations", request{token: owner, params: workspaceID, query: "?page=1&limit=1"})
	c.fail(t, "WorkspaceRoleService_DeleteWorkspaceRole", request{token: owner, params: inviterID}, 409, "ROLE_IN_USE")
	c.ok(t, "WorkspaceRoleService_DeleteWorkspaceRole", request{token: owner, params: []string{workspaceID[0], field(t, duplicate, "id")}})

	// The workspace has files by now.
	c.ok(t, "StorageService_QueueStorageCleanup", request{token: admin})
	c.fail(t, "StorageService_QueueStorageCleanup", request{token: owner}, 403, "AUTH_FORBIDDEN")
	policyBody := `{"maxFileMb":100,"workspaceQuotaMb":10240,"allowedTypes":["text/plain","image/png"]}`
	c.ok(t, "StorageService_UpdateStoragePolicy", request{token: admin, body: policyBody})
	c.fail(t, "StorageService_UpdateStoragePolicy", request{token: owner, body: policyBody}, 403, "AUTH_FORBIDDEN")
	stored, _ := c.ok(t, "StorageService_GetDiagnostics", request{token: admin})
	if used := stored.(map[string]any)["workspaces"].([]any); len(used) == 0 {
		t.Error("the diagnostics name no workspace, so the shape of one stays unchecked")
	}
	c.fail(t, "StorageService_GetDiagnostics", request{token: owner}, 403, "AUTH_FORBIDDEN")

	c.ok(t, "WorkspaceService_TransferOwnership", succession)
	c.fail(t, "WorkspaceService_TransferOwnership", succession, 403, "AUTH_FORBIDDEN")

	// The former owner hears from the new one: an assignment, and a mention in a comment.
	told, _ := c.ok(t, "WorkItemService_CreateWorkItem", request{token: guestToken, params: workspaceID,
		body: `{"listId":"` + itemListID[1] + `","title":"Told","assignees":["` + assigneeID + `"]}`})
	toldID := []string{workspaceID[0], field(t, told, "id")}
	c.ok(t, "CommentService_CreateComment", request{token: guestToken, params: toldID, body: `{"body":"[@You](mention:` + assigneeID + `)"}`})
	c.ok(t, "WorkItemService_FollowWorkItem", request{token: guestToken, params: toldID})
	c.ok(t, "WorkItemService_UnfollowWorkItem", request{token: guestToken, params: toldID})
	c.fail(t, "WorkItemService_FollowWorkItem", request{token: guestToken, params: []string{workspaceID[0], unknown}}, 404, "NOT_FOUND")
	// The former owner reviews it, first by name and then by role.
	workingID := []string{workspaceID[0], field(t, working, "id")}
	redrawn, _ := c.ok(t, "WorkflowService_GetWorkflow", request{token: guestToken, params: workingID})
	reviewed := field(t, redrawn.(map[string]any)["statuses"].([]any)[1], "id")
	c.ok(t, "WorkflowService_AddWorkflowTransition", request{token: guestToken, params: workingID, body: changing(redrawn, `"fromStatusId":"`+field(t, told, "statusId")+`","toStatusId":"`+reviewed+`"`)})
	panel, _ := c.ok(t, "ApprovalService_ListApprovalReviewers", request{token: guestToken, params: toldID, query: "?query=&page=1&limit=1"})
	c.fail(t, "ApprovalService_ListApprovalReviewers", request{token: guestToken, params: toldID, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	asking := func(step string) request {
		return request{token: guestToken, params: toldID, body: `{"fromStatusId":"` + field(t, told, "statusId") + `","toStatusId":"` + reviewed + `","steps":[{` + step + `}]}`}
	}
	named := asking(`"threshold":1,"userIds":["` + assigneeID + `"]`)
	c.fail(t, "ApprovalService_CreateApprovalRequest", request{token: guestToken, params: toldID}, 400, "VALIDATION_FAILED", "fromStatusId", "toStatusId")
	c.fail(t, "ApprovalService_CreateApprovalRequest", asking(`"threshold":3,"userIds":["`+assigneeID+`","`+unknown+`"],"roleIds":["`+unknown+`"]`), 400, "VALIDATION_FAILED", "steps.0.roleIds.0", "steps.0.threshold", "steps.0.userIds.1")
	asked, _ := c.ok(t, "ApprovalService_CreateApprovalRequest", named)
	c.fail(t, "ApprovalService_CreateApprovalRequest", named, 409, "APPROVAL_OPEN")
	askedID := append(slices.Clone(toldID), field(t, asked, "id"))
	deciding := request{token: owner, params: askedID, body: `{"submission":1,"step":0,"decision":"rejected","reason":"Too early"}`}
	c.fail(t, "ApprovalService_DecideApprovalRequest", request{token: owner, params: askedID}, 400, "VALIDATION_FAILED", "decision", "step", "submission")
	c.fail(t, "ApprovalService_DecideApprovalRequest", request{token: owner, params: askedID, body: `{"submission":1,"step":0,"decision":"rejected"}`}, 400, "VALIDATION_FAILED", "reason")
	c.ok(t, "ApprovalService_DecideApprovalRequest", deciding)
	c.fail(t, "ApprovalService_DecideApprovalRequest", deciding, 409, "APPROVAL_ALREADY_DECIDED")
	c.ok(t, "ApprovalService_ResubmitApprovalRequest", request{token: guestToken, params: askedID,
		body: `{"submission":1,"steps":[{"threshold":1,"userIds":["` + assigneeID + `"]},{"threshold":1,"roleIds":["` + field(t, panel.(map[string]any)["roles"].([]any)[0], "id") + `"]}]}`})
	c.fail(t, "ApprovalService_ResubmitApprovalRequest", request{token: guestToken, params: askedID, body: `{"submission":1}`}, 409, "APPROVAL_CHANGED")
	c.fail(t, "ApprovalService_DecideApprovalRequest", request{token: owner, params: askedID, body: `{"submission":2,"step":1,"decision":"approved"}`}, 409, "APPROVAL_STEP_NOT_OPEN")
	c.ok(t, "ApprovalService_ListApprovalSubmissions", request{token: owner, params: askedID, query: "?cursor=3&limit=1"})
	c.fail(t, "ApprovalService_ListApprovalSubmissions", request{token: owner, params: askedID, query: "?cursor=0"}, 400, "VALIDATION_FAILED", "cursor")
	c.ok(t, "ApprovalService_GetApprovalRequest", request{token: owner, params: askedID})
	c.fail(t, "ApprovalService_GetApprovalRequest", request{token: owner, params: append(slices.Clone(toldID), unknown)}, 404, "NOT_FOUND")
	c.ok(t, "ApprovalService_WithdrawApprovalRequest", request{token: guestToken, params: askedID, body: `{"submission":2}`})
	c.fail(t, "ApprovalService_WithdrawApprovalRequest", request{token: guestToken, params: askedID, body: `{"submission":2}`}, 409, "APPROVAL_CHANGED")
	c.ok(t, "ApprovalService_CreateApprovalRequest", named)
	c.ok(t, "ApprovalService_ListApprovalRequests", request{token: owner, params: toldID, query: "?limit=1"})
	c.fail(t, "ApprovalService_ListApprovalRequests", request{token: owner, params: toldID, query: "?cursor=" + unknown}, 400, "VALIDATION_FAILED", "cursor")
	// The transition requires more reviewers than there are, and then the former owner alone.
	reviewRole := field(t, panel.(map[string]any)["roles"].([]any)[0], "id")
	asksAgain := request{token: guestToken, params: toldID, body: `{"fromStatusId":"` + field(t, told, "statusId") + `","toStatusId":"` + reviewed + `"}`}
	requires := func(step string) {
		current, _ := c.ok(t, "WorkflowService_GetWorkflow", request{token: guestToken, params: workingID})
		edges := current.(map[string]any)["transitions"].([]any)
		edge := edges[slices.IndexFunc(edges, func(e any) bool { return field(t, e, "toStatusId") == reviewed })]
		c.ok(t, "WorkflowService_UpdateTransitionRequirements", request{token: guestToken, params: append(slices.Clone(workingID), field(t, edge, "id")),
			body: changing(current, `"requirements":[{"kind":"approval","approval":{"steps":[{`+step+`}],"materialFields":[]}}]`)})
	}
	requires(`"threshold":20,"roleIds":["` + reviewRole + `"]`)
	c.fail(t, "ApprovalService_CreateApprovalRequest", asksAgain, 409, "APPROVAL_OUT_OF_REACH")
	requires(`"threshold":1,"userIds":["` + assigneeID + `"]`)
	required, _ := c.ok(t, "ApprovalService_CreateApprovalRequest", asksAgain)
	c.ok(t, "ApprovalService_DecideApprovalRequest", request{token: owner, params: append(slices.Clone(toldID), field(t, required, "id")), body: `{"submission":1,"step":0,"decision":"approved"}`})
	c.fail(t, "ApprovalService_CreateApprovalRequest", asksAgain, 409, "APPROVAL_ALREADY_MET")
	var inboxed any
	support.Poll(t, 30*time.Second, "the notifications of the former owner", func() bool {
		inboxed, _ = c.ok(t, "InboxService_ListInboxEntries", request{token: owner, params: workspaceID, query: "?limit=1"})
		return inboxed.(map[string]any)["nextCursor"] != nil
	})
	entry := inboxed.(map[string]any)["items"].([]any)[0]
	asOf := field(t, inboxed, "asOf")
	c.ok(t, "InboxService_ListInboxEntries", request{token: owner, params: workspaceID, query: "?view=mentions&limit=1"})
	c.fail(t, "InboxService_ListInboxEntries", request{token: owner, params: workspaceID, query: "?view=mine&limit=0"}, 400, "VALIDATION_FAILED", "limit", "view")
	c.fail(t, "InboxService_ListInboxEntries", request{token: owner, params: workspaceID, query: "?cursor=other"}, 400, "VALIDATION_FAILED", "cursor")
	c.ok(t, "InboxService_GetInboxCounts", request{token: owner, params: workspaceID})
	c.fail(t, "InboxService_GetInboxCounts", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "InboxService_MarkInboxRead", request{token: owner, params: workspaceID, body: `{"view":"all","until":"` + asOf + `"}`})
	c.fail(t, "InboxService_MarkInboxRead", request{token: owner, params: workspaceID}, 400, "VALIDATION_FAILED", "until")
	c.ok(t, "InboxService_UpdateInbox", request{token: owner, params: workspaceID, body: `{"notificationIds":["` + field(t, entry.(map[string]any)["notifications"].([]any)[0], "id") +
		`"],"groupKeys":["` + field(t, entry, "groupKey") + `"],"view":"all","until":"` + asOf + `","isRead":false,"isArchived":false,"snooze":{"until":"2999-01-01T00:00:00Z"}}`})
	c.ok(t, "InboxService_ListInboxEntries", request{token: owner, params: workspaceID, query: "?view=snoozed"})
	c.fail(t, "InboxService_UpdateInbox", request{token: owner, params: workspaceID, body: `{"notificationIds":["other"],"snooze":{}}`}, 400, "VALIDATION_FAILED", "notificationIds")
	// Reminders about a comment, one of which arrives.
	remarked, _ := c.ok(t, "CommentService_CreateComment", request{token: guestToken, params: toldID, body: `{"body":"Soon"}`})
	reminding := request{token: guestToken, params: workspaceID, body: `{"note":"Ask","localTime":"2999-01-01T09:00","timeZone":"Asia/Jakarta","source":{"itemId":"` + toldID[1] +
		`","commentId":"` + field(t, remarked, "id") + `"}}`}
	due, _ := c.ok(t, "ReminderService_CreateReminder", reminding)
	reminded, _ := c.ok(t, "ReminderService_CreateReminder", reminding)
	c.fail(t, "ReminderService_CreateReminder", request{token: guestToken, params: workspaceID}, 400, "VALIDATION_FAILED", "localTime", "timeZone")
	reminderID := []string{workspaceID[0], field(t, reminded, "id")}
	c.ok(t, "ReminderService_ListReminders", request{token: guestToken, params: workspaceID, query: "?limit=1"})
	c.fail(t, "ReminderService_ListReminders", request{token: guestToken, params: workspaceID, query: "?cursor=other"}, 400, "VALIDATION_FAILED", "cursor")
	c.ok(t, "ReminderService_UpdateReminder", request{token: guestToken, params: reminderID, body: `{"note":"","localTime":"2999-01-02T09:00","timeZone":"UTC","source":{}}`})
	c.fail(t, "ReminderService_UpdateReminder", request{token: owner, params: reminderID, body: `{"note":"Mine"}`}, 404, "NOT_FOUND")
	c.ok(t, "ReminderService_CancelReminder", request{token: guestToken, params: reminderID})
	state.MakeReminderDue(t, field(t, due, "id"))
	support.Poll(t, 30*time.Second, "the reminder", func() bool {
		arrived, _ := c.ok(t, "InboxService_ListInboxEntries", request{token: guestToken, params: workspaceID, query: "?view=reminders"})
		return len(arrived.(map[string]any)["items"].([]any)) == 1
	})
	c.fail(t, "ReminderService_CancelReminder", request{token: guestToken, params: []string{workspaceID[0], field(t, due, "id")}}, 409, "REMINDER_DELIVERED")
	c.ok(t, "NotificationSettingsService_GetNotificationSettings", request{token: owner, params: workspaceID})
	c.fail(t, "NotificationSettingsService_GetNotificationSettings", request{token: owner, params: []string{unknown}}, 404, "NOT_FOUND")
	c.ok(t, "NotificationSettingsService_UpdateNotificationSettings", request{token: owner, params: workspaceID,
		body: `{"events":[{"event":"mentions","inbox":true,"email":"daily","push":"immediate"}],"quietHours":{"hours":{"from":"22:00","until":"07:00"}},"digestHour":9,"timeZone":"Asia/Jakarta"}`})
	c.fail(t, "NotificationSettingsService_UpdateNotificationSettings", request{token: owner, params: workspaceID, body: `{"digestHour":24}`}, 400, "VALIDATION_FAILED", "digestHour")
	c.ok(t, "NotificationSettingsService_ReplaceProjectNotificationSettings", request{token: owner, params: []string{workspaceID[0], field(t, told, "projectId")},
		body: `{"events":[{"event":"mentions","inbox":false,"email":"off","push":"off"}]}`})
	c.fail(t, "NotificationSettingsService_ReplaceProjectNotificationSettings", request{token: owner, params: []string{workspaceID[0], unknown}, body: `{"events":[]}`}, 404, "NOT_FOUND")
	c.fail(t, "UserService_DeleteUser", request{token: admin, params: []string{field(t, guest, "id")}}, 409, "WORKSPACE_OWNER_PROTECTED")
	c.ok(t, "RoleService_DeleteRole", request{token: admin, params: roleID})

	for name := range operations {
		// testInvitationResponses calls these in local mail mode.
		if !c.called[name] && !strings.HasPrefix(name, "InvitationService_") {
			t.Errorf("%s was never called successfully", name)
		}
	}
}

// testInvitationResponses calls every operation on invitations, which need a
// server without mail. That server stops with t, before its worker could take
// the mail of the next one.
func testInvitationResponses(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"MAIL_MODE=local", "SMTP_ADDR="}, generousLimits...)...)
	c := &apiClient{base: "http://" + addr, called: map[string]bool{}}
	login, _ := c.ok(t, "AuthService_Login", request{body: adminLogin})
	admin := field(t, login, "accessToken")
	invite := request{token: admin, body: `{"email":"contract-invited@example.test"}`}

	c.ok(t, "InvitationService_IssueInvitation", invite)
	reply, _ := c.ok(t, "InvitationService_IssueInvitation", invite)
	acceptance := request{body: `{"token":"` + field(t, reply, "token") + `","name":"Invited","password":"first-password"}`}
	c.ok(t, "InvitationService_AcceptInvitation", acceptance)
	c.fail(t, "InvitationService_AcceptInvitation", acceptance, 400, "AUTH_INVALID_TOKEN")
	c.fail(t, "InvitationService_AcceptInvitation", request{}, 400, "VALIDATION_FAILED", "name", "password", "token")
	c.fail(t, "InvitationService_IssueInvitation", invite, 409, "USER_EMAIL_TAKEN")
	c.fail(t, "InvitationService_IssueInvitation", request{token: admin, body: `{"email":"nobody"}`}, 400, "VALIDATION_FAILED", "email")

	reply, _ = c.ok(t, "InvitationService_IssueInvitation", request{token: admin, body: `{"email":"contract-open@example.test"}`})
	open := request{token: admin, params: []string{field(t, reply.(map[string]any)["invitation"], "id")}}
	c.ok(t, "InvitationService_RevokeInvitation", open)
	c.fail(t, "InvitationService_RevokeInvitation", open, 404, "NOT_FOUND")
	c.fail(t, "InvitationService_RevokeInvitation", request{token: admin, params: []string{"not-a-uuid"}}, 400, "BAD_REQUEST")
	// The page holds a replaced, an accepted and a revoked invitation.
	c.ok(t, "InvitationService_ListInvitations", request{token: admin, query: "?page=1&limit=3"})
	c.fail(t, "InvitationService_ListInvitations", request{token: admin, query: "?limit=101&page=0"}, 400, "VALIDATION_FAILED", "limit", "page")
	for name := range operations {
		if strings.HasPrefix(name, "InvitationService_") && !c.called[name] {
			t.Errorf("%s was never called successfully", name)
		}
	}
}

// mailedToken waits for the mail to address that links to the web page at
// path and returns the token from its link.
func mailedToken(t *testing.T, inbox, address, path string) string {
	t.Helper()
	link := regexp.MustCompile(regexp.QuoteMeta(path) + `\?token=([\w-]+)`)
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		_, body := send(t, "GET", inbox+"/api/v1/search?query="+url.QueryEscape("to:"+address), "")
		var found struct{ Messages []struct{ ID string } }
		if err := json.Unmarshal(body, &found); err != nil {
			t.Fatal(err)
		}
		for _, summary := range found.Messages {
			_, body := send(t, "GET", inbox+"/api/v1/message/"+summary.ID, "")
			var message struct{ Text string }
			if err := json.Unmarshal(body, &message); err != nil {
				t.Fatal(err)
			}
			if match := link.FindStringSubmatch(message.Text); match != nil {
				return match[1]
			}
		}
	}
	t.Fatalf("no mail to %s links to %s", address, path)
	return ""
}

// description is the part of an OpenAPI 2 document client generators read.
type description struct {
	Swagger             string
	Security            []map[string][]string
	SecurityDefinitions map[string]struct{ Type, In, Name string }
	Definitions         map[string]schema
	Paths               map[string]map[string]struct {
		OperationID string
		Security    *[]map[string][]string
		Parameters  []parameter
		Responses   map[string]struct {
			Description string
			Schema      *schema
			Headers     map[string]struct{ Type string }
		}
	}
}

type parameter struct {
	Name, In, Type, Format string
	Required               bool
	Schema                 *schema
}

type schema struct {
	Ref          string `json:"$ref"`
	Type, Format string
	Nullable     bool `json:"x-nullable"`
	Enum         []string
	Items        *schema
	Properties   map[string]schema
	Required     []string
	// AdditionalProperties describes the values under keys that clients choose.
	AdditionalProperties *schema
}

func testDescription(t *testing.T, base string) {
	res, body := send(t, "GET", base+"/openapi.json", "")
	expect(t, res, body, 200, "")
	var doc description
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Swagger != "2.0" {
		t.Errorf("swagger = %q, want 2.0", doc.Swagger)
	}
	if got := doc.SecurityDefinitions["bearer"]; got.Type != "apiKey" || got.In != "header" || got.Name != "Authorization" {
		t.Errorf("bearer security = %+v, want the Authorization header", got)
	}
	published := map[string]bool{}
	for path, methods := range doc.Paths {
		for method, got := range methods {
			published[got.OperationID] = true
			want, ok := operations[got.OperationID]
			if !ok {
				t.Errorf("%s %s (%s) is published but missing from operations", method, path, got.OperationID)
				continue
			}
			t.Run(got.OperationID, func(t *testing.T) {
				if strings.ToUpper(method) != want.method || path != want.path {
					t.Errorf("published at %s %s, want %s %s", method, path, want.method, want.path)
				}
				security := doc.Security
				if got.Security != nil {
					security = *got.Security
				}
				if _, bearer := slices.Concat(security, []map[string][]string{{}})[0]["bearer"]; bearer == want.public || len(security) > 1 {
					t.Errorf("security = %v, want public %t", security, want.public)
				}
				checkParameters(t, doc, got.Parameters, want)

				success := strconv.Itoa(want.status)
				if statuses := slices.Sorted(maps.Keys(got.Responses)); !slices.Equal(statuses, []string{success, "default"}) {
					t.Fatalf("responses = %v, want %s and default", statuses, success)
				}
				reply, failure := got.Responses[success], got.Responses["default"]
				if reply.Description == "" || failure.Description == "" {
					t.Error("a response has no description")
				}
				if _, ok := reply.Headers["Set-Cookie"]; ok != want.cookie {
					t.Errorf("Set-Cookie described = %t, want %t", ok, want.cookie)
				}
				if failure.Schema == nil {
					t.Error("errors have no schema")
				} else if err := doc.check("error", *failure.Schema, *problem); err != nil {
					t.Error(err)
				}
				switch {
				case (reply.Schema == nil) != (want.reply == nil):
					t.Errorf("reply schema = %+v, want %+v", reply.Schema, want.reply)
				case want.reply != nil:
					if err := doc.check("reply", *reply.Schema, *want.reply); err != nil {
						t.Error(err)
					}
				}
			})
		}
	}
	for name := range operations {
		if !published[name] {
			t.Errorf("%s is not published", name)
		}
	}
}

func checkParameters(t *testing.T, doc description, got []parameter, want operation) {
	t.Helper()
	expected := map[string]bool{}
	for _, segment := range strings.Split(want.path, "/") {
		if name, ok := strings.CutPrefix(segment, "{"); ok {
			expected["path "+strings.TrimSuffix(name, "}")] = true
		}
	}
	for name := range want.query {
		expected["query "+name] = true
	}
	if want.request != nil {
		expected["body body"] = true
	}
	for _, param := range got {
		key := param.In + " " + param.Name
		if !expected[key] {
			t.Errorf("unexpected %s parameter", key)
		}
		delete(expected, key)
		switch param.In {
		case "path":
			format := "uuid"
			if param.Name == "identityType" || param.Name == "slug" || param.Name == "identifier" || param.Name == "key" || param.Name == "reaction" {
				format = ""
			}
			if !param.Required || param.Type != "string" || param.Format != format {
				t.Errorf("%s = %+v, want a required string with format %q", key, param, format)
			}
		case "query":
			if value := want.query[param.Name]; param.Required != want.queryRequired || param.Type != value.kind || param.Format != value.format && value.format != "" {
				t.Errorf("%s = %+v, want a %s with required %t", key, param, value.kind, want.queryRequired)
			}
		case "body":
			if want.request == nil || param.Schema == nil {
				continue
			}
			// An absent body counts as {}, so it suffices without required fields.
			mandatory := false
			for name := range want.request.fields {
				mandatory = mandatory || !strings.HasSuffix(name, "?")
			}
			if param.Required != mandatory {
				t.Errorf("body required = %t, want %t", param.Required, mandatory)
			}
			if err := doc.check("request", *param.Schema, *want.request); err != nil {
				t.Error(err)
			}
		}
	}
	for key := range expected {
		t.Errorf("%s parameter is not published", key)
	}
}

// check reports how a published schema differs from want.
func (d description) check(at string, got schema, want shape) error {
	if want.again != "" {
		if got.Ref != "#/definitions/"+want.again {
			return fmt.Errorf("%s refers to %q, want %s", at, got.Ref, want.again)
		}
		return nil
	}
	for range 5 {
		if got.Ref == "" {
			break
		}
		resolved, ok := d.Definitions[strings.TrimPrefix(got.Ref, "#/definitions/")]
		if !ok {
			return fmt.Errorf("%s: unresolved reference %s", at, got.Ref)
		}
		got = resolved
	}
	if got.Type != want.kind || want.format != "" && got.Format != want.format || got.Nullable != want.nullable {
		return fmt.Errorf("%s is %s %q nullable=%t, want %s %q nullable=%t", at, got.Type, got.Format, got.Nullable, want.kind, want.format, want.nullable)
	}
	if !slices.Equal(slices.Sorted(slices.Values(got.Enum)), slices.Sorted(slices.Values(want.enum))) {
		return fmt.Errorf("%s allows %v, want %v", at, got.Enum, want.enum)
	}
	if want.kind == "array" {
		if got.Items == nil {
			return fmt.Errorf("%s has no items", at)
		}
		return d.check(at+"[]", *got.Items, *want.items)
	}
	if (got.AdditionalProperties != nil) != (want.values != nil) {
		return fmt.Errorf("%s accepts keys of the client = %t, want %t", at, got.AdditionalProperties != nil, want.values != nil)
	}
	if want.values != nil {
		return d.check(at+"{}", *got.AdditionalProperties, *want.values)
	}
	var errs []error
	expected := map[string]bool{}
	for key, field := range want.fields {
		name, optional := strings.CutSuffix(key, "?")
		expected[name] = true
		property, ok := got.Properties[name]
		if !ok {
			errs = append(errs, fmt.Errorf("%s.%s is not published", at, name))
			continue
		}
		if slices.Contains(got.Required, name) == optional {
			errs = append(errs, fmt.Errorf("%s.%s optional = %t, want %t", at, name, !optional, optional))
		}
		errs = append(errs, d.check(at+"."+name, property, field))
	}
	for name := range got.Properties {
		if !expected[name] {
			errs = append(errs, fmt.Errorf("%s.%s is unexpected", at, name))
		}
	}
	return errors.Join(errs...)
}

// testPageCommentContract discusses a page of its own with every operation of PageCommentService.
func testPageCommentContract(t *testing.T, c *apiClient, s team, owner, assigneeID, projectID, listID string) {
	const unknown = "0193f0a1-0000-7000-8000-000000000001"
	created, _ := c.ok(t, "PageService_CreatePage", request{token: owner, params: []string{s.w.ID}, body: `{"title":"Discussed","parentKind":"project","parentId":"` + projectID + `"}`})
	page := []string{s.w.ID, field(t, created, "id")}
	editor := s.openEditor(t, c.base, owner, wikiPage{ID: page[1]})
	editor.save(t, paragraph("Selected words"))
	selection := `"passage":` + editor.selection(t, spot{0, 0}, spot{0, 8})
	commenting := request{token: owner, params: page, body: `{"body":"[@Me](mention:` + assigneeID + `)",` + selection + `}`}
	c.fail(t, "PageCommentService_CreatePageComment", request{token: owner, params: page}, 400, "VALIDATION_FAILED", "body")
	c.fail(t, "PageCommentService_CreatePageComment", request{token: owner, params: page, body: `{"body":"no","passage":{"start":"AAAA","end":"AAAA"}}`}, 400, "VALIDATION_FAILED", "passage")
	c.fail(t, "PageCommentService_CreatePageComment", request{token: owner, params: []string{s.w.ID, unknown}, body: commenting.body}, 404, "NOT_FOUND")
	commented, _ := c.ok(t, "PageCommentService_CreatePageComment", commenting)
	comment := append(slices.Clone(page), field(t, commented, "id"))
	c.ok(t, "PageCommentService_CreatePageComment", request{token: owner, params: page, body: `{"body":"Yes","threadId":"` + comment[2] + `"}`})
	c.ok(t, "PageCommentService_CreatePageComment", commenting)
	revising := request{token: owner, params: comment, body: `{"updatedAt":"` + field(t, commented, "updatedAt") + `","body":"Ready"}`}
	c.ok(t, "PageCommentService_UpdatePageComment", revising)
	c.fail(t, "PageCommentService_UpdatePageComment", revising, 409, "COMMENT_CHANGED")
	reaction := append(slices.Clone(comment), "heart")
	c.ok(t, "PageCommentService_AddPageCommentReaction", request{token: owner, params: reaction})
	c.ok(t, "PageCommentService_PinPageCommentThread", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_ResolvePageCommentThread", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_ListPageCommentThreads", request{token: owner, params: page, query: "?limit=1"})
	c.fail(t, "PageCommentService_ListPageCommentThreads", request{token: owner, params: page, query: "?limit=0"}, 400, "VALIDATION_FAILED", "limit")
	c.ok(t, "PageCommentService_AssignPageComment", request{token: owner, params: comment, body: `{"userId":"` + assigneeID + `"}`})
	c.fail(t, "PageCommentService_AssignPageComment", request{token: owner, params: comment, body: `{"userId":"` + unknown + `"}`}, 400, "VALIDATION_FAILED", "userId")
	c.ok(t, "PageCommentService_CompletePageCommentAssignment", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_ReopenPageCommentAssignment", request{token: owner, params: comment})
	planning := `"conversionKey":"` + unknown + `","listId":"` + listID + `","title":"From a page"`
	c.fail(t, "PageCommentService_ConvertPageComment", request{token: owner, params: comment}, 400, "VALIDATION_FAILED", "conversionKey", "listId", "title")
	c.ok(t, "PageCommentService_ConvertPageComment", request{token: owner, params: comment, body: "{" + planning + "}"})
	c.fail(t, "PageCommentService_CreatePageWorkItem", request{token: owner, params: page, body: "{" + planning + "}"}, 400, "VALIDATION_FAILED", "passage")
	c.ok(t, "PageCommentService_CreatePageWorkItem", request{token: owner, params: page, body: "{" + planning + "," + selection + "}"})
	c.ok(t, "PageCommentService_GetPageCommentThread", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_ListPageCommentReplies", request{token: owner, params: comment, query: "?limit=1"})
	c.ok(t, "PageCommentService_GetPagePassage", request{token: owner, params: comment})
	c.fail(t, "PageCommentService_GetPagePassage", request{token: owner, params: append(slices.Clone(page), unknown)}, 404, "NOT_FOUND")
	c.ok(t, "PageCommentService_UnassignPageComment", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_RemovePageCommentReaction", request{token: owner, params: reaction})
	c.ok(t, "PageCommentService_ReopenPageCommentThread", request{token: owner, params: comment})
	c.ok(t, "PageCommentService_UnpinPageCommentThread", request{token: owner, params: comment})
	reminded, _ := c.ok(t, "ReminderService_CreateReminder", request{token: owner, params: page[:1], body: `{` + at("2031-05-01T09:00", "UTC") + `,"source":{"pageId":"` + page[1] + `","commentId":"` + comment[2] + `"}}`})
	c.ok(t, "ReminderService_CancelReminder", request{token: owner, params: []string{s.w.ID, field(t, reminded, "id")}})
	c.ok(t, "PageCommentService_DeletePageComment", request{token: owner, params: comment})
	c.fail(t, "PageCommentService_DeletePageComment", request{token: owner, params: comment}, 404, "NOT_FOUND")
	c.ok(t, "PageCommentService_GetPageSubscription", request{token: owner, params: page})
	c.ok(t, "PageCommentService_UnfollowPage", request{token: owner, params: page})
	c.ok(t, "PageCommentService_FollowPage", request{token: owner, params: page})
	c.fail(t, "PageCommentService_FollowPage", request{token: owner, params: []string{s.w.ID, unknown}}, 404, "NOT_FOUND")
}

// publishIntake calls every operation of the form that params name, which requires a file, for people without an
// account. answer is what the form asks for, as members of a JSON object.
func (c *apiClient) publishIntake(t *testing.T, admin, owner string, params []string, answer string) {
	t.Helper()
	form := request{token: owner, params: params}
	c.fail(t, "IntakeFormService_PublishIntakeForm", form, 409, "PUBLIC_SHARING_DISABLED")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":true}`})
	published, _ := c.ok(t, "IntakeFormService_PublishIntakeForm", form)
	c.ok(t, "IntakeFormService_ListIntakeFormPublications", form)
	link := `{"token":"` + field(t, published.(map[string]any)["publication"], "token") + `"`
	c.ok(t, "PublicIntakeService_ReadPublicIntakeForm", request{body: link + "}"})
	c.fail(t, "PublicIntakeService_ReadPublicIntakeForm", request{}, 404, "NOT_FOUND")
	keyed := link + `,"requestKey":"` + uuid.NewString() + `"`
	asking := keyed + `,"title":"Broken","answers":{` + answer + `}`
	c.fail(t, "PublicIntakeService_SubmitPublicIntakeForm", request{}, 400, "VALIDATION_FAILED", "requestKey", "title")
	c.fail(t, "PublicIntakeService_SubmitPublicIntakeForm", request{body: asking + "}"}, 409, "INTAKE_ATTACHMENT_REQUIRED")
	begun, _ := c.ok(t, "PublicIntakeService_SubmitPublicIntakeForm", request{body: asking + `,"withAttachments":true}`})
	draft := `,"draftToken":"` + field(t, begun, "draftToken") + `"`
	c.fail(t, "PublicIntakeService_FinishPublicIntakeRequest", request{}, 400, "VALIDATION_FAILED", "requestKey")
	c.fail(t, "PublicIntakeService_FinishPublicIntakeRequest", request{body: keyed + draft + "}"}, 409, "INTAKE_ATTACHMENT_REQUIRED")
	c.fail(t, "PublicIntakeService_CreatePublicIntakeUpload", request{body: link + draft + "}"}, 400, "VALIDATION_FAILED", "contentType", "name", "sizeBytes")
	taken, _ := c.ok(t, "PublicIntakeService_CreatePublicIntakeUpload", request{body: link + draft + "," + strings.TrimPrefix(attachmentBody("trace.txt", "text/plain", 5), "{")})
	file := request{body: link + draft + `,"id":"` + field(t, taken, "id") + `"}`}
	c.fail(t, "PublicIntakeService_ConfirmPublicIntakeUpload", request{}, 400, "VALIDATION_FAILED", "id")
	c.fail(t, "PublicIntakeService_ConfirmPublicIntakeUpload", file, 409, "ATTACHMENT_NOT_UPLOADED")
	(upload{URL: field(t, taken, "url"), Headers: map[string]string{"Content-Type": "text/plain"}}).send(t, "trace")
	c.ok(t, "PublicIntakeService_ConfirmPublicIntakeUpload", file)
	c.ok(t, "PublicIntakeService_FinishPublicIntakeRequest", request{body: keyed + draft + "}"})
	c.ok(t, "IntakeRequestService_ListIntakeRequests", request{token: owner, params: params[:2], query: "?query=broken"})
	c.ok(t, "IntakeFormService_WithdrawIntakeForm", form)
	c.fail(t, "IntakeFormService_ListIntakeFormPublications", request{token: owner, params: append(slices.Clone(params[:2]), unknownID)}, 404, "NOT_FOUND")
	c.ok(t, "SettingsService_UpdatePublicSharing", request{token: admin, body: `{"enabled":false}`})
}

// reviewIntake calls every operation of the review of the request that params name, and of the triage statuses.
func (c *apiClient) reviewIntake(t *testing.T, owner, workspaceID string, reportedID []string) {
	t.Helper()
	deciding := func(body string) request {
		t.Helper()
		seen, _ := c.ok(t, "IntakeRequestService_GetIntakeRequest", request{token: owner, params: reportedID})
		return request{token: owner, params: reportedID, body: `{"updatedAt":"` + field(t, seen, "updatedAt") + `"` + body + `}`}
	}
	c.ok(t, "IntakeReviewService_TriageIntakeRequest", deciding(`,"status":"needs_information","message":"Which?"`))
	c.fail(t, "IntakeReviewService_TriageIntakeRequest", request{token: owner, params: reportedID}, 400, "VALIDATION_FAILED", "status", "updatedAt")
	c.fail(t, "IntakeReviewService_TriageIntakeRequest", deciding(`,"status":"needs_information","message":"Which?"`), 409, "INTAKE_TRANSITION_NOT_ALLOWED")
	c.fail(t, "IntakeReviewService_TriageIntakeRequest", deciding(`,"status":"duplicate","duplicateRequestId":"`+reportedID[1]+`"`), 409, "INTAKE_DUPLICATE_CYCLE")
	c.ok(t, "IntakeReviewService_CreateIntakeMessage", request{token: owner, params: reportedID, body: `{"body":"This one"}`})
	c.fail(t, "IntakeReviewService_CreateIntakeMessage", request{token: owner, params: reportedID}, 400, "VALIDATION_FAILED", "body")
	c.ok(t, "IntakeReviewService_ListIntakeMessages", request{token: owner, params: reportedID, query: "?page=1&limit=1"})
	stale := deciding(`,"status":"snoozed","snoozedUntil":"2040-01-01T00:00:00Z"`)
	c.ok(t, "IntakeReviewService_TriageIntakeRequest", stale)
	c.fail(t, "IntakeReviewService_TriageIntakeRequest", stale, 409, "INTAKE_REQUEST_CHANGED")
	c.ok(t, "IntakeReviewService_TriageIntakeRequest", deciding(`,"status":"under_review"`))
	c.fail(t, "IntakeReviewService_AcceptIntakeRequest", request{token: owner, params: reportedID}, 400, "VALIDATION_FAILED", "updatedAt")
	became, _ := c.ok(t, "IntakeReviewService_AcceptIntakeRequest", deciding(""))
	c.ok(t, "WorkItemService_GetWorkItem", request{token: owner, params: []string{workspaceID, field(t, became.(map[string]any)["request"].(map[string]any)["workItem"], "id")}})
	c.ok(t, "IntakeReviewService_ListIntakeHistory", request{token: owner, params: reportedID})
	triaged, _ := c.ok(t, "TriageStatusService_ListTriageStatuses", request{token: owner, params: []string{workspaceID}})
	triageOrder := []string{}
	for _, status := range triaged.([]any) {
		triageOrder = append(triageOrder, field(t, status, "id"))
	}
	renaming := request{token: owner, params: []string{workspaceID, triageOrder[0]}, body: `{"updatedAt":"` + field(t, triaged.([]any)[0], "updatedAt") + `","name":"New","color":"#000000"}`}
	c.ok(t, "TriageStatusService_UpdateTriageStatus", renaming)
	c.fail(t, "TriageStatusService_UpdateTriageStatus", renaming, 409, "TRIAGE_STATUS_CHANGED")
	reversed := slices.Clone(triageOrder)
	slices.Reverse(reversed)
	arranging := request{token: owner, params: []string{workspaceID}, body: orderBody(reversed, triageOrder)}
	c.ok(t, "TriageStatusService_ArrangeTriageStatuses", arranging)
	c.fail(t, "TriageStatusService_ArrangeTriageStatuses", arranging, 409, "TRIAGE_STATUS_CHANGED")
}
