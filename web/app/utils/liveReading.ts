/** How long to wait for more messages, so that several changes at once lead to one read. */
const MERGE_MS = 150;
const RETRY_MS = 10_000;
/**
 * How long to wait for the message about a change of the user's own. It usually comes at once, but the API sends
 * it apart from the answer, so on a busy server it can come much later.
 */
const OWN_MESSAGE_MS = 2000;

/** Tells that a read sends `count` requests, or that many more. */
export type NoteRequests = (count: number) => void;

export interface LiveReading {
  /** Reads soon, once for all calls until then. */
  request(): void;
  /**
   * The same after a change of the user's own. The message about it asks for a read too, so this waits for that
   * one, and reads without it only when it does not come.
   */
  requestOwn(): void;
  /** The same for what the user waits for and no message is about. */
  requestNow(): void;
  /** The same after a read of the caller's own that got no answer. */
  retry(): void;
  /** Tells that a read has begun anyway, so that the one that was requested is not needed. */
  settle(): void;
}

/**
 * Lets something other than the user cause a read, such as messages of the live connection, but not one each.
 * All of these reads share one budget. `countRequests` estimates how much of it takes what is wanted now, and
 * `read` notes each request that it does send, which corrects that. It returns whether it succeeded: otherwise it
 * is tried again, and also when the API refused requests meanwhile, because not every read tells. In a tab that
 * nobody sees, nothing is read or kept from the budget. What was missed there is read once, when the user returns
 * to it.
 */
export function createLiveReading(
  read: (noteRequests: NoteRequests) => Promise<boolean>,
  countRequests: () => number,
): LiveReading {
  let timer: number | undefined;
  let dueAt = Infinity;
  /** How many requests of the read that is due are planned with the budget. */
  let planned = 0;
  /** What that took from it, which is less when the debt was at its limit. */
  let taken = 0;
  /** From when the budget allows it. */
  let allowedAt = 0;
  /** Whether the user waits for it. */
  let isOwn = false;
  let isAwaitingMessage = false;
  let isMissed = false;
  let isDisposed = false;

  /** Takes what the read costs by now, which can be more than at the first call for it. */
  function take(): void {
    const missing = countRequests() - planned;
    if (missing <= 0) return;
    planned += missing;
    const share = takeRequests(missing);
    taken += share.taken;
    allowedAt = Date.now() + share.delay;
  }

  function settle(): void {
    window.clearTimeout(timer);
    dueAt = Infinity;
    isMissed = false;
    isOwn = false;
    isAwaitingMessage = false;
    if (taken > 0) returnRequests(taken);
    taken = 0;
    planned = 0;
    allowedAt = 0;
  }

  /** Reads after `delay` or when it was due already, but not before the budget allows it. */
  function schedule(delay: number): void {
    take();
    const wantedAt = Math.min(Date.now() + delay, dueAt);
    // The user does not wait for the budget, but what comes after this does.
    dueAt = isOwn ? wantedAt : Math.max(wantedAt, allowedAt);
    window.clearTimeout(timer);
    timer = window.setTimeout(() => void run(), dueAt - Date.now());
  }

  function request(shortestDelay = MERGE_MS): void {
    if (isDisposed) return;
    if (document.visibilityState === "hidden") {
      isMissed = true;
      return;
    }
    schedule(shortestDelay);
  }

  function requestForUser(delay: number): void {
    if (isDisposed) return;
    isOwn = true;
    schedule(delay);
  }

  async function run(): Promise<void> {
    // The API can have refused others since this one got its time.
    if (!isOwn && areAutomaticReadsPaused()) {
      settle();
      return request();
    }
    // These are sent now, so nothing gives them back.
    const expected = planned;
    const paid = taken;
    taken = 0;
    settle();
    let sent = 0;
    const hasSucceeded = await read((count) => {
      const unpaid = sent + count - Math.max(expected, sent);
      sent += count;
      if (unpaid > 0) takeRequests(unpaid);
    });
    if (sent < paid) returnRequests(paid - sent);
    if (!hasSucceeded || areAutomaticReadsPaused()) request(RETRY_MS);
  }

  /** Also before the tab closes or loads again, when nobody else could give back what it took. */
  function handleVisibilityChange(): void {
    if (document.visibilityState !== "hidden" || dueAt === Infinity) return;
    settle();
    isMissed = true;
  }
  document.addEventListener("visibilitychange", handleVisibilityChange);

  const stopWaiting = onTabReturn(() => {
    if (!isMissed) return;
    isMissed = false;
    request();
  });
  onScopeDispose(() => {
    stopWaiting();
    document.removeEventListener("visibilitychange", handleVisibilityChange);
    settle();
    isDisposed = true;
  });

  return {
    request() {
      if (!isAwaitingMessage) return request();
      isAwaitingMessage = false;
      schedule(MERGE_MS);
    },
    requestOwn() {
      requestForUser(OWN_MESSAGE_MS);
      isAwaitingMessage = true;
    },
    requestNow: () => requestForUser(MERGE_MS),
    retry: () => request(RETRY_MS),
    settle,
  };
}
