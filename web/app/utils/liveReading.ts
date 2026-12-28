/** How long to wait for more messages, so that several changes at once lead to one read. */
const MERGE_MS = 150;
const RETRY_MS = 10_000;
/**
 * How long to wait for the message about a change of the user's own. It usually comes at once, but the API sends
 * it apart from the answer, so on a busy server it can come much later.
 */
const OWN_MESSAGE_MS = 2000;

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
 * All of these reads share one budget, which `countRequests` says how much of this one takes. `read` returns
 * whether it succeeded: otherwise it is tried again, and also when the API refused requests meanwhile, because
 * not every read tells. In a tab that nobody sees, nothing is read. What was missed there is read once, when the
 * user returns to it.
 */
export function createLiveReading(
  read: () => Promise<boolean>,
  countRequests: () => number,
): LiveReading {
  let timer: number | undefined;
  let dueAt = Infinity;
  /** What the read that is due took from the budget. */
  let taken = 0;
  /** From when the budget allows it. */
  let allowedAt = 0;
  /** Whether the user waits for it. */
  let isOwn = false;
  let isAwaitingMessage = false;
  let isMissed = false;
  let isDisposed = false;

  function take(): void {
    taken = countRequests();
    allowedAt = Date.now() + takeRequests(taken);
  }

  function settle(): void {
    window.clearTimeout(timer);
    dueAt = Infinity;
    isMissed = false;
    isOwn = false;
    isAwaitingMessage = false;
    if (taken > 0) returnRequests(taken);
    taken = 0;
  }

  function schedule(delay: number): void {
    const wantedAt = Date.now() + delay;
    if (wantedAt >= dueAt) return;
    window.clearTimeout(timer);
    dueAt = wantedAt;
    timer = window.setTimeout(() => void run(), delay);
  }

  function request(shortestDelay = MERGE_MS): void {
    if (isDisposed) return;
    if (document.visibilityState === "hidden") {
      isMissed = true;
      return;
    }
    if (dueAt === Infinity) take();
    schedule(Math.max(shortestDelay, allowedAt - Date.now()));
  }

  /** The user does not wait for the budget, but what comes after this does. */
  function requestForUser(delay: number): void {
    if (isDisposed) return;
    if (dueAt === Infinity) take();
    isOwn = true;
    schedule(delay);
  }

  async function run(): Promise<void> {
    if (document.visibilityState === "hidden") {
      settle();
      isMissed = true;
      return;
    }
    // The API can have refused others since this one got its time.
    if (!isOwn && areAutomaticReadsPaused()) {
      settle();
      return request();
    }
    // These are sent now.
    taken = 0;
    settle();
    if (!(await read()) || areAutomaticReadsPaused()) request(RETRY_MS);
  }

  const stopWaiting = onTabReturn(() => {
    if (!isMissed) return;
    isMissed = false;
    request();
  });
  onScopeDispose(() => {
    stopWaiting();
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
