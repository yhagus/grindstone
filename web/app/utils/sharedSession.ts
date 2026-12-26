/**
 * What the tabs of this browser share about its session. They already share the refresh cookie, which
 * no script can read. Everything here is in local storage, so it must never include a credential.
 */

/** Why the last session ended. "unconfirmed-sign-out" may have left it open on the API. */
export type SessionEnd = "sign-out" | "unconfirmed-sign-out" | "expired";

/** `id` is made up by the tab that signs in. It tells one sign-in from the next. */
export interface SessionRecord {
  id: string;
  status: "open" | SessionEnd;
}

const RECORD_KEY = "session";
const IDENTITY_KEY = "session-identity";
const REFRESH_STARTED_KEY = "session-refresh-started";
const LOCK_NAME = "session";

const STATUSES: readonly unknown[] = [
  "open",
  "sign-out",
  "unconfirmed-sign-out",
  "expired",
] satisfies SessionRecord["status"][];

const ABANDONED_REFRESH_LIMIT_MS = 2_000;
const ABANDONED_REFRESH_CHECK_MS = 50;

export function readSessionRecord(): SessionRecord | undefined {
  const value = readJson(RECORD_KEY);
  return isSessionRecord(value) ? value : undefined;
}

/** The other tabs learn about it through `onSessionRecordChange`. */
export function writeSessionRecord({ id, status }: SessionRecord): void {
  writeItem(RECORD_KEY, JSON.stringify({ id, status }));
}

/**
 * Notes what session `id` acts under. This is apart from the record, so that writing it can never
 * reopen a session that another tab has just ended. Write it before a new record.
 */
export function writeSessionIdentity(id: string, activeIdentity: SessionIdentity): void {
  writeItem(IDENTITY_KEY, JSON.stringify({ id, activeIdentity }));
}

/** What session `id` acted under when a tab last heard from the API. */
export function readSessionIdentity(id: string): SessionIdentity | undefined {
  const value = readJson(IDENTITY_KEY);
  const isAboutSession =
    typeof value === "object" && value !== null && "id" in value && value.id === id;
  if (!isAboutSession || !("activeIdentity" in value)) return undefined;
  return isSessionIdentity(value.activeIdentity) ? value.activeIdentity : undefined;
}

/** Settles once every turn that this tab took without a lock is over. Never rejects. */
let earlierTurns: Promise<unknown> = Promise.resolve();

/** Calls `listener` after another tab wrote the record, or may have done so unnoticed. */
export function onSessionRecordChange(listener: () => void): void {
  window.addEventListener("storage", (event) => {
    if (event.key === RECORD_KEY) listener();
  });
  // A page that the back button brings back from memory was not told what changed meanwhile.
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) listener();
  });
}

/**
 * Runs `task` while nothing else signs in, signs out, refreshes or selects an identity, in this tab
 * or another. Each of these then starts from what the previous one left behind, such as its cookie.
 * `signal` gives up waiting for the turn.
 *
 * Browsers have locks only on HTTPS and localhost. Elsewhere only the turns of one tab wait for each
 * other, and tabs that act in the same instant can use the same cookie. The API then closes the
 * session and the user has to sign in again.
 */
export async function takeSessionTurn<Result>(
  task: () => Promise<Result>,
  signal?: AbortSignal,
): Promise<Result> {
  async function run(): Promise<Result> {
    await waitForAbandonedRefresh();
    return task();
  }

  if (!("locks" in navigator)) return queueInTab(run, signal);
  return navigator.locks.request(LOCK_NAME, { signal }, run);
}

async function queueInTab<Result>(
  run: () => Promise<Result>,
  signal: AbortSignal | undefined,
): Promise<Result> {
  const previous = earlierTurns;

  async function runAfterPrevious(): Promise<Result> {
    await Promise.race([previous, rejectOnAbort(signal)]);
    return run();
  }

  const turn = runAfterPrevious();
  // A turn that was given up leaves the previous one running.
  earlierTurns = Promise.allSettled([previous, turn]);
  return turn;
}

function rejectOnAbort(signal: AbortSignal | undefined): Promise<never> {
  return new Promise((_, reject) => {
    signal?.addEventListener("abort", () => reject(signal.reason), { once: true });
  });
}

/**
 * Notes that a refresh is under way until `send` returns an answer. The note stays behind when the tab
 * is closed, and also when `send` throws: a reload makes it throw although the request goes on.
 */
export async function trackRefresh<Answer>(send: () => Promise<Answer>): Promise<Answer> {
  writeItem(REFRESH_STARTED_KEY, String(Date.now()));
  const answer = await send();
  removeItem(REFRESH_STARTED_KEY);
  return answer;
}

/**
 * A tab that is closed or reloaded while it refreshes gives up its turn, but its request goes on and
 * replaces the cookie. This gives that answer time to arrive before the old cookie is used again.
 */
async function waitForAbandonedRefresh(): Promise<void> {
  while (isRefreshUnderWay()) {
    await new Promise((resolve) => setTimeout(resolve, ABANDONED_REFRESH_CHECK_MS));
  }
}

function isRefreshUnderWay(): boolean {
  const startedAt = readItem(REFRESH_STARTED_KEY);
  if (!startedAt) return false;

  const age = Date.now() - Number(startedAt);
  return age >= 0 && age < ABANDONED_REFRESH_LIMIT_MS;
}

function isSessionRecord(value: unknown): value is SessionRecord {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "string" &&
    "status" in value &&
    STATUSES.includes(value.status)
  );
}

function readJson(key: string): unknown {
  const text = readItem(key);
  if (!text) return undefined;

  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

// Storage throws when the browser blocks site data. The refresh cookie is blocked along with it, so
// there is nothing to coordinate: the session then lasts as long as its access token.

function readItem(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeItem(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // See above.
  }
}

function removeItem(key: string): void {
  try {
    localStorage.removeItem(key);
  } catch {
    // See above.
  }
}
