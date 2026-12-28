/** How long to wait for more messages, so that several changes at once lead to one read. */
const MERGE_MS = 150;
const RETRY_MS = 10_000;

/**
 * The API allows 100 requests a minute for one address, which the user needs too. What messages cause may
 * take `MOST_AT_ONCE` of them quickly and `PER_SECOND` in the long run.
 */
const MOST_AT_ONCE = 30;
const PER_SECOND = 0.7;

let available = MOST_AT_ONCE;
let countedAt = 0;

/** Takes `count` requests from what this tab may send. Returns how many milliseconds to wait for them. */
function takeRequests(count: number): number {
  const now = Date.now();
  const regained = ((now - countedAt) / 1000) * PER_SECOND;
  available = Math.min(MOST_AT_ONCE, available + regained) - count;
  countedAt = now;
  return available >= 0 ? 0 : (-available / PER_SECOND) * 1000;
}

export interface LiveReading {
  /** Reads soon, once for all calls until then. */
  request(): void;
  /** The same after a change of the user's own, which waits only for the message about it. */
  requestOwn(): void;
  /** Tells that a read has begun anyway, so that the one that was requested is not needed. */
  settle(): void;
}

/**
 * Lets messages of the live connection cause a read, but not one each. `read` returns whether it succeeded:
 * otherwise it is tried again. `countRequests` says how many requests it takes. In a tab that nobody sees,
 * nothing is read, because everything is when the user returns to it.
 */
export function createLiveReading(
  read: () => Promise<boolean>,
  countRequests: () => number,
): LiveReading {
  let timer: number | undefined;
  let dueAt = Infinity;
  let isDisposed = false;

  function settle(): void {
    window.clearTimeout(timer);
    dueAt = Infinity;
  }

  function schedule(delay: number): void {
    const wantedAt = Date.now() + delay;
    if (isDisposed || wantedAt >= dueAt) return;
    window.clearTimeout(timer);
    dueAt = wantedAt;
    timer = window.setTimeout(() => void run(), delay);
  }

  async function run(): Promise<void> {
    settle();
    if (document.visibilityState === "hidden") return;
    if (!(await read())) schedule(RETRY_MS);
  }

  onScopeDispose(() => {
    isDisposed = true;
    settle();
  });

  return {
    request() {
      if (dueAt === Infinity) schedule(Math.max(MERGE_MS, takeRequests(countRequests())));
    },
    requestOwn: () => schedule(MERGE_MS),
    settle,
  };
}
