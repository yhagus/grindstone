import type { components } from "../generated/api";
import { findDifferences, keepFields } from "./edits";
import { dropMissing, toRecord } from "./storedValue";

/** A work item as the API shows it. A field that the user may not view is absent. */
export type WorkItem = components["schemas"]["v1WorkItemView"];
/** What somebody can choose for a new work item in a list. */
export type WorkItemForm = components["schemas"]["v1WorkItemForm"];
export type WorkItemActivity = components["schemas"]["v1WorkItemActivity"];
/** A field as grants of `work_item.edit_field` name it. */
export type WorkItemFieldKey = WorkItem["editableFields"][number];
type WorkItemCreation = components["schemas"]["WorkItemServiceCreateWorkItemBody"];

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
}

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
} as const satisfies Record<keyof WorkItemValues, WorkItemFieldKey>;

export function isWorkItemField(name: string): name is keyof WorkItemValues {
  return name in WORK_ITEM_FIELD_KEYS;
}

/** The values of the fields that the user may view. IDs are sorted, so that their order is no edit. */
export function readWorkItemValues(item: WorkItem): WorkItemEdits {
  const { title, description, typeId, priorityId, startDate, dueDate, reviewLink } = item;
  return dropMissing<WorkItemValues>({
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
}

/** Empty for nobody, and `undefined` when the user may not view who it is. */
function readPrimaryAssigneeId({ assignees }: WorkItem): string | undefined {
  if (!assignees || assignees.some(({ isPrimary }) => isPrimary === undefined)) return undefined;
  return assignees.find(({ isPrimary }) => isPrimary)?.id ?? "";
}

/** What a new work item has before the user chose anything. */
export function startWorkItem({ statusId, typeId, priorityId }: WorkItemForm): NewWorkItem {
  return {
    title: "",
    description: "",
    statusId,
    typeId,
    priorityId,
    labelIds: [],
    assignees: [],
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
    ...keepFields(chosen, (field) => editable.includes(WORK_ITEM_FIELD_KEYS[field])),
  };
}

/**
 * Reads a value in the history: a text, something with a name, or several of these. The names are those of
 * the time of the change. Empty for no value.
 */
export function readActivityValue(raw: unknown): string[] {
  if (typeof raw === "string") return [raw];
  if (Array.isArray(raw)) return raw.flatMap(readActivityValue);
  const { name } = toRecord(raw);
  return typeof name === "string" ? [name] : [];
}

/** The address of a work item in the workspace at `slug`. */
export function toWorkItemPath(slug: string, key: string): string {
  return `/${slug}/work-items/${key}`;
}
