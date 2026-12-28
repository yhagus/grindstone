import type { WorkItemLayoutControl } from "./workItemLayouts";

/** What a layout exposes when a component in it does all of that. */
export function passLayoutControl(
  readControl: () => WorkItemLayoutControl | null | undefined,
): Required<WorkItemLayoutControl> {
  return {
    showFirstPage: async () => readControl()?.showFirstPage(),
    checkAgain: async () => readControl()?.checkAgain(),
    replaceItem: (item) => readControl()?.replaceItem(item),
    forgetItem: (itemId) => readControl()?.forgetItem(itemId),
    hasMoreAfter: (placeKey) => readControl()?.hasMoreAfter(placeKey) ?? false,
    loadMoreAfter: async (placeKey) => readControl()?.loadMoreAfter(placeKey),
    holdPlace: (placeKey) => readControl()?.holdPlace?.(placeKey),
    revealPlace: async (placeKey) => readControl()?.revealPlace?.(placeKey),
    focusPlace: async (placeKey) => readControl()?.focusPlace?.(placeKey),
  };
}
