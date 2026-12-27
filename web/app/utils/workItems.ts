import type { LocationQuery, LocationQueryRaw } from "vue-router";

import type { components } from "../generated/api";
import { readFieldValue } from "./customFields";
import type { CustomFieldValue } from "./customFields";
import { findDifferences, keepFields } from "./edits";
import { toFormField } from "./fieldActivations";
import { dropMissing, toRecord } from "./storedValue";

/** A work item as the API shows it. A field that the user may not view is absent. */
export type WorkItem = components["schemas"]["v1WorkItemView"];
/** What somebody can choose for a new work item in a list. */
export type WorkItemForm = components["schemas"]["v1WorkItemForm"];
export type WorkItemActivity = components["schemas"]["v1WorkItemActivity"];
/** A field as grants of `work_item.edit_field` name it. */
export type WorkItemFieldKey = WorkItem["editableFields"][number];
type WorkItemCreation = components["schemas"]["WorkItemServiceCreateWorkItemBody"];
type WorkItemChange = Omit<components["schemas"]["WorkItemServiceUpdateWorkItemBody"], "updatedAt">;

const CUSTOM_FIELD_PREFIX = "customFields.";
/** Names the value of a custom field among those of a work item, as the API does when it refuses one. */
export type CustomFieldPath = `${typeof CUSTOM_FIELD_PREFIX}${string}`;

/** The fields of a work item that people edit, as the API takes them. An empty text or list is no value. */
export interface WorkItemValues {
  title: string;
  description: string;
  typeId: string;
  priorityId: string;
  labelIds: string[];
  /** The IDs of the assignees. */
  assignees: string[];
  /** One of `assignees`, or empty. */
  primaryAssigneeId: string;
  /** `YYYY-MM-DD`, like `dueDate`. */
  startDate: string;
  dueDate: string;
  reviewLink: string;
  [customField: CustomFieldPath]: CustomFieldValue;
}

/** A field that every work item has. */
export type StandardWorkItemField = Exclude<keyof WorkItemValues, CustomFieldPath>;

/** Some of the fields: those that change, or those that the user may view. */
export type WorkItemEdits = Partial<WorkItemValues>;

/** What the form for a new work item holds. */
export interface NewWorkItem extends WorkItemValues {
  statusId: string;
}

/** How many milliseconds without another change pass before a choice of several things is saved. */
export const SAVING_PAUSE = 1000;

/** The key under which `editableFields` names each field. */
export const WORK_ITEM_FIELD_KEYS = {
  title: "title",
  description: "description",
  typeId: "type",
  priorityId: "priority",
  labelIds: "labels",
  assignees: "assignees",
  primaryAssigneeId: "primary_assignee",
  startDate: "start_date",
  dueDate: "due_date",
  reviewLink: "review_link",
} as const satisfies Record<StandardWorkItemField, WorkItemFieldKey>;

export function isStandardWorkItemField(name: string): name is StandardWorkItemField {
  return name in WORK_ITEM_FIELD_KEYS;
}

export function toCustomFieldPath(key: string): CustomFieldPath {
  return `${CUSTOM_FIELD_PREFIX}${key}`;
}

function isCustomFieldPath(name: string): name is CustomFieldPath {
  return name.startsWith(CUSTOM_FIELD_PREFIX);
}

/** The key under which `editableFields`, requirements and the history name a field. */
export function toWorkItemFieldKey(field: keyof WorkItemValues): WorkItemFieldKey {
  return isCustomFieldPath(field)
    ? field.slice(CUSTOM_FIELD_PREFIX.length)
    : WORK_ITEM_FIELD_KEYS[field];
}

/** The values of the fields that the user may view. IDs of labels and people are sorted, so that their order is no edit. */
export function readWorkItemValues(item: WorkItem): WorkItemEdits {
  const { title, description, typeId, priorityId, startDate, dueDate, reviewLink } = item;
  const standard = dropMissing<WorkItemValues>({
    title,
    description,
    typeId,
    priorityId,
    labelIds: item.labelIds?.toSorted(),
    assignees: item.assignees?.map(({ id }) => id).toSorted(),
    primaryAssigneeId: readPrimaryAssigneeId(item),
    startDate,
    dueDate,
    reviewLink,
  });
  return { ...standard, ...readCustomFieldValues(item.customFields ?? {}) };
}

function readCustomFieldValues(
  valuesByKey: Record<string, unknown>,
): Record<CustomFieldPath, CustomFieldValue> {
  const values: Record<CustomFieldPath, CustomFieldValue> = {};
  for (const [key, raw] of Object.entries(valuesByKey)) {
    values[toCustomFieldPath(key)] = readFieldValue(raw);
  }
  return values;
}

/** Whether the user can see a value in the field that a requirement names with `key`. */
export function hasWorkItemValue(item: WorkItem, key: WorkItemFieldKey): boolean {
  const named = keepFields(readWorkItemValues(item), (field) => toWorkItemFieldKey(field) === key);
  return Object.values(named).some((value) =>
    Array.isArray(value) ? value.length > 0 : value !== null && value !== "",
  );
}

/** The values as a request takes them, with those of custom fields in an object of their own. */
export function toWorkItemChange(edits: WorkItemEdits): WorkItemChange {
  const standard = { ...edits };
  const customFields: Record<string, CustomFieldValue> = {};
  for (const field in edits) {
    if (!isCustomFieldPath(field)) continue;
    customFields[toWorkItemFieldKey(field)] = edits[field] ?? null;
    delete standard[field];
  }
  return Object.keys(customFields).length > 0 ? { ...standard, customFields } : standard;
}

/** Empty for nobody, and `undefined` when the user may not view who it is. */
function readPrimaryAssigneeId({ assignees }: WorkItem): string | undefined {
  if (!assignees || assignees.some(({ isPrimary }) => isPrimary === undefined)) return undefined;
  return assignees.find(({ isPrimary }) => isPrimary)?.id ?? "";
}

/** What a new work item has before the user chose anything. */
export function startWorkItem(form: WorkItemForm): NewWorkItem {
  const { statusId, typeId, priorityId, defaultAssignee } = form;
  const defaults = form.fields.map(toFormField);
  return {
    ...readCustomFieldValues(
      Object.fromEntries(defaults.map(({ field, defaultValue }) => [field.key, defaultValue])),
    ),
    title: "",
    description: "",
    statusId,
    typeId,
    priorityId,
    labelIds: [],
    assignees: defaultAssignee ? [defaultAssignee.id] : [],
    primaryAssigneeId: "",
    startDate: "",
    dueDate: "",
    reviewLink: "",
  };
}

/**
 * The request for a new work item. It leaves out what the user may not set and what they left as the form
 * offered it, because each value that it names needs a permission. The API fills in the same defaults.
 */
export function toWorkItemCreation(
  listId: string,
  form: WorkItemForm,
  { title, statusId, typeId, ...others }: NewWorkItem,
): WorkItemCreation {
  const editable: readonly WorkItemFieldKey[] = form.editableFields;
  const chosen = {
    ...findDifferences<typeof others>(startWorkItem(form), others),
    // Another priority can be the least urgent by now, and the user saw this one.
    priorityId: others.priorityId,
  };
  return {
    listId,
    title,
    statusId: statusId || undefined,
    typeId: typeId || undefined,
    ...toWorkItemChange(
      keepFields(chosen, (field) => editable.includes(toWorkItemFieldKey(field))),
    ),
  };
}

/** A part of a value in the history. A name is that of the time of the change. */
export type ActivityValuePart =
  | { kind: "plain"; value: string | boolean }
  | { kind: "name"; name: string }
  /** A work item, list or project that the user may not view. */
  | { kind: "hidden" };

/** Reads a value in the history, which can have several parts. Empty for no value. */
export function readActivityValue(raw: unknown): ActivityValuePart[] {
  if (typeof raw === "string" || typeof raw === "boolean") return [{ kind: "plain", value: raw }];
  if (Array.isArray(raw)) return raw.flatMap(readActivityValue);
  const { name, key, title, isHidden } = toRecord(raw);
  if (isHidden === true) return [{ kind: "hidden" }];
  if (typeof name === "string") return [{ kind: "name", name }];
  if (typeof key === "string" && typeof title === "string") {
    return [{ kind: "name", name: nameWorkItem({ key, title }) }];
  }
  return [];
}

/** The link that an entry in the history is about, named like then. The work item can be hidden. */
export function readActivityRelationship(
  raw: unknown,
): { name: string; item: ActivityValuePart[] } | undefined {
  const { name, item } = toRecord(raw);
  return typeof name === "string" ? { name, item: readActivityValue(item) } : undefined;
}

/** Whether `one` is a newer state of the same work item than `other`. */
export function isLaterState(one: WorkItem, other: WorkItem): boolean {
  return one.id === other.id && Date.parse(one.updatedAt) > Date.parse(other.updatedAt);
}

/** What to call a work item where something refers to it. */
export function nameWorkItem({ key, title }: Pick<WorkItem, "key" | "title">): string {
  return `${key}: ${title}`;
}

/** What to call the parent of a work item. `undefined` without one, and for one that the user may not view. */
export function nameParent({ parent }: Pick<WorkItem, "parent">): string | undefined {
  const { key, title } = parent ?? {};
  return key === undefined || title === undefined ? undefined : nameWorkItem({ key, title });
}

/** The address of a work item in the workspace at `slug`. */
export function toWorkItemPath(slug: string, key: string): string {
  return `/${slug}/work-items/${key}`;
}

/**
 * The open page with the work item over it, as the user likes to see one. `query` is that of the page.
 * Without a key, it is the page alone.
 */
export function toOpenWorkItem(
  query: LocationQuery,
  key: string | undefined,
): { query: LocationQueryRaw } {
  return { query: { ...query, item: key } };
}
