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
  { key: "status", kind: "choice", canBeEmpty: false, canSort: true },
  { key: "status.effect", kind: "choice", canBeEmpty: false, canSort: true },
  { key: "assignees", kind: "person", canBeEmpty: true, canSort: true },
  { key: "primary_assignee", kind: "person", canBeEmpty: true, canSort: true },
  { key: "priority", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "type", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "labels", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "estimate", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "cycles", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "modules", kind: "choice", canBeEmpty: true, canSort: true },
  { key: "title", kind: "text", canBeEmpty: false, canSort: true },
  { key: "description", kind: "text", canBeEmpty: true, canSort: false },
  { key: "start_date", kind: "date", canBeEmpty: true, canSort: true },
  { key: "due_date", kind: "date", canBeEmpty: true, canSort: true },
  { key: "review_link", kind: "text", canBeEmpty: true, canSort: false },
  { key: "project", kind: "choice", canBeEmpty: false, canSort: true },
  { key: "list", kind: "choice", canBeEmpty: false, canSort: true },
  { key: "parent", kind: "work_item", canBeEmpty: true, canSort: true },
  { key: "created_by", kind: "person", canBeEmpty: true, canSort: true },
  { key: "created_at", kind: "moment", canBeEmpty: false, canSort: true },
  { key: "updated_at", kind: "moment", canBeEmpty: false, canSort: true },
] as const satisfies readonly QueryField[];
export type StandardQueryFieldKey = (typeof STANDARD_QUERY_FIELDS)[number]["key"];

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
    custom,
  };
}

export function listOperators({ kind, canBeEmpty }: QueryField): readonly ConditionOperator[] {
  return canBeEmpty ? [...KIND_OPERATORS[kind], "is_empty", "is_not_empty"] : KIND_OPERATORS[kind];
}
