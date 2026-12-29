/*
 * What every connection of a tab to the API does to stay alive. This file imports nothing, so that Node.js can
 * run it too.
 */

type Timer = ReturnType<typeof setTimeout>;

const LAST_RETRY_MS = 30_000;
/** Another tab has to close before there is room for this one. */
export const TOO_MANY_RETRY_MS = 60_000;
/** A connection that lasted this long was a good one, so the delays start again. */
const STABLE_MS = 30_000;
/** How often to ask whether the other side is still there. The browser hides the pings of the API. */
const CHECK_MS = 60_000;
const SHORTEST_CHECK_MS = 500;
const ANSWER_LIMIT_MS = 10_000;

interface SocketCheckOptions {
  /** Sends the access token. Returns after how many milliseconds to send the next, or `undefined` for nobody. */
  authenticate(socket: WebSocket, isRefused: boolean): Promise<number | undefined>;
  /** Whether the connection still uses this socket. */
  isCurrent(socket: WebSocket): boolean;
  /** Gives the present socket up. */
  lose(): void;
}

interface SocketCheck {
  /**
   * Shows the API who this is, now and before each token expires. Its answer also tells that the connection still
   * works. `isTokenRefused` says that the API did not accept the last token.
   */
  prove(socket: WebSocket, isTokenRefused: boolean): Promise<void>;
  /** Loses the connection unless `noticeAnswer()` is called soon. */
  expectAnswer(): void;
  noticeAnswer(): void;
  stop(): void;
}

/** Finds out whether the other side of a socket is still there. */
export function createSocketCheck({
  authenticate,
  isCurrent,
  lose,
}: SocketCheckOptions): SocketCheck {
  let checkTimer: Timer | undefined;
  let answerTimer: Timer | undefined;

  function expectAnswer(): void {
    clearTimeout(answerTimer);
    answerTimer = setTimeout(lose, ANSWER_LIMIT_MS);
  }

  async function prove(socket: WebSocket, isTokenRefused: boolean): Promise<void> {
    if (!isCurrent(socket)) return;
    clearTimeout(checkTimer);
    expectAnswer();
    try {
      const renewalDelay = await authenticate(socket, isTokenRefused);
      if (!isCurrent(socket)) return;
      if (renewalDelay === undefined) return lose();
      expectAnswer();
      // Another call can have been waiting for its token at the same time.
      clearTimeout(checkTimer);
      checkTimer = setTimeout(
        () => void prove(socket, false),
        Math.max(SHORTEST_CHECK_MS, Math.min(CHECK_MS, renewalDelay)),
      );
    } catch {
      if (isCurrent(socket)) lose();
    }
  }

  return {
    prove,
    expectAnswer,
    noticeAnswer: () => clearTimeout(answerTimer),
    stop() {
      clearTimeout(checkTimer);
      clearTimeout(answerTimer);
    },
  };
}

interface RetryDelays {
  /** How many attempts failed since the last good connection. */
  readonly failedAttempts: number;
  /** Tells that a connection ended that the API had accepted at this time. */
  noteEnd(acceptedAt: number): void;
  /** How long to wait for the next attempt, up to `longest`. Each time is longer than the one before. */
  next(longest?: number): number;
  /** Starts again with short delays. */
  reset(): void;
}

/** Decides when to connect again. */
export function createRetryDelays(firstMs: number): RetryDelays {
  let failedAttempts = 0;
  return {
    get failedAttempts() {
      return failedAttempts;
    },
    noteEnd(acceptedAt) {
      if (Date.now() - acceptedAt >= STABLE_MS) failedAttempts = 0;
    },
    next(longest = Math.min(LAST_RETRY_MS, firstMs * 2 ** failedAttempts)) {
      failedAttempts += 1;
      // At random, so that the tabs of everybody do not return in the same instant.
      return longest * (0.3 + 0.7 * Math.random());
    },
    reset() {
      failedAttempts = 0;
    },
  };
}
