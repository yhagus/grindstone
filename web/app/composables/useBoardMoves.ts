import { workItemBoardMessages } from "~/messages/workItemBoard";
import { workItemEditMessages } from "~/messages/workItemEdits";

/** A move that waits for the user, who has to add something or accept unfinished sub-items. */
interface HeldMove extends StatusAttempt {
  item: WorkItem;
}

interface BoardMoves {
  /** The columns with each card where the user put it. */
  columns: ComputedRef<readonly WorkItemGroup[]>;
  /** Whether the user may move the card there, as far as the interface knows. The API decides. */
  canMove(item: WorkItem, from: string, to: string): boolean;
  isMoving(itemId: string): boolean;
  /** Gives the work item the value of another column. Never throws. */
  move(itemId: string, from: string, to: string): Promise<void>;
  /** Why the last move did not happen, for the card that is back in its column. */
  refusal: Readonly<ShallowRef<{ itemId: string; text: string } | undefined>>;
  dismissRefusal(): void;
  heldMove: ShallowRef<HeldMove | undefined>;
  /** What came of the last move that did happen. */
  announcement: Readonly<Ref<string>>;
}

/**
 * Moves the cards of a Board between the columns of `groups`. A card is in its new column at once, and goes
 * back when the API refuses that. `reload` loads the present state after somebody else changed the card.
 */
export function useBoardMoves(
  workspaceId: string,
  source: {
    readGroups: () => readonly WorkItemGroup[];
    readField: () => QueryField | undefined;
    reload: () => void;
  },
): BoardMoves {
  const messages = useMessages(workItemBoardMessages);
  const editTexts = useMessages(workItemEditMessages);
  const { describeApiError } = useApiErrorMessages();
  const { $api } = useNuxtApp();
  const { canEditProperty, replaceItem, leaveOutItem, noticeGone } = useWorkItemContext();

  const moves = shallowReactive(new Map<string, MovedCard>());
  const refusal = shallowRef<{ itemId: string; text: string }>();
  const heldMove = shallowRef<HeldMove>();
  const announcement = ref("");
  const columns = computed(() => placeMovedCards(source.readGroups(), moves));

  function findColumn(value: string): WorkItemGroup | undefined {
    return columns.value.find((column) => column.value === value);
  }

  function isMoving(itemId: string): boolean {
    const moved = moves.get(itemId);
    return moved !== undefined && !moved.saved;
  }

  function canMove(item: WorkItem, from: string, to: string): boolean {
    const field = source.readField();
    if (!field || !toCardChange(item, field, { from, to })) return false;
    if (!isEditableInBulk(item, field.key, canEditProperty)) return false;
    return field.key !== "status" || item.transitions.some(({ toStatusId }) => toStatusId === to);
  }

  function send(item: WorkItem, { statusId, ...edits }: Partial<NewWorkItem>) {
    const status = statusId ? { statusId, expectedStatusId: item.statusId } : {};
    const params = { path: { workspaceId, itemId: item.id } };
    const body = { ...toWorkItemChange(edits), ...status, updatedAt: item.updatedAt };
    return unwrap(
      $api.PATCH("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params, body }),
    );
  }

  function refuse(item: WorkItem, from: string, reason: string): void {
    const text = messages.value.stays(item.key, findColumn(from)?.name ?? "", reason);
    refusal.value = { itemId: item.id, text };
  }

  function describeRefusal(error: unknown, to: string): string {
    const { changed, forbidden } = messages.value;
    if (isRefusal(error, "WORK_ITEM_CHANGED") || isRefusal(error, "STATUS_CHANGED")) return changed;
    const isStatus = source.readField()?.key === "status";
    if (isRefusal(error, "AUTH_FORBIDDEN") || (isStatus && isRefusal(error, "VALIDATION_FAILED"))) {
      return forbidden(findColumn(to)?.name ?? "");
    }
    if (isRefusal(error, "VALIDATION_FAILED")) {
      const { invalid, reasons } = editTexts.value;
      const [rejected] = rejectedFields(error);
      const known = listFields(invalid).find((name) => name === rejected);
      return known ? invalid[known] : reasons.invalid;
    }
    return describeApiError(error);
  }

  async function handleRefusal(item: WorkItem, move: CardMove, error: unknown): Promise<void> {
    if (isRefusal(error, "NOT_FOUND")) {
      await leaveOutItem(item.id);
      return noticeGone(item);
    }
    const needsConfirmation = isRefusal(error, "TRANSITION_CONFIRMATION_REQUIRED");
    if (needsConfirmation || readUnmetRequirements(error).length > 0) {
      heldMove.value = { item, statusId: move.to, error };
      return;
    }
    refuse(item, move.from, describeRefusal(error, move.to));
    // What the interface knew about the card is out of date.
    if (isVerdict(error)) source.reload();
  }

  // The control that completes the move may stay open when the card goes, while another work item is open.
  useItemAccess(workspaceId, {
    readIds: () => (heldMove.value ? [heldMove.value.item.id] : []),
    onLost() {
      heldMove.value = undefined;
    },
  });

  return {
    columns,
    canMove,
    isMoving,
    async move(itemId, from, to) {
      if (isMoving(itemId) || from === to) return;
      refusal.value = undefined;
      announcement.value = "";
      const item = findColumn(from)?.items?.find(({ id }) => id === itemId);
      if (!item) {
        // Somebody moved it while the user was dragging it.
        refusal.value = { itemId, text: messages.value.changed };
        return;
      }
      const field = source.readField();
      const change = field && toCardChange(item, field, { from, to });
      if (!change) return refuse(item, from, messages.value.impossible);

      const before = moves.get(itemId);
      const moved = addCardMove(before, item, { from, to });
      moves.set(itemId, moved);
      try {
        const saved = await send(item, change);
        if (!("key" in saved)) {
          // Whoever may no longer view the work item after their own change gets nothing but its ID.
          moves.delete(itemId);
          await leaveOutItem(itemId);
          return noticeGone(item);
        }
        moves.set(itemId, { ...moved, saved });
        replaceItem(saved);
        announcement.value = messages.value.moved(item.key, findColumn(to)?.name ?? "");
      } catch (error) {
        if (before) moves.set(itemId, before);
        else moves.delete(itemId);
        await handleRefusal(item, { from, to }, error);
      }
    },
    refusal,
    dismissRefusal() {
      refusal.value = undefined;
    },
    heldMove,
    announcement: readonly(announcement),
  };
}
