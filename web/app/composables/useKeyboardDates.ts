import { useEventListener } from "@vueuse/core";

import type { ItemDates } from "~/utils/workItemSchedule";

interface PendingDates {
  /** As it was before the first press. */
  item: WorkItem;
  placeKey: string;
  dates: ItemDates;
}

interface KeyboardDates {
  /** What the presses so far lead to. */
  pending: Readonly<ShallowRef<PendingDates | undefined>>;
  /** Goes on from what earlier presses led to. */
  press(item: WorkItem, placeKey: string, change: (dates: ItemDates) => ItemDates): void;
  /** Saves now what is pending. */
  flush(): void;
  /** Leaves the dates as they are stored. */
  drop(): void;
}

/** How long to wait for another press, so that ten of them are one change. */
const PAUSE_MS = 800;

/** Changes dates day by day with keys, and saves once the user stops or leaves. */
export function useKeyboardDates(
  save: (item: WorkItem, placeKey: string, changes: ItemDates) => void,
): KeyboardDates {
  const pending = shallowRef<PendingDates>();
  let timer: ReturnType<typeof setTimeout> | undefined;

  function drop(): void {
    clearTimeout(timer);
    pending.value = undefined;
  }

  function flush(): void {
    const { value: ready } = pending;
    drop();
    if (!ready) return;
    const changes = findDifferences(readDates(ready.item), ready.dates);
    if (Object.keys(changes).length > 0) save(ready.item, ready.placeKey, changes);
  }

  onScopeDispose(flush);
  useEventListener(window, "pagehide", flush);
  // A phone can end a page in the background without another word.
  useEventListener(document, "visibilitychange", () => {
    if (document.visibilityState === "hidden") flush();
  });

  return {
    pending,
    press(item, placeKey, change) {
      if (pending.value?.placeKey !== placeKey) flush();
      const start = pending.value ?? { item, placeKey, dates: readDates(item) };
      pending.value = { ...start, dates: { ...start.dates, ...change(start.dates) } };
      clearTimeout(timer);
      timer = setTimeout(flush, PAUSE_MS);
    },
    flush,
    drop,
  };
}
