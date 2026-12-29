import type { Session } from "./session";

/** What a listener hears about its workspace. It never carries values: ask the API for those. */
export type LiveMessage =
  | { type: "work_items"; changed: readonly string[]; removed: readonly string[] }
  /** The discussions of these work items changed, and nothing else about them. */
  | { type: "comments"; changed: readonly string[] }
  /** A run of an automation rule about these work items began or went on. */
  | { type: "automation_runs"; changed: readonly string[] }
  /** An approval request of these work items is new or changed, and nothing else about them. */
  | { type: "approvals"; changed: readonly string[] }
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
  const delays = createRetryDelays(FIRST_RETRY_MS);
  /** Whether the API did not accept the last access token. */
  let isTokenRefused = false;
  /** Whether trying again makes no sense, because the API does not understand this application. */
  let isMistaken = false;
  const check = createSocketCheck({
    authenticate,
    isCurrent: (current) => current === socket,
    lose: () => lose(),
  });
  let retryTimer: number | undefined;
  let lostTimer: number | undefined;

  function send(type: "subscribe" | "unsubscribe", workspaceId: string): void {
    if (isReady) socket?.send(JSON.stringify({ type, workspaceId }));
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
    check.stop();
    window.clearTimeout(retryTimer);
    retryTimer = undefined;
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
      void check.prove(opened, isTokenRefused);
    });
    opened.addEventListener("message", ({ data }) => {
      if (isCurrent()) receive(data);
    });
    opened.addEventListener("close", ({ code }) => {
      if (isCurrent()) lose(code);
    });
    check.expectAnswer();
  }

  function lose(code?: number): void {
    if (isReady) delays.noteEnd(readyAt);
    close();
    isTokenRefused = code === CLOSE.unauthenticated;
    // The session learns at once that it has ended or acts under another identity, and the pages with it.
    if (code === CLOSE.accessEnded) void session.check();
    isMistaken = code === CLOSE.invalid || code === CLOSE.tooLong;
    subscriptions.forEach(stopWaiting);
    noticeLost();
    // The browser says when there is a network again.
    if (isMistaken || !navigator.onLine) return;
    const longest = code === CLOSE.tooMany ? TOO_MANY_RETRY_MS : undefined;
    retryTimer = window.setTimeout(connect, delays.next(longest));
  }

  function receive(data: unknown): void {
    const message = readMessage(data);
    if (message?.type === "ready") {
      check.noticeAnswer();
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
    delays.reset();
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
    delays.reset();
    connect();
  });
  // Nobody can tell whether the connection survived while the device slept.
  onTabReturn(() => {
    if (isReady && socket) void check.prove(socket, isTokenRefused);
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
    case "automation_runs":
    case "approvals":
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
