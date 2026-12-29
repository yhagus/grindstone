import type { LocationQuery, LocationQueryRaw } from "vue-router";

import type { components } from "../generated/api";
import { readFieldValue } from "./customFields";
import type { CustomFieldValue } from "./customFields";
import { applyEdits, findDifferences, keepFields } from "./edits";
import { toFormField } from "./fieldActivations";
import { dropMissing, toRecord } from "./storedValue";

/** A work item as the API shows it. A field that the user may not view is absent. */
export type WorkItem = components["schemas"]["v1WorkItemView"];
/** What somebody can choose for a new work item in a list. */
export type WorkItemForm = components["schemas"]["v1WorkItemForm"];
export type WorkItemActivity = components["schemas"]["v1WorkItemActivity"];
/** A field as grants of `work_item.edit_field` name it. */
export type WorkItemFieldKey = WorkItem["editableFields"][number];
/** What a draft or template holds. A value that it does not hold is absent. */
export type SavedWorkItemValues = components["schemas"]["v1SavedWorkItemValues"];
export type WorkItemCreation = components["schemas"]["WorkItemServiceCreateWorkItemBody"];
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
  /** A value of the estimation scale of the project. */
  estimateId: string;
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

/** A move to another status that the API refused, and why. */
export interface StatusAttempt {
  statusId: string;
  error: unknown;
}

/** How many milliseconds without another change pass before a choice of several things is saved. */
export const SAVING_PAUSE = 1000;

/** The key under which `editableFields` names each field. */
export const WORK_ITEM_FIELD_KEYS = {
  title: "title",
  description: "description",
  typeId: "type",
  priorityId: "priority",
  estimateId: "estimate",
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

/** The most characters that the API takes for a description. */
export const MOST_DESCRIPTION_CHARACTERS = 50_000;

/** The values of the fields that the user may view. IDs of labels and people are sorted, so that their order is no edit. */
export function readWorkItemValues(item: WorkItem): WorkItemEdits {
  const { title, description, typeId, priorityId, estimateId } = item;
  const { startDate, dueDate, reviewLink } = item;
  const standard = dropMissing<WorkItemValues>({
    title,
    description,
    typeId,
    priorityId,
    estimateId,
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

/** The primary assignee once `assignees` are chosen: nobody when they no longer include that person. */
export function keepPrimaryAssignee(assignees: readonly string[], primaryAssigneeId = ""): string {
  return assignees.includes(primaryAssigneeId) ? primaryAssigneeId : "";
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

/** What the API gives a new work item in the list without any choice. */
function readFormDefaults(form: WorkItemForm): NewWorkItem {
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
    estimateId: "",
    labelIds: [],
    assignees: defaultAssignee ? [defaultAssignee.id] : [],
    primaryAssigneeId: "",
    startDate: "",
    dueDate: "",
    reviewLink: "",
  };
}

/**
 * What the form for a new work item starts with: the defaults of the list, on top of them what the draft
 * or template of the form has, and then those of `given` that can be set in the list.
 */
export function startWorkItem(form: WorkItemForm, given: Partial<NewWorkItem> = {}): NewWorkItem {
  const started = applyEdits(readFormDefaults(form), readSavedValues(form.values ?? {}));
  return applyEdits(started, fitToList(form, given).fitting);
}

/** Whether the user may set the field in a new work item in the list. */
export function canSetInForm(form: WorkItemForm, field: keyof WorkItemValues): boolean {
  const editable: readonly WorkItemFieldKey[] = form.editableFields;
  return editable.includes(toWorkItemFieldKey(field));
}

function isOffered(choices: readonly { id: string }[], chosenId: string | undefined): boolean {
  return choices.some(({ id }) => id === chosenId);
}

/** Parts what somebody entered for another list into what they can set in this one and the rest. */
export function fitToList(
  form: WorkItemForm,
  values: Partial<NewWorkItem>,
): { fitting: Partial<NewWorkItem>; unfitting: Partial<NewWorkItem> } {
  const labelIds = values.labelIds?.filter((id) => isOffered(form.labels, id));

  function fits(field: keyof NewWorkItem): boolean {
    if (field === "title") return true;
    if (field === "typeId") return isOffered(form.types, values.typeId);
    if (field === "statusId") return isOffered(form.statuses, values.statusId);
    // Another project can have another scale.
    const estimates = form.estimationScale?.values ?? [];
    if (field === "estimateId" && values.estimateId && !isOffered(estimates, values.estimateId)) {
      return false;
    }
    // Another project has labels of its own.
    if (field === "labelIds" && values.labelIds?.length && !labelIds?.length) return false;
    return canSetInForm(form, field);
  }

  const fitting = keepFields(values, fits);
  if (fitting.labelIds && labelIds) fitting.labelIds = labelIds;
  return { fitting, unfitting: keepFields(values, (field) => !fits(field)) };
}

/** What a draft or template holds, in the form in which people edit it. */
export function readSavedValues(saved: SavedWorkItemValues): Partial<NewWorkItem> {
  const { customFields = {}, parentId: _, ...standard } = saved;
  return { ...dropMissing<NewWorkItem>(standard), ...readCustomFieldValues(customFields) };
}

/** The values as a draft or template takes them. */
export function toSavedValues({
  statusId,
  typeId,
  ...others
}: Partial<NewWorkItem>): SavedWorkItemValues {
  // The API takes only IDs for these two, and no empty text.
  return {
    ...toWorkItemChange(others),
    statusId: statusId || undefined,
    typeId: typeId || undefined,
  };
}

/**
 * The request for a new work item. It leaves out what the user may not set and what is the default of the
 * list, because each value that it names needs a permission. The API fills in the same defaults, but knows
 * nothing of what a draft or template put into the form.
 */
export function toWorkItemCreation(
  listId: string,
  form: WorkItemForm,
  { title, statusId, typeId, ...others }: NewWorkItem,
): WorkItemCreation {
  const chosen = {
    ...findDifferences<typeof others>(readFormDefaults(form), others),
    // Another priority can be the least urgent by now, and the user saw this one.
    priorityId: others.priorityId,
  };
  return {
    listId,
    title,
    statusId: statusId || undefined,
    typeId: typeId || undefined,
    ...toWorkItemChange(keepFields(chosen, (field) => canSetInForm(form, field))),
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
 * Without a key, it is the page alone. `commentId` leads to a comment of the work item. One that is in the
 * address already belongs to the work item before, and so does an approval request. `approvalFor` leads to the
 * approval that the work item needs for the status with that ID.
 */
export function toOpenWorkItem(
  query: LocationQuery,
  key: string | undefined,
  commentId?: string,
  approvalFor?: string,
): { query: LocationQueryRaw } {
  return {
    query: { ...query, item: key, comment: commentId, approval: undefined, approvalFor },
  };
}
