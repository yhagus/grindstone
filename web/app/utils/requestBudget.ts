/**
 * The API allows 100 requests a minute for one address, which the user needs too. What the tabs of this browser
 * read by themselves may take `MOST_AT_ONCE` of them quickly and `PER_SECOND` in the long run.
 */
const MOST_AT_ONCE = 30;
const PER_SECOND = 0.7;
/** What was sent beyond the budget delays later reads only up to here, which takes about 45 seconds to regain. */
const LARGEST_DEBT = MOST_AT_ONCE;
/** How long to wait after a refusal that does not say it: the API counts by the minute. */
const DEFAULT_PAUSE_MS = 60_000;
const LONGEST_PAUSE_MS = 5 * 60_000;

interface Budget {
  /** Less than zero, down to `-LARGEST_DEBT`, while reads wait for what others took before them. */
  available: number;
  countedAt: number;
  /** Until then, the API refuses every request. */
  pausedUntil: number;
}

/** All tabs share it, because the API counts their requests together. */
const budget = createStoredValue("automatic-reads", readBudget);

function readBudget(stored: unknown): Budget {
  const { available, countedAt, pausedUntil } = toRecord(stored);
  return {
    available: typeof available === "number" ? limitDebt(available) : MOST_AT_ONCE,
    countedAt: typeof countedAt === "number" ? countedAt : 0,
    // Somebody can have set the clock back since.
    pausedUntil:
      typeof pausedUntil === "number" && pausedUntil <= Date.now() + LONGEST_PAUSE_MS
        ? pausedUntil
        : 0,
  };
}

function limitDebt(available: number): number {
  return Math.max(-LARGEST_DEBT, available);
}

/**
 * Takes `count` requests from the budget. `delay` is how many milliseconds to wait before they are sent, and
 * `taken` what `returnRequests()` may give back, which is less than `count` at the largest debt.
 */
export function takeRequests(count: number): { delay: number; taken: number } {
  let available = 0;
  let taken = 0;
  budget.update((latest) => {
    const now = Date.now();
    const regained = (Math.max(0, now - latest.countedAt) / 1000) * PER_SECOND;
    available = Math.min(MOST_AT_ONCE, latest.available + regained) - count;
    const left = limitDebt(available);
    taken = Math.max(0, count - (left - available));
    return { ...latest, available: left, countedAt: now };
  });
  // These requests wait for all that is missing, also for what is beyond the largest debt.
  const missing = available >= 0 ? 0 : (-available / PER_SECOND) * 1000;
  return { delay: Math.max(missing, budget.current.value.pausedUntil - Date.now()), taken };
}

/** Gives back what was taken for requests that nobody sends. */
export function returnRequests(count: number): void {
  budget.update((latest) => ({
    ...latest,
    available: Math.min(MOST_AT_ONCE, latest.available + count),
  }));
}

/** Call this when the API refuses a request because there were too many. The user can still try. */
export function pauseAutomaticReads(refusal: Response): void {
  const pausedUntil = Date.now() + readPause(refusal);
  budget.update((latest) => ({
    ...latest,
    pausedUntil: Math.max(latest.pausedUntil, pausedUntil),
  }));
}

export function areAutomaticReadsPaused(): boolean {
  budget.reload();
  return Date.now() < budget.current.value.pausedUntil;
}

/** `Retry-After` has either seconds or a date. Returns milliseconds, or `undefined` without a usable value. */
export function readRetryAfter({ headers }: Response): number | undefined {
  const wanted = headers.get("Retry-After")?.trim();
  if (!wanted) return undefined;
  const pause = /^\d+$/.test(wanted) ? Number(wanted) * 1000 : Date.parse(wanted) - Date.now();
  return Number.isNaN(pause) ? undefined : Math.max(0, pause);
}

function readPause(refusal: Response): number {
  return Math.min(LONGEST_PAUSE_MS, readRetryAfter(refusal) ?? DEFAULT_PAUSE_MS);
}
