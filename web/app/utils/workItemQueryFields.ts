import type { CustomField, CustomFieldType } from "./customFields";
import type { ConditionOperator } from "./workItemExpressions";

/** What the values of a field are, and with that how they compare. A `moment` is a point in time. */
export type QueryKind =
  | "text"
  | "number"
  | "date"
  | "moment"
  | "flag"
  | "choice"
  | "person"
  | "work_item";

/** A field by which work items can be found, as `internal/biz/work_item_query_field.go` has it. */
export interface QueryField {
  key: string;
  kind: QueryKind;
  /** Whether a work item can be without a value. */
  canBeEmpty: boolean;
  canSort: boolean;
  canGroup: boolean;
  /** Absent for a standard field. */
  custom?: CustomField;
}

const KIND_OPERATORS: Record<QueryKind, readonly ConditionOperator[]> = {
  text: ["contains", "does_not_contain", "equals", "does_not_equal"],
  number: [
    "equals",
    "does_not_equal",
    "less_than",
    "less_than_or_equal",
    "greater_than",
    "greater_than_or_equal",
    "between",
  ],
  date: ["equals", "does_not_equal", "before", "after", "on_or_before", "on_or_after", "between"],
  moment: ["equals", "does_not_equal", "before", "after", "on_or_before", "on_or_after", "between"],
  flag: ["equals", "does_not_equal"],
  choice: ["is_any_of", "is_none_of"],
  person: ["is_any_of", "is_none_of"],
  work_item: ["is_any_of", "is_none_of"],
};

/** The standard fields, in the order in which the interface offers them. */
export const STANDARD_QUERY_FIELDS = [
  { key: "status", kind: "choice", canBeEmpty: false, canSort: true, canGroup: true },
  { key: "status.effect", kind: "choice", canBeEmpty: false, canSort: true, canGroup: true },
  { key: "assignees", kind: "person", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "primary_assignee", kind: "person", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "priority", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "type", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "labels", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "estimate", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "cycles", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "modules", kind: "choice", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "title", kind: "text", canBeEmpty: false, canSort: true, canGroup: false },
  { key: "description", kind: "text", canBeEmpty: true, canSort: false, canGroup: false },
  { key: "start_date", kind: "date", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "due_date", kind: "date", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "review_link", kind: "text", canBeEmpty: true, canSort: false, canGroup: false },
  { key: "project", kind: "choice", canBeEmpty: false, canSort: true, canGroup: true },
  { key: "list", kind: "choice", canBeEmpty: false, canSort: true, canGroup: true },
  { key: "parent", kind: "work_item", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "created_by", kind: "person", canBeEmpty: true, canSort: true, canGroup: true },
  { key: "created_at", kind: "moment", canBeEmpty: false, canSort: true, canGroup: false },
  { key: "updated_at", kind: "moment", canBeEmpty: false, canSort: true, canGroup: false },
] as const satisfies readonly QueryField[];
export type StandardQueryFieldKey = (typeof STANDARD_QUERY_FIELDS)[number]["key"];

/** The standard fields that everybody sees who may view the work item. Any other field needs a permission. */
export const OPEN_QUERY_FIELDS: readonly string[] = [
  "title",
  "status",
  "status.effect",
  "project",
  "list",
  "parent",
  "created_by",
  "created_at",
  "updated_at",
] satisfies StandardQueryFieldKey[];

/** The kinds of custom fields by which work items can be grouped: those with few values. */
const GROUPABLE_KINDS: readonly QueryKind[] = ["date", "flag", "choice", "person", "work_item"];

const CUSTOM_KINDS: Record<CustomFieldType, QueryKind> = {
  text: "text",
  long_text: "text",
  url: "text",
  email: "text",
  number: "number",
  currency: "number",
  percentage: "number",
  date: "date",
  date_time: "moment",
  checkbox: "flag",
  select: "choice",
  multi_select: "choice",
  user: "person",
  users: "person",
  work_items: "work_item",
};

export function toCustomQueryField(custom: CustomField): QueryField {
  return {
    key: custom.key,
    kind: CUSTOM_KINDS[custom.type],
    canBeEmpty: true,
    canSort: custom.type !== "long_text" && custom.type !== "url",
    canGroup: GROUPABLE_KINDS.includes(CUSTOM_KINDS[custom.type]),
    custom,
  };
}

export function listOperators({ kind, canBeEmpty }: QueryField): readonly ConditionOperator[] {
  return canBeEmpty ? [...KIND_OPERATORS[kind], "is_empty", "is_not_empty"] : KIND_OPERATORS[kind];
}
