import type { ApiClient } from "./api";
import type { Session } from "./session";

/** What came of asking the user for the permission of the browser. */
export type PushAnswer = "granted" | "denied" | "dismissed";

export interface BrowserPush {
  /** Whether this browser can show notifications at this address. */
  readonly isSupported: boolean;
  /** Whether the user blocked notifications in the browser. */
  readonly isBlocked: Readonly<Ref<boolean>>;
  /** Whether this browser gets the notifications of the present session. */
  readonly isOn: ComputedRef<boolean>;
  /**
   * Asks the user for the permission and subscribes this browser for `publicKey`. Call it from a click,
   * because browsers ask only then. Throws `PushServiceError`, or what `unwrap` throws.
   */
  turnOn(publicKey: string): Promise<PushAnswer>;
  /** Ends the subscription of this browser, also for later sign-ins. */
  turnOff(): Promise<void>;
  /** Subscribes this browser again when the installation has another key than when push was turned on. */
  followKey(publicKey: string): void;
}

/** The browser could not subscribe, mostly because it does not reach the push service of its maker. */
export class PushServiceError extends Error {
  override readonly name = "PushServiceError";
}

/** Who turned push on in this browser last. It holds no credential and stays after a sign-out. */
interface PushChoice {
  userId: string;
  publicKey: string;
  /** The session that the API sends to, with what it was told. */
  saved?: SavedSubscription;
}

interface SavedSubscription {
  sessionId: string;
  endpoint: string;
  publicKey: string;
}

const WORKER_PATH = "/push-worker.js";
const CHOICE_KEY = "browser-push";
const LOCK_NAME = "browser-push";

/**
 * Lets this browser show notifications while the application is closed. The API ties a subscription to a
 * session, so each sign-in of the same user renews it, and a sign-out ends it here too: nothing may arrive
 * for somebody who has left.
 */
export function createBrowserPush(api: ApiClient, session: Session): BrowserPush {
  const isSupported =
    window.isSecureContext && "serviceWorker" in navigator && "PushManager" in window;
  const choice = createStoredValue<PushChoice | null>(CHOICE_KEY, readChoice);
  const isBlocked = ref(false);
  const isAllowed = ref(false);

  async function readPermission(): Promise<void> {
    const { state } = await navigator.permissions.query({ name: "notifications" });
    isBlocked.value = state === "denied";
    isAllowed.value = state === "granted";
  }

  /** Runs one change at a time, over all tabs, because they share the subscription. */
  function takeTurn(task: () => Promise<void>): Promise<void> {
    return navigator.locks.request(LOCK_NAME, async () => {
      choice.reload();
      await task();
    });
  }

  /** Returns the subscription for the key, which stays the same for as long as the browser keeps it. */
  async function subscribe({ publicKey, saved }: PushChoice): Promise<PushSubscription> {
    await navigator.serviceWorker.register(WORKER_PATH);
    const { pushManager } = await navigator.serviceWorker.ready;
    const present = await pushManager.getSubscription();
    if (present && present.endpoint === saved?.endpoint && saved.publicKey === publicKey) {
      return present;
    }
    await present?.unsubscribe();
    return pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: publicKey });
  }

  /** Subscribes this browser and tells the API, for the session that is open now. */
  async function connect(wanted: PushChoice, sessionId: string): Promise<void> {
    const subscription = await subscribe(wanted).catch((cause: unknown) => {
      throw new PushServiceError("The browser did not subscribe.", { cause });
    });
    const { endpoint, keys } = subscription.toJSON();
    const { p256dh, auth } = keys ?? {};
    if (!endpoint || !p256dh || !auth) throw new PushServiceError("The subscription has no keys.");

    const body = { endpoint, keys: { p256dh, auth } };
    await unwrap(api.PUT("/api/v1/auth/push-subscription", { body }));
    // The session can have ended meanwhile. `settle` then ends the subscription in its own turn.
    if (session.id.value !== sessionId) return;
    const { userId, publicKey } = wanted;
    choice.update(() => ({ userId, publicKey, saved: { sessionId, endpoint, publicKey } }));
  }

  async function readUserId(): Promise<string> {
    return (await unwrap(api.GET("/api/v1/auth/me"))).id;
  }

  /** Brings this browser in line with the session and with what its user chose. */
  async function settle(): Promise<void> {
    await readPermission();
    const sessionId = session.id.value;
    const wanted = choice.current.value;
    if (!session.isSignedIn.value || !sessionId || !wanted) return endSubscription();

    const present = await findSubscription();
    const { saved } = wanted;
    const isSettled =
      present &&
      saved?.sessionId === sessionId &&
      saved.endpoint === present.endpoint &&
      saved.publicKey === wanted.publicKey;
    if (isSettled) return;

    if ((await readUserId()) !== wanted.userId) return endSubscription();
    if (isAllowed.value) await connect(wanted, sessionId);
  }

  /** What fails here is tried again on the next return to the tab. The settings show push as off until then. */
  function settleSoon(): void {
    if (!isSupported) return;
    takeTurn(settle).catch(() => undefined);
  }

  watch([session.id, session.isSignedIn], settleSoon, { immediate: true });
  onTabReturn(settleSoon);

  return {
    isSupported,
    isBlocked,
    isOn: computed(() => {
      const saved = choice.current.value?.saved;
      const isCurrent = saved !== undefined && saved.sessionId === session.id.value;
      return isAllowed.value && session.isSignedIn.value && isCurrent;
    }),

    async turnOn(publicKey) {
      const permission = await Notification.requestPermission();
      await readPermission();
      if (permission !== "granted") return isBlocked.value ? "denied" : "dismissed";

      await takeTurn(async () => {
        const sessionId = session.id.value;
        const userId = await readUserId();
        // A subscription that somebody else left behind here is replaced.
        const saved = choice.current.value?.saved;
        if (sessionId) await connect({ userId, publicKey, saved }, sessionId);
      });
      return "granted";
    },

    turnOff: () =>
      takeTurn(async () => {
        await endSubscription();
        choice.update(() => null);
        // The browser takes no more messages by now. The API drops the subscription at the next one.
        await unwrap(api.DELETE("/api/v1/auth/push-subscription")).catch(() => undefined);
      }),

    followKey(publicKey) {
      const present = choice.current.value;
      if (!present || present.publicKey === publicKey) return;
      choice.update(() => ({ ...present, publicKey }));
      settleSoon();
    },
  };
}

async function findSubscription(): Promise<PushSubscription | null> {
  const registration = await navigator.serviceWorker.getRegistration(WORKER_PATH);
  return (await registration?.pushManager.getSubscription()) ?? null;
}

async function endSubscription(): Promise<void> {
  const registration = await navigator.serviceWorker.getRegistration(WORKER_PATH);
  if (!registration) return;
  await (await registration.pushManager.getSubscription())?.unsubscribe();
  for (const notification of await registration.getNotifications()) notification.close();
}

function readChoice(stored: unknown): PushChoice | null {
  const { userId, publicKey, saved } = toRecord(stored);
  if (typeof userId !== "string" || typeof publicKey !== "string") return null;
  return { userId, publicKey, saved: readSaved(saved) };
}

function readSaved(stored: unknown): SavedSubscription | undefined {
  const { sessionId, endpoint, publicKey } = toRecord(stored);
  const isComplete =
    typeof sessionId === "string" && typeof endpoint === "string" && typeof publicKey === "string";
  return isComplete ? { sessionId, endpoint, publicKey } : undefined;
}
