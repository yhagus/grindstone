import type { LiveListener, LiveMessage } from "~/utils/liveConnection";

/**
 * Calls `listener` with each message of the live connection about the workspace, for as long as the calling
 * component is open. The connection is open only while somebody listens. Without an ID, nothing is heard.
 */
export function useLiveUpdates(
  workspaceId: MaybeRefOrGetter<string | undefined>,
  listener: LiveListener,
): void {
  const { $live } = useNuxtApp();
  watch(
    () => toValue(workspaceId),
    (id, _, onCleanup) => {
      if (id) onCleanup($live.listen(id, listener));
    },
    { immediate: true, flush: "sync" },
  );
}

/**
 * Keeps the workspace, the permissions of the user in it and its tree up to date, and takes everything away once
 * the membership ends. For a page whose content follows the live connection too, before that reads anything.
 * Pages with settings do not call it, because their forms compare what the user saw with what is there.
 */
export function useLiveWorkspace(workspaceId: string): void {
  const nuxtApp = useNuxtApp();
  const { reload: reloadTree, hidePages } = useWorkspaceTree();
  const { loseAccess } = useWorkspaceAddress();
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") void loseAccess();
    if (message.type === "pages") hidePages(message.removed);
  });
  useLiveReload(workspaceId, () => nuxtApp.runWithContext(reloadOpenWorkspace), { requests: 2 });
  useLiveReload(workspaceId, reloadTree, { isReadAtStart: true, alsoAfter: "pages" });
}

/**
 * Calls `reload` when a message names one of the work items that `readIds` gives, for a section that shows
 * others than the open one. Whatever else changes, it hears of with the open work item.
 */
export function useLiveItems(
  workspaceId: string,
  readIds: () => readonly string[],
  reload: () => Promise<unknown>,
): void {
  const reading = createLiveReading(
    async (noteRequests) => {
      noteRequests(1);
      await reload();
      return true;
    },
    () => 1,
  );
  useLiveUpdates(workspaceId, (message) => {
    if (message.type !== "work_items") return;
    const named = new Set([...message.changed, ...message.removed]);
    if (readIds().some((id) => named.has(id))) reading.request();
  });
}

/**
 * Calls `read` when a message says that the discussion of the work item changed. `read` returns whether it
 * got an answer, and notes each request that it sends. `countRequests` estimates how many that will be. Whatever
 * else can change what the user sees there comes with the open work item.
 */
export function useLiveComments(
  workspaceId: string,
  readItem: () => { id: string },
  read: (noteRequests: NoteRequests) => Promise<boolean>,
  countRequests?: () => number,
): void {
  useLivePart("comments", workspaceId, readItem, read, countRequests);
}

/** The same for the approval requests of the work item. */
export function useLiveApprovals(
  workspaceId: string,
  readItem: () => { id: string },
  read: (noteRequests: NoteRequests) => Promise<boolean>,
  countRequests?: () => number,
): void {
  useLivePart("approvals", workspaceId, readItem, read, countRequests);
}

function useLivePart(
  type: "comments" | "approvals",
  workspaceId: string,
  readItem: () => { id: string },
  read: (noteRequests: NoteRequests) => Promise<boolean>,
  countRequests: () => number = () => 1,
): void {
  const reading = createLiveReading(read, countRequests);
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === type && message.changed.includes(readItem().id)) reading.request();
  });
}

/**
 * Calls `reload` after anything can have changed, and after the connection was interrupted. For answers that
 * no message names, such as catalogs. `isReadAtStart` says that it is read before the first connection is there,
 * and matters enough to read it once more then. `alsoAfter` names a message that is about it alone, and
 * `isReadOnReturn` adds each return to the tab.
 */
export function useLiveReload(
  workspaceId: MaybeRefOrGetter<string | undefined>,
  reload: () => Promise<unknown>,
  {
    requests = 1,
    isReadAtStart = false,
    isReadOnReturn = false,
    alsoAfter,
  }: {
    requests?: number;
    isReadAtStart?: boolean;
    isReadOnReturn?: boolean;
    alsoAfter?: LiveMessage["type"];
  } = {},
): void {
  const reading = createLiveReading(
    async (noteRequests) => {
      noteRequests(requests);
      await reload();
      return true;
    },
    () => requests,
  );
  if (isReadOnReturn) onScopeDispose(onTabReturn(reading.request));
  useLiveUpdates(workspaceId, (message) => {
    const isOutdated =
      message.type === "refresh" ||
      message.type === alsoAfter ||
      (message.type === "subscribed" && (isReadAtStart || !message.isFirst));
    if (isOutdated) reading.request();
  });
}

/**
 * Calls `reload` each time the user comes back to the tab, for a page that does not listen to the live connection.
 * It sends `requests` requests.
 */
export function useReadOnReturn(reload: () => Promise<unknown>, requests = 1): void {
  const reading = createLiveReading(
    async (noteRequests) => {
      noteRequests(requests);
      await reload();
      return true;
    },
    () => requests,
  );
  onScopeDispose(onTabReturn(reading.request));
}
