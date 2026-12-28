import { until } from "@vueuse/core";

import type { RefusedReschedule } from "~/composables/useWorkItemReschedule";
import type { DaySpan } from "~/utils/civilDays";
import type { ItemDates } from "~/utils/workItemSchedule";

/** The work item whose dates the user changes in `<WorkItemScheduleEditor>`. */
interface OpenEditor<Region> {
  item: WorkItem;
  placeKey: string;
  anchor: HTMLElement;
  region: Region;
  /** What was refused before, to go on with. */
  start: ItemDates | undefined;
}

interface ScheduleChanges<Region> {
  editor: Readonly<ShallowRef<OpenEditor<Region> | undefined>>;
  /** Does nothing without a work item, and for one whose dates the user may not change. */
  openEditor(
    item: WorkItem | undefined,
    placeKey: string,
    anchor: HTMLElement,
    region: Region,
  ): void;
  saveEditor(changes: ItemDates): Promise<void>;
  cancelEditor(isLeft: boolean): Promise<void>;
  /** Saves other dates, and goes along with the work item wherever that leads. */
  change(item: WorkItem, placeKey: string, changes: ItemDates, region: Region): Promise<void>;
  /** The two answers to a refusal. */
  retry(refused: RefusedReschedule): void;
  letBe(refused: RefusedReschedule): Promise<void>;
  /** Whether the layout goes to this place once its new dates are saved, so that the focus has to wait. */
  isFollowed(placeKey: string | undefined): boolean;
  /** Call this when the user goes elsewhere meanwhile. */
  stopFollowing(): void;
}

/**
 * What the user does with the dates of single work items in a layout over time, and where the focus goes with
 * it. `Region` says in which part of the layout a work item is, because it can be in several.
 */
export function useScheduleChanges<Region extends string>(
  schedule: Pick<WorkItemSchedule, "findStored" | "isLoading">,
  {
    reschedule,
    refusals,
    dismiss,
    canReschedule,
  }: Pick<
    ReturnType<typeof useWorkItemReschedule>,
    "reschedule" | "refusals" | "dismiss" | "canReschedule"
  >,
  layout: {
    isInSight: (span: DaySpan) => boolean;
    /** Shows the days around that one. */
    goTo: (day: string) => Promise<void>;
    /** Moves the focus to the place, in the region if it is there. */
    focusPlace: (placeKey: string, region: Region) => Promise<void>;
    /** Where the user was last. */
    readRegion: () => Region;
  },
): ScheduleChanges<Region> {
  const editor = shallowRef<OpenEditor<Region>>();
  const { workspace } = useWorkItemContext();
  useItemAccess(workspace.value.id, {
    readIds: () => (editor.value ? [editor.value.item.id] : []),
    onLost() {
      editor.value = undefined;
    },
  });
  let followedKey: string | undefined;
  /** Where the user changed a work item that is refused now. */
  const refusedPlaces = new Map<string, string>();

  async function change(
    item: WorkItem,
    placeKey: string,
    changes: ItemDates,
    region: Region,
  ): Promise<void> {
    const span = readDaySpan({ ...readDates(item), ...changes });
    const isLeaving = span !== undefined && !layout.isInSight(span);
    followedKey = isLeaving ? placeKey : undefined;
    // It stays in sight until its new dates are saved.
    const saving = reschedule(item, changes, !isLeaving);
    refusedPlaces.set(item.id, placeKey);
    await nextTick();
    await layout.focusPlace(placeKey, region);
    await saving;
    if (!span || followedKey !== placeKey || refusals.has(item.id)) return;

    await layout.goTo(span.first);
    await nextTick();
    await until(schedule.isLoading).toBe(false);
    await nextTick();
    if (followedKey === placeKey) await layout.focusPlace(placeKey, region);
    followedKey = undefined;
  }

  function findPlaceOf({ id }: WorkItem): string {
    return refusedPlaces.get(id) ?? toScheduledPlaceKey(id);
  }

  return {
    editor,
    openEditor(item, placeKey, anchor, region) {
      if (!item || !canReschedule(item)) return;
      editor.value = { item, placeKey, anchor, region, start: refusals.get(item.id)?.dates };
    },
    async saveEditor(changes) {
      const { value: closed } = editor;
      editor.value = undefined;
      if (closed) await change(closed.item, closed.placeKey, changes, closed.region);
    },
    async cancelEditor(isLeft) {
      const { value: closed } = editor;
      editor.value = undefined;
      if (!closed || isLeft) return;
      await nextTick();
      await layout.focusPlace(closed.placeKey, closed.region);
    },
    change,
    retry({ item, dates }) {
      // Its state can be a later one than after the refusal.
      const present = schedule.findStored(item.id) ?? item;
      void change(present, findPlaceOf(item), dates, layout.readRegion());
    },
    async letBe({ item }) {
      dismiss(item.id);
      await nextTick();
      await layout.focusPlace(findPlaceOf(item), layout.readRegion());
    },
    isFollowed: (placeKey) => placeKey !== undefined && placeKey === followedKey,
    stopFollowing() {
      followedKey = undefined;
    },
  };
}
