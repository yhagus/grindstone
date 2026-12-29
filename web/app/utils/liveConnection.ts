import type { Session } from "./session";

/** What a listener hears about its workspace. It never carries values: ask the API for those. */
export type LiveMessage =
  | { type: "work_items"; changed: readonly string[]; removed: readonly string[] }
  /** The discussions of these work items changed, and nothing else about them. */
  | { type: "comments"; changed: readonly string[] }
  /** The same about pages. */
  | { type: "page_comments"; changed: readonly string[] }
  /**
   * Pages changed: their title, place or what the user may do there. The user may view those in `changed`, and
   * no longer those in `removed`.
   */
  | { type: "pages"; changed: readonly string[]; removed: readonly string[] }
  /** A shared saved view changed. */
  | { type: "views" }
  /** The notifications of the user changed there, in any tab or by a worker. */
  | { type: "inbox" }
  /** Anything can have changed, the rights of the user included. */
  | { type: "refresh" }
  /**
   * Messages arrive from now on. Whatever was read before can be out of date. `isFirst` tells that the
   * connection was not there before, so that only the last moments can have gone unnoticed.
   */
  | { type: "subscribed"; isFirst: boolean }
  /** The user is no member who may be here, or not any more. Nothing else arrives after that. */
  | { type: "refused" };

export type LiveListener = (message: LiveMessage) => void;

export interface LiveConnection {
  /** Whether changes have not arrived for a while although somebody listens. */
  readonly isLost: Readonly<Ref<boolean>>;
  /** Calls `listener` with each message about the workspace, until the returned function is called. */
  listen(workspaceId: string, listener: LiveListener): () => void;
  /** Whether messages about the workspace arrive now. */
  isSubscribed(workspaceId: string): boolean;
  /**
   * Ends once messages about a workspace with a listener arrive, so that nothing is missed that changes
   * after a read. It ends too when that is not to be expected soon. Never rejects.
   */
  untilSubscribed(workspaceId: string): Promise<void>;
}

interface LiveOptions {
  address: string;
  session: Pick<Session, "id" | "activeIdentity" | "check">;
  /** See `authenticateSocket` of the session, which alone knows the access token. */
  authenticate(socket: WebSocket, isRefused: boolean): Promise<number | undefined>;
}

interface Subscription {
  listeners: Set<LiveListener>;
  state: "waiting" | "subscribed" | "refused";
  wasSubscribed: boolean;
  /** Those who wait in `untilSubscribed()`. */
  waiting: Set<() => void>;
}

/** The close codes of the API that decide what comes next. README.md of the API explains all. */
const CLOSE = {
  invalid: 4400,
  unauthenticated: 4401,
  accessEnded: 4403,
  tooMany: 4429,
  tooLong: 1009,
};

const FIRST_RETRY_MS = 2_000;
const LAST_RETRY_MS = 30_000;
/** Another tab has to close before there is room for this one. */
const TOO_MANY_RETRY_MS = 60_000;
/** A connection that lasted this long was a good one, so the delays start again. */
const STABLE_MS = 30_000;
/** How often to ask whether the other side is still there. The browser hides the pings of the API. */
const CHECK_MS = 60_000;
const SHORTEST_CHECK_MS = 500;
const ANSWER_LIMIT_MS = 10_000;
/** A short interruption is nothing to tell the user about. */
const LOST_AFTER_MS = 3_000;
/** The next page can listen again, so that nobody has to connect anew for it. */
const LINGER_MS = 2_000;
const SUBSCRIBE_PATIENCE_MS = 1_000;

/** The address of a connection to an API at `apiBaseUrl`, which is empty for the address of the page. */
export function toLiveAddress(apiBaseUrl: string, path = "/api/v1/live"): string {
  const address = new URL(`${apiBaseUrl}${path}`, window.location.origin);
  address.protocol = address.protocol === "https:" ? "wss:" : "ws:";
  return address.href;
}

/**
 * The live connection of this tab, which everybody shares who has to know about changes in a workspace. It is
 * open only while somebody listens, and a moment longer, and connects again by itself. It belongs to one session and identity:
 * when the tab gets another one, it ends at once, and a new one begins.
 */
export function createLiveConnection({
  address,
  session,
  authenticate,
}: LiveOptions): LiveConnection {
  const subscriptions = new Map<string, Subscription>();
  const isLost = ref(false);

  let socket: WebSocket | undefined;
  let isReady = false;
  let readyAt = 0;
  let failedAttempts = 0;
  /** Whether the API did not accept the last access token. */
  let isTokenRefused = false;
  /** Whether trying again makes no sense, because the API does not understand this application. */
  let isMistaken = false;
  let retryTimer: number | undefined;
  let checkTimer: number | undefined;
  let answerTimer: number | undefined;
  let lostTimer: number | undefined;

  function send(type: "subscribe" | "unsubscribe", workspaceId: string): void {
    if (isReady) socket?.send(JSON.stringify({ type, workspaceId }));
  }

  function clearTimers(): void {
    for (const timer of [retryTimer, checkTimer, answerTimer]) window.clearTimeout(timer);
    retryTimer = undefined;
  }

  function noticeFound(): void {
    window.clearTimeout(lostTimer);
    lostTimer = undefined;
    isLost.value = false;
  }

  /** Nothing is lost any more once the API has answered about every workspace. */
  function noticeAnswered(): void {
    const isAnyWaiting = [...subscriptions.values()].some(({ state }) => state === "waiting");
    if (!isAnyWaiting) noticeFound();
  }

  function noticeLost(): void {
    lostTimer ??= window.setTimeout(() => {
      isLost.value = true;
    }, LOST_AFTER_MS);
  }

  function stopWaiting({ waiting }: Subscription): void {
    for (const end of waiting) end();
    waiting.clear();
  }

  /** Ends the connection without a word. Nothing that it still sends counts. */
  function close(): void {
    const former = socket;
    socket = undefined;
    isReady = false;
    clearTimers();
    for (const subscription of subscriptions.values()) {
      if (subscription.state === "subscribed") subscription.state = "waiting";
    }
    former?.close();
  }

  function connect(): void {
    window.clearTimeout(retryTimer);
    retryTimer = undefined;
    if (socket || isMistaken || subscriptions.size === 0 || !session.id.value) return;
    const opened = new WebSocket(address);
    socket = opened;
    const isCurrent = (): boolean => opened === socket;
    opened.addEventListener("open", () => {
      if (isCurrent()) void prove(opened);
    });
    opened.addEventListener("message", ({ data }) => {
      if (isCurrent()) receive(data);
    });
    opened.addEventListener("close", ({ code }) => {
      if (isCurrent()) lose(code);
    });
    expectAnswer();
  }

  function expectAnswer(): void {
    window.clearTimeout(answerTimer);
    answerTimer = window.setTimeout(() => lose(), ANSWER_LIMIT_MS);
  }

  /** Shows the API who this is. Its answer also tells that the connection still works. */
  async function prove(current: WebSocket): Promise<void> {
    window.clearTimeout(checkTimer);
    expectAnswer();
    try {
      const renewalDelay = await authenticate(current, isTokenRefused);
      if (current !== socket) return;
      if (renewalDelay === undefined) return lose();
      expectAnswer();
      checkTimer = window.setTimeout(
        () => void prove(current),
        Math.max(SHORTEST_CHECK_MS, Math.min(CHECK_MS, renewalDelay)),
      );
    } catch {
      if (current === socket) lose();
    }
  }

  function lose(code?: number): void {
    if (isReady && Date.now() - readyAt >= STABLE_MS) failedAttempts = 0;
    close();
    isTokenRefused = code === CLOSE.unauthenticated;
    // The session learns at once that it has ended or acts under another identity, and the pages with it.
    if (code === CLOSE.accessEnded) void session.check();
    isMistaken = code === CLOSE.invalid || code === CLOSE.tooLong;
    subscriptions.forEach(stopWaiting);
    noticeLost();
    // The browser says when there is a network again.
    if (isMistaken || !navigator.onLine) return;
    const longest =
      code === CLOSE.tooMany
        ? TOO_MANY_RETRY_MS
        : Math.min(LAST_RETRY_MS, FIRST_RETRY_MS * 2 ** failedAttempts);
    failedAttempts += 1;
    // At random, so that the tabs of everybody do not return in the same instant.
    retryTimer = window.setTimeout(connect, longest * (0.3 + 0.7 * Math.random()));
  }

  function receive(data: unknown): void {
    const message = readMessage(data);
    if (message?.type === "ready") {
      window.clearTimeout(answerTimer);
      isTokenRefused = false;
      if (isReady) return;
      isReady = true;
      readyAt = Date.now();
      for (const [workspaceId, { state }] of subscriptions) {
        if (state === "waiting") send("subscribe", workspaceId);
      }
      return;
    }
    if (!message) return;
    const { workspaceId, ...content } = message;
    const subscription = subscriptions.get(workspaceId);
    // A message can still be on its way when its subscription has ended.
    if (!subscription || subscription.state === "refused") return;

    if (content.type === "subscribed") {
      subscription.state = "subscribed";
      const isFirst = !subscription.wasSubscribed;
      subscription.wasSubscribed = true;
      noticeAnswered();
      tell(subscription, { type: "subscribed", isFirst });
      stopWaiting(subscription);
    } else if (content.type === "refused") {
      subscription.state = "refused";
      noticeAnswered();
      tell(subscription, content);
      stopWaiting(subscription);
    } else if (subscription.state === "subscribed") {
      tell(subscription, content);
    }
  }

  function tell({ listeners }: Subscription, message: LiveMessage): void {
    for (const listener of listeners) listener(message);
  }

  /** Begins anew, after everything that happens now has come to its end. */
  function restart(): void {
    close();
    noticeFound();
    failedAttempts = 0;
    isTokenRefused = false;
    isMistaken = false;
    for (const subscription of subscriptions.values()) {
      subscription.state = "waiting";
      stopWaiting(subscription);
    }
    retryTimer = window.setTimeout(connect);
  }

  // Before anything else learns of it, so that no message for the former identity reaches a page.
  watch([session.id, session.activeIdentity], restart, { flush: "sync" });

  window.addEventListener("offline", () => {
    if (socket) lose();
  });
  window.addEventListener("online", () => {
    failedAttempts = 0;
    connect();
  });
  // Nobody can tell whether the connection survived while the device slept.
  onTabReturn(() => {
    if (isReady && socket) void prove(socket);
    else connect();
  });

  return {
    isLost: readonly(isLost),

    listen(workspaceId, listener) {
      const known = subscriptions.get(workspaceId);
      const subscription = known ?? {
        listeners: new Set(),
        state: "waiting",
        wasSubscribed: false,
        waiting: new Set(),
      };
      subscriptions.set(workspaceId, subscription);
      subscription.listeners.add(listener);
      if (!known) {
        if (socket) send("subscribe", workspaceId);
        else if (retryTimer === undefined) connect();
      }

      return () => {
        subscription.listeners.delete(listener);
        if (subscription.listeners.size > 0 || subscriptions.get(workspaceId) !== subscription) {
          return;
        }
        subscriptions.delete(workspaceId);
        stopWaiting(subscription);
        send("unsubscribe", workspaceId);
        if (subscriptions.size > 0) return;
        noticeFound();
        window.setTimeout(() => {
          if (subscriptions.size === 0) close();
        }, LINGER_MS);
      };
    },

    isSubscribed: (workspaceId) => subscriptions.get(workspaceId)?.state === "subscribed",

    async untilSubscribed(workspaceId) {
      const subscription = subscriptions.get(workspaceId);
      if (subscription?.state !== "waiting" || !socket) return;
      await new Promise<void>((resolve) => {
        subscription.waiting.add(resolve);
        window.setTimeout(resolve, SUBSCRIBE_PATIENCE_MS);
      });
    },
  };
}

type ReceivedMessage =
  | { type: "ready" }
  | ({ workspaceId: string } & (
      | Exclude<LiveMessage, { isFirst: boolean }>
      | { type: "subscribed" }
    ));

/** Returns `undefined` for a message that this application does not know, such as one of a later API. */
function readMessage(data: unknown): ReceivedMessage | undefined {
  const { type, workspaceId, changed, removed } = toRecord(
    typeof data === "string" ? parseJson(data) : undefined,
  );
  if (type === "ready") return { type };
  if (typeof workspaceId !== "string") return undefined;
  switch (type) {
    case "work_items":
    case "pages":
      return {
        type,
        workspaceId,
        changed: readNames(changed) ?? [],
        removed: readNames(removed) ?? [],
      };
    case "comments":
    case "page_comments":
      return { type, workspaceId, changed: readNames(changed) ?? [] };
    case "views":
    case "inbox":
    case "refresh":
    case "subscribed":
    case "refused":
      return { type, workspaceId };
    default:
      return undefined;
  }
}
