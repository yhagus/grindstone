import type { DateField, ItemDates } from "~/utils/workItemSchedule";

/** A change of dates that was not saved. The work item has its stored dates again. */
export interface RefusedReschedule {
  /** Its present state, or that from before the change without an answer of the API. */
  item: WorkItem;
  /** What the user wanted. */
  dates: ItemDates;
  /** Why the API did not save it, or could not be asked. */
  error: unknown;
}

interface WorkItemReschedule {
  /**
   * Saves the new dates and shows them at once, unless `isShownAtOnce` is false, for dates outside of what is in
   * sight. `item` is the state that the user saw. After a refusal, the present state is loaded and `refusals`
   * has the reason. Never throws. Changes of the same work item go one after the other.
   */
  reschedule(item: WorkItem, dates: ItemDates, isShownAtOnce?: boolean): Promise<void>;
  /** Whether a change waits for the answer to the one before it. */
  isWaiting: ComputedRef<boolean>;
  /** Whether to offer a change of the date. The API checks every change itself. */
  canEditDate(item: WorkItem, field: DateField): boolean;
  /** Whether any date can change. */
  canReschedule(item: WorkItem): boolean;
  /** Whether it can move to other days as a whole, or get its first date. */
  canMove(item: WorkItem): boolean;
  /** By the ID of the work item, until the user tries again or lets it be. */
  refusals: ReadonlyMap<string, RefusedReschedule>;
  dismiss(itemId: string): void;
  /** The last work item whose new dates are saved. */
  saved: Readonly<ShallowRef<WorkItem | undefined>>;
}

/**
 * Changes the dates of work items in a layout, with the same outcome for a drag as for the controls. Nothing
 * replaces a change of the dates that the user did not see.
 */
export function useWorkItemReschedule(
  workspaceId: string,
  schedule: Pick<WorkItemSchedule, "findStored" | "expectDates" | "forgetItem">,
): WorkItemReschedule {
  const { $api } = useNuxtApp();
  const { replaceItem, noticeGone, canEditProperty } = useWorkItemContext();
  const itemPath = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}";

  const refusals = shallowReactive(new Map<string, RefusedReschedule>());
  const saved = shallowRef<WorkItem>();
  const lastChanges = new Map<string, Promise<void>>();
  const waitingCount = ref(0);
  /** Those that the user lost access to while a change of them was on its way. */
  const lostIds = new Set<string>();
  useItemAccess(workspaceId, {
    readIds: () => [...new Set([...refusals.keys(), ...lastChanges.keys()])],
    onLost(itemIds) {
      for (const id of itemIds) {
        refusals.delete(id);
        if (lastChanges.has(id)) lostIds.add(id);
      }
    },
  });

  function leaveOut(item: WorkItem): void {
    schedule.forgetItem(item.id);
    noticeGone(item);
  }

  /** Shows what is stored after a refusal. `undefined` once the user has no access any more. */
  async function loadPresent(item: WorkItem): Promise<WorkItem | undefined> {
    const known = schedule.findStored(item.id) ?? item;
    try {
      const params = { path: { workspaceId, itemId: item.id } };
      const present = await unwrap($api.GET(itemPath, { params }));
      replaceItem(present);
      return present;
    } catch (refusal) {
      return isRefusal(refusal, "NOT_FOUND") ? undefined : known;
    }
  }

  async function save(seen: WorkItem, dates: ItemDates): Promise<void> {
    const current = schedule.findStored(seen.id) ?? seen;
    // With the revision that the user saw, the API refuses to replace dates that they did not see.
    const isOutdated = !hasSameDates(seen, current);
    const { updatedAt } = isOutdated ? seen : current;
    const params = { path: { workspaceId, itemId: seen.id } };
    const body = { ...dates, updatedAt };
    // `keepalive` lets the change arrive although the user has left the page.
    const changed = await unwrap($api.PATCH(itemPath, { params, body, keepalive: true }));
    // Whoever may no longer view the work item after their own change gets nothing but its ID.
    if (!("key" in changed)) return leaveOut(seen);
    replaceItem(changed);
    saved.value = changed;
  }

  async function run(
    before: Promise<void> | undefined,
    item: WorkItem,
    dates: ItemDates,
  ): Promise<void> {
    if (before) {
      waitingCount.value++;
      await before;
      waitingCount.value--;
    }
    try {
      await save(item, dates);
    } catch (error) {
      const present = await loadPresent(item);
      if (present && !lostIds.has(item.id)) refusals.set(item.id, { item: present, dates, error });
      else leaveOut(item);
    }
  }

  function canEditDate(item: WorkItem, field: DateField): boolean {
    return canEditProperty(item, DATE_PROPERTIES[field]);
  }

  return {
    isWaiting: computed(() => waitingCount.value > 0),
    canEditDate,
    canReschedule: (item) => DATE_FIELDS.some((field) => canEditDate(item, field)),
    canMove: (item) => canShift(readDates(item), (field) => canEditDate(item, field)),
    async reschedule(item, dates, isShownAtOnce = true) {
      refusals.delete(item.id);
      if (isShownAtOnce) schedule.expectDates(item.id, { ...readDates(item), ...dates });
      const change = run(lastChanges.get(item.id), item, dates);
      lastChanges.set(item.id, change);
      await change;
      // The user can have gone on to other dates meanwhile.
      if (lastChanges.get(item.id) !== change) return;
      lastChanges.delete(item.id);
      lostIds.delete(item.id);
      schedule.expectDates(item.id, undefined);
    },
    refusals,
    dismiss: (itemId) => void refusals.delete(itemId),
    saved,
  };
}
