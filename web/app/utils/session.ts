import type { components } from "../generated/api";
import type { ApiClient } from "./api";
import { encodeAccessToken } from "./pageProtocol";
import type { IdentityRecord, SessionEnd } from "./sharedSession";

/**
 * This tab's view of the session named `id`. Signed in without an access token means that the session
 * is open as far as this tab knows, and that the next request has to fetch a token first.
 * `identity` and `availableIdentities` are missing only until the API has said what they are.
 */
type TabState = SignedInTab | { isSignedIn: false; id?: string; endedBy?: SessionEnd };

interface SignedInTab {
  isSignedIn: true;
  id: string;
  identity?: IdentityRecord;
  availableIdentities?: DashboardIdentity[];
  accessToken?: string;
  /** When `accessToken` is due for a new one, by the clock of this device. */
  renewAt?: number;
}

export interface Session {
  readonly isSignedIn: ComputedRef<boolean>;
  /** Tells one sign-in from the next. `undefined` when nobody is signed in. */
  readonly id: ComputedRef<string | undefined>;
  readonly endedBy: ComputedRef<SessionEnd | undefined>;
  /**
   * What the session acts under, as the API last said. `undefined` when nobody is signed in, and
   * while the API cannot be reached to find out.
   */
  readonly activeIdentity: ComputedRef<SessionIdentity | undefined>;
  /** The identities that the session can act under, as the API last said. Empty while unknown. */
  readonly availableIdentities: ComputedRef<DashboardIdentity[]>;
  /** Another tab signed somebody in, and this one reloads. Nothing may hold that back. */
  readonly isReloading: Readonly<Ref<boolean>>;
  /** Throws what `unwrap` throws when the API refuses or cannot be reached. */
  signIn(credentials: components["schemas"]["v1LoginRequest"]): Promise<void>;
  /**
   * Makes the session act under `identityType`. The route guard then opens its dashboard. When the
   * session turns out to have ended, this resolves and the route guard opens the sign-in page.
   * Throws what `unwrap` throws when the API refuses or cannot be reached.
   */
  selectIdentity(identityType: DashboardIdentity): Promise<void>;
  /**
   * Always ends the session in every tab, even when the API does not confirm it. A sign-in that
   * another tab finishes in the meantime is a new session, which this tab then takes over.
   */
  signOut(): Promise<void>;
  /**
   * Asks the API whether the session is still open and which identities it can act under. Does
   * nothing while signed out. Never throws: without an answer, everything stays as it is.
   */
  check(): Promise<void>;
}

/** What the API says about a session when it hands out an access token. */
interface Access {
  accessToken: string;
  renewAt: number;
  identity: IdentityRecord;
  availableIdentities: DashboardIdentity[];
}

interface SessionParts {
  session: Session;
  /** Picks up the session that the refresh cookie belongs to, if any. Never throws. */
  restore(): Promise<void>;
  /**
   * `fetch` with the access token. When the token has expired, it gets a new one and sends the
   * request once more, unless the session now acts under another identity than when the request was
   * made. Throws when that fails for any reason but a refusal.
   */
  fetchWithSession(request: Request): Promise<Response>;
  /**
   * Authenticates the live connection with its first message, or prolongs it, with a new access token when
   * the present one is about to expire or `isRefused`. The token goes nowhere but into the socket. Returns
   * after how many milliseconds to call this again, or `undefined` when nothing was sent, because the
   * session or the connection has ended. Throws when no new token arrives.
   */
  authenticateSocket(socket: WebSocket, isRefused: boolean): Promise<number | undefined>;
  /** The same for the connection to an open page, which has messages of its own. */
  authenticatePageSocket(socket: WebSocket, isRefused: boolean): Promise<number | undefined>;
}

const LOGOUT_PATH = "/api/v1/auth/logout";
const SIGN_OUT_LIMIT_MS = 10_000;

// Giving up on a refresh can lose the new cookie, so the request gets far more time than the API
// takes at most (REQUEST_TIMEOUT). Whoever waits for its result is released earlier.
const ANSWER_LIMIT_MS = 30_000;
const RENEWAL_PATIENCE_MS = 10_000;

// A connection that lasts gets its next token this long before the present one expires, or after half
// of a short lifetime. The API cuts both ends of it to whole seconds. Browsers wake a tab in the background only once a minute.
const RENEWAL_LEAD_MS = 120_000;

// A check holds the turn, so it must not keep a sign-out in another tab waiting for long.
const CHECK_LIMIT_MS = 5_000;

/**
 * Owns the access token. It exists only in this closure: never in storage, in a cookie or in the
 * returned objects.
 *
 * Every sign-in gives the session a new id, and the shared record says whether that session is still
 * open. An answer counts only if the record is the same as when its request was sent, so one that
 * arrives after the session ended or was replaced changes nothing, however late it is. Within a
 * session, an answer from before the latest change of the identity counts for as little.
 *
 * `authApi` is a client without `fetchWithSession`.
 */
export function createSession(authApi: ApiClient): SessionParts {
  const state = shallowRef<TabState>({ isSignedIn: false });
  const isReloading = ref(false);
  let renewal: Promise<void> | undefined;
  /** The session that this tab is ending, until it knows how that went. */
  let endingId: string | undefined;

  onSessionRecordChange(followRecord);
  onTabReturn(() => void check());

  /** Brings this tab in line with what another tab, or this one, recorded. */
  function followRecord(): void {
    const record = readSessionRecord();
    if (!record) return;
    const tab = state.value;

    if (record.status !== "open") {
      // The record is this tab's own, and `signOut` follows it once the API has answered. Leaving the
      // page now would strand the user on the sign-in page when another tab has just signed in.
      if (tab.isSignedIn && record.id === endingId) return;
      if (tab.isSignedIn || tab.id === record.id) {
        state.value = { isSignedIn: false, id: record.id, endedBy: record.status };
      }
      return;
    }

    const identity = readSessionIdentity(record.id);
    if (tab.isSignedIn && tab.id === record.id) {
      if (identity) followIdentity(tab, identity);
      return;
    }
    state.value = { isSignedIn: true, id: record.id, identity };
    // Another sign-in replaced the session, perhaps of another user. A reload is the only way to
    // drop everything the pages loaded for the previous one.
    if (tab.isSignedIn) {
      isReloading.value = true;
      window.location.reload();
    }
  }

  /** Goes on under the latest identity that any tab has heard of. It needs an access token of its own. */
  function followIdentity(tab: SignedInTab, noted: IdentityRecord): void {
    const generation = tab.identity?.generation ?? -1;
    if (noted.generation > generation) {
      const { id, availableIdentities } = tab;
      state.value = { isSignedIn: true, id, identity: noted, availableIdentities };
    }
    // Two tabs wrote in the same instant, and the older identity came last.
    if (tab.identity && noted.generation < generation) writeSessionIdentity(tab.id, tab.identity);
  }

  /** Gets a new access token, or ends the session when the API refuses. Throws when it does neither. */
  async function renew(): Promise<void> {
    renewal ??= takeSessionTurn(renewInTurn).finally(() => {
      renewal = undefined;
    });
    await Promise.race([renewal, rejectAfter(RENEWAL_PATIENCE_MS)]);
  }

  async function renewInTurn(): Promise<void> {
    // A switch can overtake a refresh that did not wait for it. The next one then knows of it.
    if ((await refreshInTurn()) === "outdated") await refreshInTurn();
  }

  async function refreshInTurn(): Promise<"settled" | "outdated"> {
    followRecord();
    const before = readSessionRecord();
    if (before && before.status !== "open") return "settled";

    const access = await refreshAccess(AbortSignal.timeout(ANSWER_LIMIT_MS));

    const after = readSessionRecord();
    if (after?.id !== before?.id || after?.status !== before?.status) {
      followRecord();
      return "settled";
    }

    const id = before?.id ?? createSessionId();
    if (!access) {
      writeSessionRecord({ id, status: "expired" });
      followRecord();
      return "settled";
    }
    if (!continueSession(id, access)) return "outdated";
    // Never writes "open" over an existing record: another tab may have ended the session a moment
    // ago, and the browser can take a while to show that here.
    if (!before) writeSessionRecord({ id, status: "open" });
    return "settled";
  }

  async function check(): Promise<void> {
    if (!state.value.isSignedIn) return;
    const signal = AbortSignal.timeout(CHECK_LIMIT_MS);
    try {
      const isUpToDate = await takeSessionTurn(() => checkInTurn(signal), signal);
      // Pages that need a new token at the same time share this refresh.
      if (!isUpToDate) await renew();
    } catch {
      // The API gave no verdict, which is no reason to sign anyone out.
    }
  }

  /**
   * Updates the available identities. The active one changes only with a new access token, so an
   * answer can never bring back an earlier one. Returns `false` when the tab needs such a token.
   */
  async function checkInTurn(signal: AbortSignal): Promise<boolean> {
    followRecord();
    const tab = state.value;
    if (!tab.isSignedIn || hasEnded(tab.id)) return true;

    const user = tab.accessToken && (await readUser(tab.accessToken, signal));
    if (!user) return false;
    const { activeIdentity, availableIdentities } = user;
    // With one identity left there is nothing to choose, and a refresh selects it.
    if (!activeIdentity && availableIdentities.length === 1) return false;

    const current = state.value;
    if (current.isSignedIn && current.accessToken === tab.accessToken) {
      state.value = { ...current, availableIdentities };
    }
    return true;
  }

  /** Returns `undefined` when the API refuses the access token. */
  async function readUser(
    accessToken: string,
    signal: AbortSignal,
  ): Promise<components["schemas"]["v1UserView"] | undefined> {
    const headers = { Authorization: `Bearer ${accessToken}` };
    try {
      return await unwrap(authApi.GET("/api/v1/auth/me", { headers, signal }));
    } catch (error) {
      if (isRefusal(error, "AUTH_UNAUTHENTICATED")) return undefined;
      throw error;
    }
  }

  /** Opens session `id` with what the API has just granted. Tells the other tabs its identity. */
  function openSession(id: string, access: Access): void {
    state.value = { isSignedIn: true, id, ...access };
    writeSessionIdentity(id, access.identity);
  }

  /**
   * Continues session `id` with what the API has granted. Returns `false` and keeps the latest
   * identity when the session has changed it since: the API no longer accepts such an access token.
   */
  function continueSession(id: string, access: Access): boolean {
    followRecord();
    const tab = state.value;
    const latest = tab.isSignedIn && tab.id === id ? tab.identity : undefined;
    if (latest && access.identity.generation < latest.generation) return false;

    openSession(id, access);
    return true;
  }

  /** Returns `undefined` when the API refuses the refresh cookie. Needs the turn. */
  async function refreshAccess(signal: AbortSignal): Promise<Access | undefined> {
    try {
      const { accessToken, activeIdentity, availableIdentities } = await unwrap(
        trackRefresh(() =>
          // `keepalive` lets the answer deliver its cookie after this tab is closed or reloaded.
          authApi.POST("/api/v1/auth/refresh", { body: {}, keepalive: true, signal }),
        ),
      );
      return toAccess(accessToken, activeIdentity, availableIdentities);
    } catch (error) {
      if (isRefusal(error, "AUTH_INVALID_REFRESH_TOKEN")) return undefined;
      throw error;
    }
  }

  /**
   * Selects `identityType` for the session that this tab has when its turn comes. The API refuses the
   * access token when it has expired and when another tab changed the identity. A new one then shows
   * what the session acts under now, and whether there is still something to select. Needs the turn.
   */
  async function selectIdentityInTurn(identityType: DashboardIdentity): Promise<void> {
    try {
      return await requestIdentity(identityType);
    } catch (error) {
      if (!isRefusal(error, "AUTH_UNAUTHENTICATED")) throw error;
    }

    await renewInTurn();
    const renewed = state.value;
    if (!renewed.isSignedIn || renewed.identity?.activeIdentity === identityType) return;
    if (!renewed.availableIdentities?.includes(identityType)) {
      throw new ApiError(403, {
        errorCode: "AUTH_IDENTITY_UNAVAILABLE",
        message: `The session can no longer act as ${identityType}.`,
      });
    }
    await requestIdentity(identityType);
  }

  /** Asks the API once, with the access token as it is. Needs the turn. */
  async function requestIdentity(identityType: DashboardIdentity): Promise<void> {
    const tab = state.value;
    if (!tab.isSignedIn) return;

    // Without a token, the API refuses the request as it does with an expired one.
    const headers = tab.accessToken ? { Authorization: `Bearer ${tab.accessToken}` } : {};
    const { accessToken, user } = await unwrap(
      authApi.POST("/api/v1/auth/identity", {
        body: { identityType },
        headers,
        signal: AbortSignal.timeout(ANSWER_LIMIT_MS),
      }),
    );
    if (hasEnded(tab.id)) return followRecord();
    continueSession(tab.id, toAccess(accessToken, user.activeIdentity, user.availableIdentities));
  }

  async function fetchWithSession(request: Request): Promise<Response> {
    const identityOfPage = readActiveIdentity();
    followRecord();
    const tab = state.value;
    // The API refuses a request without a token. What a page asked for under one identity must never
    // happen under the other.
    if (!tab.isSignedIn || !isStillActive(identityOfPage)) return fetch(request);

    // Sending a request uses up its body, so the copy is made first.
    const secondRequest = request.clone();
    const refusal = tab.accessToken ? await send(request, tab.accessToken) : undefined;
    if (refusal && refusal.status !== 401) return refusal;

    // Another request may have renewed the token while this one was on its way.
    const current = state.value;
    const hasNewToken =
      current.isSignedIn && current.accessToken && current.accessToken !== tab.accessToken;
    if (current.isSignedIn && !hasNewToken) await renew();

    const renewed = state.value;
    const isSameSession = renewed.isSignedIn && renewed.id === tab.id;
    if (isSameSession && renewed.accessToken && isStillActive(tab.identity?.activeIdentity)) {
      return send(secondRequest, renewed.accessToken);
    }
    return refusal ?? fetch(secondRequest);
  }

  async function sendAccessToken(
    socket: WebSocket,
    isRefused: boolean,
    toMessage: (accessToken: string) => string | Uint8Array<ArrayBuffer>,
  ): Promise<number | undefined> {
    followRecord();
    const before = state.value;
    if (!before.isSignedIn) return undefined;
    const isDue = !before.accessToken || Date.now() >= (before.renewAt ?? 0);
    if (isDue || isRefused) await renew();

    const tab = state.value;
    if (!tab.isSignedIn || tab.id !== before.id || !tab.accessToken) return undefined;
    if (socket.readyState !== WebSocket.OPEN) return undefined;
    socket.send(toMessage(tab.accessToken));
    return Math.max(0, (tab.renewAt ?? 0) - Date.now());
  }

  function readActiveIdentity(): SessionIdentity | undefined {
    return state.value.isSignedIn ? state.value.identity?.activeIdentity : undefined;
  }

  /** Whether the session acts under `identity`. A page that did not know its own accepts any. */
  function isStillActive(identity: SessionIdentity | undefined): boolean {
    return !identity || readActiveIdentity() === identity;
  }

  /** Closes the session on the API. Throws when it may still be open. Needs the turn. */
  async function closeSession(accessToken: string | undefined, signal: AbortSignal): Promise<void> {
    if (accessToken && (await logOut(accessToken, signal))) return;

    const renewed = await refreshAccess(signal);
    // The API refuses the cookie of a closed session.
    if (!renewed) return;
    if (!(await logOut(renewed.accessToken, signal)))
      throw new Error("The API refused to log out.");
  }

  /** Returns `false` when the API refuses the access token. */
  async function logOut(accessToken: string, signal: AbortSignal): Promise<boolean> {
    const headers = { Authorization: `Bearer ${accessToken}` };
    try {
      await unwrap(authApi.POST(LOGOUT_PATH, { headers, signal }));
      return true;
    } catch (error) {
      if (isRefusal(error, "AUTH_UNAUTHENTICATED")) return false;
      throw error;
    }
  }

  const session: Session = {
    check,
    isSignedIn: computed(() => state.value.isSignedIn),
    id: computed(() => (state.value.isSignedIn ? state.value.id : undefined)),
    endedBy: computed(() => (state.value.isSignedIn ? undefined : state.value.endedBy)),

    activeIdentity: computed(readActiveIdentity),
    availableIdentities: computed(() =>
      state.value.isSignedIn ? (state.value.availableIdentities ?? []) : [],
    ),
    isReloading,

    async signIn(credentials) {
      await takeSessionTurn(async () => {
        // The response also carries the refresh token. The browser already has it as an HttpOnly
        // cookie, so it is ignored here.
        const signal = AbortSignal.timeout(ANSWER_LIMIT_MS);
        const { accessToken, user } = await unwrap(
          authApi.POST("/api/v1/auth/login", { body: credentials, signal }),
        );
        const id = createSessionId();
        openSession(id, toAccess(accessToken, user.activeIdentity, user.availableIdentities));
        writeSessionRecord({ id, status: "open" });
      });
    },

    async selectIdentity(identityType) {
      const { id } = state.value;
      await takeSessionTurn(async () => {
        followRecord();
        // The choice was about a session that has been replaced, perhaps by one of another user.
        if (state.value.id !== id) return;
        await selectIdentityInTurn(identityType);
      });
    },

    async signOut() {
      const tab = state.value;
      if (!tab.isSignedIn) return;
      const signal = AbortSignal.timeout(SIGN_OUT_LIMIT_MS);
      let endedBy: SessionEnd = "unconfirmed-sign-out";
      endingId = tab.id;

      // Recorded before the API is asked, so that the session stays closed in this browser even if
      // this tab is closed now or the API never answers. Its cookie may then still be valid.
      writeSessionRecord({ id: tab.id, status: endedBy });
      try {
        await takeSessionTurn(async () => {
          // Logging out would remove the cookie of a sign-in that finished in the meantime.
          if (isReplaced(tab.id)) return;
          await closeSession(tab.accessToken, signal);
          endedBy = "sign-out";
          writeSessionRecord({ id: tab.id, status: endedBy });
        }, signal);
      } catch {
        // The record already says that the API did not confirm it.
      }
      endingId = undefined;
      if (isReplaced(tab.id)) return followRecord();
      state.value = { isSignedIn: false, id: tab.id, endedBy };
    },
  };

  return {
    session,
    fetchWithSession,
    authenticateSocket: (socket, isRefused) =>
      sendAccessToken(socket, isRefused, (accessToken) =>
        JSON.stringify({ type: "authenticate", accessToken }),
      ),
    authenticatePageSocket: (socket, isRefused) =>
      sendAccessToken(socket, isRefused, encodeAccessToken),
    async restore() {
      followRecord();
      try {
        await renew();
      } catch {
        // The API gave no verdict, which is no reason to sign anyone out. If the record says that
        // the session is open, the pages ask again and explain the problem.
      }
    },
  };
}

function toAccess(
  accessToken: string,
  activeIdentity: "" | DashboardIdentity,
  availableIdentities: DashboardIdentity[],
): Access {
  return {
    accessToken,
    renewAt: Date.now() + readRenewalDelay(accessToken),
    identity: {
      activeIdentity: toSessionIdentity(activeIdentity),
      generation: readGeneration(accessToken),
    },
    availableIdentities,
  };
}

/**
 * How often the session had changed its identity when the API issued this access token: its claim
 * `gen`. It puts answers in order that arrive in another one. The API alone verifies the token.
 */
function readGeneration(accessToken: string): number {
  return readClaims(accessToken).gen ?? 0;
}

/** How long after its arrival to replace the token. The clock of this device can differ from that of the API. */
function readRenewalDelay(accessToken: string): number {
  const { iat, exp } = readClaims(accessToken);
  if (iat === undefined || exp === undefined) return 0;
  const lifetime = (exp - iat) * 1000;
  return lifetime - Math.min(RENEWAL_LEAD_MS, lifetime / 2);
}

/** The numbers among the claims. */
function readClaims(accessToken: string): Partial<Record<string, number>> {
  try {
    const payload = accessToken.split(".")[1] ?? "";
    const claims: unknown = JSON.parse(atob(payload.replaceAll("-", "+").replaceAll("_", "/")));
    const numbers = Object.entries(claims ?? {}).filter(([, claim]) => typeof claim === "number");
    return Object.fromEntries(numbers);
  } catch {
    return {};
  }
}

/** Whether any tab has ended or replaced session `id`. */
function hasEnded(id: string): boolean {
  return isReplaced(id) || (readSessionRecord()?.status ?? "open") !== "open";
}

/** Whether a later sign-in, in any tab, took the place of session `id`. */
function isReplaced(id: string): boolean {
  const record = readSessionRecord();
  return record !== undefined && record.id !== id;
}

/** `crypto.randomUUID` would need HTTPS. Nobody can use this id to get access, so it may be guessed. */
function createSessionId(): string {
  return `${Date.now()}-${Math.random()}`;
}

function send(request: Request, accessToken: string): Promise<Response> {
  request.headers.set("Authorization", `Bearer ${accessToken}`);
  return fetch(request);
}

function rejectAfter(milliseconds: number): Promise<never> {
  return new Promise((_, reject) => {
    setTimeout(() => reject(new Error("The API did not answer in time.")), milliseconds);
  });
}
