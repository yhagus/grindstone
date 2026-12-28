import type { components } from "../generated/api";
import { ApiError, isRefusal } from "./api";
import type { CustomField, CustomFieldValue } from "./customFields";
import type { ReplacementChoices } from "./workflowImpact";
import type { WorkItem } from "./workItems";
import { findArchivedProject, isPermitted, isReachedNode, listEntries } from "./workspaceTree";
import type { ReachedNode, WorkspaceTree } from "./workspaceTree";

/** What a move asks for and takes away. The sub-items that come along count too. */
export type WorkItemMoveImpact = components["schemas"]["v1WorkItemMoveImpact"];
export type WorkItemMoveRequest = components["schemas"]["WorkItemMoveServiceMoveWorkItemsBody"];
export type MovedWorkItems = components["schemas"]["v1MoveWorkItemsResponse"];
type MoveShare = WorkItemMoveImpact["statuses"][number] | WorkItemMoveImpact["types"][number];

interface NamedChoice {
  id: string;
  name: string;
}

/** A status or type that the destination lacks. */
export interface MoveMapping extends NamedChoice {
  /** How many work items have it. */
  items: number;
  /** What the user may choose instead. */
  permitted: readonly NamedChoice[];
  /** What the destination has as well, but the user may not choose. */
  withheld: readonly NamedChoice[];
}

/** A custom field in which the destination requires a value that work items lack. */
export interface MissingField {
  field: CustomField;
  items: number;
}

/** What the user sees before they confirm a move. */
export interface MovePreview {
  listId: string;
  /** The work items to move, as they were for this preview. */
  items: readonly WorkItem[];
  impact: WorkItemMoveImpact;
  statuses: readonly MoveMapping[];
  types: readonly MoveMapping[];
  fields: readonly MissingField[];
}

/**
 * What the user decided. It outlives the preview, so a choice can have become impossible: read it with
 * `readMapping()`.
 */
export interface MoveDecisions {
  statuses: ReplacementChoices;
  types: ReplacementChoices;
  /** By the key of the custom field. */
  values: Readonly<Record<string, CustomFieldValue>>;
  /** The revision of the impact whose losses the user accepted. Another impact needs another look. */
  acceptedRevision?: string;
}

/** What came of a move. */
export interface MoveOutcome {
  /** The destination. */
  listId: string;
  /** The only work item that somebody chose, with its key before and, if they may still view it, after. */
  single?: { id: string; formerKey: string; key?: string };
  /** How many work items somebody chose, and how many sub-items came along. */
  itemCount: number;
  subItemCount: number;
}

export const NO_DECISIONS: MoveDecisions = { statuses: {}, types: {}, values: {} };

/** Whether to offer a move of the work item. The destination decides as well, and the API checks both. */
export function canMoveItem(
  tree: WorkspaceTree | undefined,
  { editableFields, projectId, archivedAt }: WorkItem,
): boolean {
  const project = tree?.find(projectId);
  const isInArchivedProject = Boolean(tree && project && findArchivedProject(tree, project));
  return !archivedAt && !isInArchivedProject && editableFields.includes("list");
}

/** The lists to which the user may move `items`, in the order of the tree. None of them holds one already. */
export function listMoveDestinations(
  tree: WorkspaceTree,
  items: readonly WorkItem[],
): ReachedNode[] {
  const presentListIds = new Set(items.map(({ listId }) => listId));
  return listEntries(tree)
    .filter(isReachedNode)
    .filter(
      (node) =>
        node.kind === "list" &&
        !presentListIds.has(node.id) &&
        isPermitted(tree, node, "work_item.create"),
    );
}

/** `share` with the names of what the destination has in its place. */
export function toMoveMapping(share: MoveShare, offered: readonly NamedChoice[]): MoveMapping {
  const { name, items, replacementIds } = share;
  return {
    id: "statusId" in share ? share.statusId : share.typeId,
    name,
    items,
    permitted: offered.filter(({ id }) => replacementIds.includes(id)),
    withheld: offered.filter(({ id }) => !replacementIds.includes(id)),
  };
}

/** The chosen replacement as long as the user may choose it, otherwise empty. */
export function readMapping(
  choices: ReplacementChoices,
  { id, permitted }: Pick<MoveMapping, "id" | "permitted">,
): string {
  return permitted.find((choice) => choice.id === choices[id])?.id ?? "";
}

export function hasMoveLoss({ discarded, hiddenDiscarded }: WorkItemMoveImpact): boolean {
  return discarded.length > 0 || hiddenDiscarded > 0;
}

/** Whether the move asks the user for nothing but a confirmation. */
export function needsNoDecision({ impact, statuses, types, fields }: MovePreview): boolean {
  return statuses.length + types.length + fields.length === 0 && !hasMoveLoss(impact);
}

function isLossAccepted(impact: WorkItemMoveImpact, { acceptedRevision }: MoveDecisions): boolean {
  return !hasMoveLoss(impact) || acceptedRevision === impact.revision;
}

/** Whether nothing is missing for the move. */
export function isMoveDecided(preview: MovePreview, decisions: MoveDecisions): boolean {
  return (
    preview.statuses.every((mapping) => readMapping(decisions.statuses, mapping) !== "") &&
    preview.types.every((mapping) => readMapping(decisions.types, mapping) !== "") &&
    preview.fields.every(({ field }) => (decisions.values[field.key] ?? null) !== null) &&
    isLossAccepted(preview.impact, decisions)
  );
}

/** The request for the move, with only the decisions that the preview asks for. */
export function toMoveRequest(preview: MovePreview, decisions: MoveDecisions): WorkItemMoveRequest {
  const { listId, items, impact, statuses, types, fields } = preview;
  return {
    revision: impact.revision,
    listId,
    items: items.map(({ id, updatedAt }) => ({ id, updatedAt })),
    statusReplacements: statuses.map((mapping) => ({
      statusId: mapping.id,
      replacementId: readMapping(decisions.statuses, mapping),
    })),
    typeReplacements: types.map((mapping) => ({
      typeId: mapping.id,
      replacementId: readMapping(decisions.types, mapping),
    })),
    fieldValues: Object.fromEntries(
      fields.map(({ field: { key } }) => [key, decisions.values[key] ?? null]),
    ),
    acceptDiscarded: hasMoveLoss(impact) && isLossAccepted(impact, decisions),
  };
}

export function toMoveOutcome(
  { listId, items }: MovePreview,
  { items: moved, movedCount }: MovedWorkItems,
): MoveOutcome {
  const [first] = items;
  return {
    listId,
    // Whoever may not view it any more gets nothing but its ID.
    single:
      first && items.length === 1
        ? { id: first.id, formerKey: first.key, key: moved[0]?.key }
        : undefined,
    itemCount: items.length,
    subItemCount: movedCount - items.length,
  };
}

const FIELD_VALUE_PREFIX = "fieldValues.";

/** The keys of the custom fields whose values the API refused. */
export function listRefusedFieldKeys(rejected: readonly string[]): string[] {
  return rejected
    .filter((path) => path.startsWith(FIELD_VALUE_PREFIX))
    .map((path) => path.slice(FIELD_VALUE_PREFIX.length));
}

/** Whether the destination requires a value in a custom field that the user may not view. */
export function lacksHiddenField(error: unknown): boolean {
  return (
    error instanceof ApiError &&
    isRefusal(error, "MOVE_MAPPING_REQUIRED") &&
    error.details.some(({ field }) => field === "fieldValues")
  );
}
