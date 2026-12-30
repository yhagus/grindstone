import type { components } from "../generated/api";
import { rejectedFields } from "./api";
import { startFilter, toExpression } from "./workItemExpressions";
import type { WorkItemExpression } from "./workItemExpressions";
import { OPEN_QUERY_FIELDS } from "./workItemQueryFields";
import type { CatalogPermission, WorkspaceGrant, WorkspacePermission } from "./workspaceRoles";
import type { TreeEntry } from "./workspaceTree";

export type AutomationRule = components["schemas"]["v1AutomationRule"];
/** Where a rule belongs, or what it leaves out. It has neither an ID nor a name when the user cannot open it. */
export type AutomationRulePlace = components["schemas"]["v1AutomationRulePlace"];
export type AutomationDefinition = components["schemas"]["v1AutomationDefinition"];
/** What starts a rule. */
export type AutomationEvent = components["schemas"]["v1AutomationEvent"];
export type AutomationEventKind = AutomationEvent["kind"];
export type AutomationAction = components["schemas"]["v1AutomationAction"];
export type AutomationActionKind = AutomationAction["kind"];
/** One project, folder or list, as the API takes it. The workspace is none of them. */
export type AutomationBranch = components["schemas"]["v1AutomationBranch"];
/** The work items that a rule would act on now. */
export type AutomationMatches = components["schemas"]["v1AutomationMatches"];
/** What one rule would do about an event, and why. */
export type AutomationOutcome = components["schemas"]["PreviewAutomationEventResponseOutcome"];

/** One time that a rule was started by an event, as the lists have it. */
export type AutomationRun = components["schemas"]["v1AutomationRun"];
export type AutomationRunRule = components["schemas"]["AutomationRunRule"];
export type AutomationRunPage = components["schemas"]["v1AutomationRunPage"];
/** A run in full. */
export type AutomationRunDetails = components["schemas"]["v1AutomationRunDetails"];
/** What became of the action at the same position of the definition. */
export type AutomationRunAction = components["schemas"]["AutomationRunDetailsAction"];
export type AutomationRunAttempt = components["schemas"]["AutomationRunDetailsAttempt"];
export type AutomationRunCause = components["schemas"]["AutomationRunDetailsCause"];
/** Which rule made an entry, a comment or a notification, in which run, and who caused that. */
export type AutomationSource = components["schemas"]["v1AutomationSource"];

/** A rule or a work item whose runs somebody opens. */
export interface AutomationRunSubject {
  kind: "rule" | "work_item";
  id: string;
}

/** A place whose rules somebody opens. That of the whole workspace has the ID of the workspace. */
export interface AutomationPlace {
  kind: AutomationRulePlace["kind"];
  id: string;
}

/** Each of them lets a member see the rules of a place and those from above. */
export const AUTOMATION_READING_PERMISSIONS: readonly WorkspacePermission[] = [
  "automation.view",
  "automation.manage",
];

export const MOST_RULE_NAME = 100;
export const MOST_RULE_ACTIONS = 20;
/** How many places a rule can leave out. */
export const MOST_EXCLUSIONS = 100;
/** How many days after an event a rule can set the due date. */
export const LARGEST_DUE_DAYS = 3650;

/** Fields that change with something else or never, so that no rule can wait for them. */
const UNTRIGGERING_FIELDS: readonly string[] = [
  "status",
  "status.effect",
  "project",
  "list",
  "created_by",
  "created_at",
  "updated_at",
];

export function canStartRule(fieldKey: string): boolean {
  return !UNTRIGGERING_FIELDS.includes(fieldKey);
}

export function toBranch({ kind, id }: AutomationRulePlace): AutomationBranch {
  switch (kind) {
    case "project":
      return { projectId: id };
    case "folder":
      return { folderId: id };
    case "list":
      return { listId: id };
    case "workspace":
      return {};
  }
}

/** An action while somebody edits it. It keeps the input for each kind, so that nothing is lost on the way. */
export interface ActionDraft {
  id: string;
  kind: AutomationActionKind;
  userIds: readonly string[];
  text: string;
  /** What the user typed for the days. */
  days: string;
}

/** What users edit of a rule. */
export interface AutomationContent {
  name: string;
  trigger: AutomationEvent;
  filter: WorkItemExpression | undefined;
  actions: readonly ActionDraft[];
  /** Empty for the time zone of the project, or UTC for the workspace. */
  timeZone: string;
  grants: WorkspaceGrant[];
}

/** What the API refused last in a rule. `paths` are the positions in the `content` that it was about. */
export interface RefusedRule {
  content: AutomationContent;
  paths: readonly string[];
}

const VIEW_GRANT: WorkspaceGrant = { permission: "work_item.view", condition: "ALL", target: "" };

let actionCount = 0;

export function startAction(kind: AutomationActionKind): ActionDraft {
  actionCount += 1;
  return { id: `action-${actionCount}`, kind, userIds: [], text: "", days: "1" };
}

/** A new rule, with the one permission that every rule needs. */
export const EMPTY_RULE: AutomationContent = {
  name: "",
  trigger: { kind: "work_item.created" },
  filter: undefined,
  actions: [],
  timeZone: "",
  grants: [VIEW_GRANT],
};

/**
 * What there is to edit of a stored rule. The same rule always gives the same content, so that edits can be told
 * from it. A part that the API withholds starts empty, and nobody may send it.
 */
export function toContent({ name, definition, grants }: AutomationRule): AutomationContent {
  const { trigger, filter, actions = [], timeZone = "" } = definition ?? {};
  return {
    name,
    trigger: trigger ? toEvent(trigger) : EMPTY_RULE.trigger,
    filter: toExpression(startFilter(filter)),
    actions: actions.map(({ kind, userIds = [], text = "", days }, index) => ({
      id: `stored-${index}`,
      kind,
      userIds,
      text,
      days: String(days ?? 1),
    })),
    timeZone,
    grants: arrangeGrants(grants),
  };
}

/** The event with only what its kind needs. */
export function toEvent({
  kind,
  fromStatusId,
  toStatusId,
  field,
}: AutomationEvent): AutomationEvent {
  switch (kind) {
    case "webhook.received":
    case "work_item.created":
      return { kind };
    case "status.entered":
      return {
        kind,
        ...(toStatusId && { toStatusId }),
        ...(fromStatusId && { fromStatusId }),
      };
    case "field.changed":
      return { kind, ...(field && { field }) };
  }
}

/** Whether the event has what its kind needs. */
export function isCompleteEvent({ kind, toStatusId, field }: AutomationEvent): boolean {
  if (kind === "status.entered") return Boolean(toStatusId);
  return kind !== "field.changed" || Boolean(field);
}

/** The days of a due date, or `undefined` for a text that the API would refuse. */
function readDueDays(text: string): number | undefined {
  const days = Number(text);
  const isPossible =
    text.trim() !== "" && Number.isInteger(days) && days >= 0 && days <= LARGEST_DUE_DAYS;
  return isPossible ? days : undefined;
}

/** Whether the action has what its kind needs. */
export function isCompleteAction({ kind, userIds, text, days }: ActionDraft): boolean {
  switch (kind) {
    case "assign":
    case "notify":
      return userIds.length > 0;
    case "comment":
      return text.trim() !== "";
    case "set_due_date":
      return readDueDays(days) !== undefined;
  }
}

/** The action as the API takes it. What is missing is left out, and the API then names its position. */
function toAction({ kind, userIds, text, days }: ActionDraft): AutomationAction {
  switch (kind) {
    case "assign":
    case "notify":
      return { kind, userIds: [...userIds] };
    case "comment":
      return text.trim() === "" ? { kind } : { kind, text };
    case "set_due_date":
      return { kind, days: readDueDays(days) };
  }
}

export function toDefinition(content: AutomationContent): AutomationDefinition {
  const { trigger, filter, actions, timeZone } = content;
  return { trigger, filter, actions: actions.map(toAction), timeZone };
}

/** Whether the edits are about what the rule does, which the API replaces as a whole. */
export function editsDefinition(edits: Partial<AutomationContent>): boolean {
  return "trigger" in edits || "filter" in edits || "actions" in edits || "timeZone" in edits;
}

/** What a rule can be permitted. Narrower conditions never hold for an automation identity. */
export const AUTOMATION_PERMISSIONS: readonly CatalogPermission[] = [
  {
    name: "work_item.view",
    group: "work_item",
    target: "NONE",
    conditions: ["ALL"],
    available: true,
  },
  {
    name: "work_item.view_field",
    group: "work_item",
    target: "OPTIONAL",
    conditions: ["ALL"],
    available: true,
  },
  {
    name: "work_item.edit_field",
    group: "work_item",
    target: "OPTIONAL",
    conditions: ["ALL"],
    available: true,
  },
  {
    name: "comment.create",
    group: "comment",
    target: "NONE",
    conditions: ["ALL"],
    available: true,
  },
];

/** The grants in the order in which the interface has them, so that the same ones always look alike. */
export function arrangeGrants(grants: readonly WorkspaceGrant[]): WorkspaceGrant[] {
  return AUTOMATION_PERMISSIONS.flatMap(({ name }) =>
    grants.filter(({ permission }) => permission === name),
  );
}

/** The permission to edit a field, with a view of the one that the API judges together with it. */
function editingGrants(fieldKey: string, counterpartKey: string): WorkspaceGrant[] {
  return [
    { permission: "work_item.edit_field", condition: "ALL", target: fieldKey },
    { permission: "work_item.view_field", condition: "ALL", target: counterpartKey },
  ];
}

function viewingGrants(fieldKey: string): WorkspaceGrant[] {
  if (fieldKey === "" || OPEN_QUERY_FIELDS.includes(fieldKey)) return [];
  return [{ permission: "work_item.view_field", condition: "ALL", target: fieldKey }];
}

export function listActionGrants({ kind }: Pick<ActionDraft, "kind">): WorkspaceGrant[] {
  switch (kind) {
    case "assign":
      return editingGrants("assignees", "primary_assignee");
    case "set_due_date":
      return editingGrants("due_date", "start_date");
    case "comment":
      return [{ permission: "comment.create", condition: "ALL", target: "" }];
    case "notify":
      return [];
  }
}

/** Whether a description of the action has the names of people. */
export function namesPeople({ kind }: Pick<AutomationAction, "kind">): boolean {
  return kind === "assign" || kind === "notify";
}

function listFilterFields({ all, any, condition }: WorkItemExpression): string[] {
  if (condition) return [condition.field];
  return (all ?? any ?? []).flatMap(listFilterFields);
}

function covers(held: readonly WorkspaceGrant[], { permission, target }: WorkspaceGrant): boolean {
  return held.some(
    (grant) => grant.permission === permission && (grant.target === "" || grant.target === target),
  );
}

/** Those of `needed` that `held` does not cover, each once. */
export function withoutHeldGrants(
  needed: readonly WorkspaceGrant[],
  held: readonly WorkspaceGrant[],
): WorkspaceGrant[] {
  return needed.reduce<WorkspaceGrant[]>(
    (missing, grant) => (covers([...held, ...missing], grant) ? missing : [...missing, grant]),
    [],
  );
}

/** The permissions that the rule needs for what it does and does not have, as `internal/biz/automation_check.go` asks. */
export function listMissingGrants({
  trigger,
  filter,
  actions,
  grants,
}: AutomationContent): WorkspaceGrant[] {
  const needed = [
    VIEW_GRANT,
    ...viewingGrants(trigger.field ?? ""),
    ...(filter ? listFilterFields(filter).flatMap(viewingGrants) : []),
    ...actions.flatMap(listActionGrants),
  ];
  return withoutHeldGrants(needed, grants);
}

/** What the API refused in an action: the whole one, or people in it by their places. */
export interface ActionProblem {
  index: number;
  personIndex?: number;
}

/** The refused parts of a rule by its fields in the interface. */
export interface RuleProblems {
  name: boolean;
  /** The member of the trigger, or an empty text for the whole one. */
  trigger: readonly string[];
  /** Paths within the filter, see `locateProblem()`. */
  filter: readonly string[];
  /** Whether there are none, or too many. */
  actionCount: boolean;
  actions: readonly ActionProblem[];
  timeZone: boolean;
  grants: boolean;
  exclusions: boolean;
}

/** Sorts positions such as `definition.filter.all.0.condition.field`, from a refusal or the `problems` of a rule. */
export function readRuleProblems(paths: readonly string[]): RuleProblems {
  // The preview of a draft has its filter outside of any definition.
  const steps = paths.map((path) => path.replace(/^definition\./, "").split("."));
  const below = (part: string): string[][] =>
    steps.filter(([first]) => first === part).map((path) => path.slice(1));
  const actions = below("actions");
  return {
    name: below("name").length > 0,
    trigger: below("trigger").map(([member = ""]) => member),
    filter: below("filter").map((path) => path.join(".")),
    actionCount: actions.some((path) => path.length === 0),
    actions: actions
      .filter((path) => path.length > 0)
      .map(([index, member, person]) => ({
        index: Number(index),
        personIndex: member === "userIds" && person !== undefined ? Number(person) : undefined,
      })),
    timeZone: below("timeZone").length > 0,
    grants: below("grants").length > 0,
    exclusions: below("exclusions").length > 0,
  };
}

/** The refusal of `content`, when the API said what is wrong with its parts. */
export function readRefusedRule(
  error: unknown,
  content: AutomationContent,
): RefusedRule | undefined {
  const paths = rejectedFields(error);
  return paths.length > 0 ? { content, paths } : undefined;
}

/** The address at which somebody writes a new rule for the place. */
export function toRuleCreation(slug: string, { kind, id }: AutomationPlace): string {
  const path = `/${slug}/automation/new`;
  return kind === "workspace" ? path : `${path}?${kind}=${id}`;
}

/** The address of a rule. A deleted one still has its runs there. */
export function toRulePath(slug: string, ruleId: string): string {
  return `/${slug}/automation/${ruleId}`;
}

export function toRunPath(slug: string, runId: string): string {
  return `/${slug}/automation/runs/${runId}`;
}

/** Whether to offer the rules of a folder or list. The API checks every request itself. */
export function canReadAutomation({ permissions }: TreeEntry): boolean {
  return AUTOMATION_READING_PERMISSIONS.some((permission) => permissions.includes(permission));
}
