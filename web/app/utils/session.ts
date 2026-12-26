import type { components } from "../generated/api";
import type { ApiClient } from "./api";
import type { SessionEnd } from "./sharedSession";

/**
 * This tab's view of the session named `id`. Signed in without an access token means that the session
 * is open as far as this tab knows, and that the next request has to fetch a token first.
 * `activeIdentity` and `availableIdentities` are missing only until the API has said what they are.
 */
type TabState =
  | {
      isSignedIn: true;
      id: string;
      activeIdentity?: SessionIdentity;
      availableIdentities?: DashboardIdentity[];
      accessToken?: string;
    }
  | { isSignedIn: false; id?: string; endedBy?: SessionEnd };

export interface Session {
  readonly isSignedIn: ComputedRef<boolean>;
  readonly endedBy: ComputedRef<SessionEnd | undefined>;
  /**
   * What the session acts under, as the API last said. `undefined` when nobody is signed in, and
   * while the API cannot be reached to find out.
   */
  readonly activeIdentity: ComputedRef<SessionIdentity | undefined>;
  /** The identities that the session can act under, as the API last said. Empty while unknown. */
  readonly availableIdentities: ComputedRef<DashboardIdentity[]>;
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
}

/** What the API says about a session when it hands out an access token. */
interface Access {
  accessToken: string;
  activeIdentity: SessionIdentity;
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
}

const LOGOUT_PATH = "/api/v1/auth/logout";
const SIGN_OUT_LIMIT_MS = 10_000;

// Giving up on a refresh can lose the new cookie, so the request gets far more time than the API
// takes at most (REQUEST_TIMEOUT). Whoever waits for its result is released earlier.
const ANSWER_LIMIT_MS = 30_000;
const RENEWAL_PATIENCE_MS = 10_000;

/**
 * Owns the access token. It exists only in this closure: never in storage, in a cookie or in the
 * returned objects.
 *
 * Every sign-in gives the session a new id, and the shared record says whether that session is still
 * open. An answer counts only if the record is the same as when its request was sent, so one that
 * arrives after the session ended or was replaced changes nothing, however late it is.
 *
 * `authApi` is a client without `fetchWithSession`.
 */
export function createSession(authApi: ApiClient): SessionParts {
  const state = shallowRef<TabState>({ isSignedIn: false });
  let renewal: Promise<void> | undefined;

  onSessionRecordChange(followRecord);

  /** Brings this tab in line with what another tab, or this one, recorded. */
  function followRecord(): void {
    const record = readSessionRecord();
    if (!record) return;
    const tab = state.value;

    if (record.status !== "open") {
      if (tab.isSignedIn || tab.id === record.id) {
        state.value = { isSignedIn: false, id: record.id, endedBy: record.status };
      }
      return;
    }

    if (tab.isSignedIn && tab.id === record.id) return;
    state.value = {
      isSignedIn: true,
      id: record.id,
      activeIdentity: readSessionIdentity(record.id),
    };
    // Another sign-in replaced the session, perhaps of another user. A reload is the only way to
    // drop everything the pages loaded for the previous one.
    if (tab.isSignedIn) window.location.reload();
  }

  /** Gets a new access token, or ends the session when the API refuses. Throws when it does neither. */
  async function renew(): Promise<void> {
    renewal ??= takeSessionTurn(renewInTurn).finally(() => {
      renewal = undefined;
    });
    await Promise.race([renewal, rejectAfter(RENEWAL_PATIENCE_MS)]);
  }

  async function renewInTurn(): Promise<void> {
    followRecord();
    const before = readSessionRecord();
    if (before && before.status !== "open") return;

    const access = await refreshAccess(AbortSignal.timeout(ANSWER_LIMIT_MS));

    const after = readSessionRecord();
    if (after?.id !== before?.id || after?.status !== before?.status) return followRecord();

    const id = before?.id ?? createSessionId();
    if (!access) {
      writeSessionRecord({ id, status: "expired" });
      return followRecord();
    }
    openSession(id, access);
    // Never writes "open" over an existing record: another tab may have ended the session a moment
    // ago, and the browser can take a while to show that here.
    if (!before) writeSessionRecord({ id, status: "open" });
  }

  /** Continues session `id` with what the API has just granted. Tells the other tabs its identity. */
  function openSession(id: string, access: Access): void {
    state.value = { isSignedIn: true, id, ...access };
    writeSessionIdentity(id, access.activeIdentity);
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
      return {
        accessToken,
        activeIdentity: toSessionIdentity(activeIdentity),
        availableIdentities,
      };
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
    if (!renewed.isSignedIn || renewed.activeIdentity === identityType) return;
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
    openSession(tab.id, toAccess(accessToken, user));
  }

  async function fetchWithSession(request: Request): Promise<Response> {
    followRecord();
    const tab = state.value;
    if (!tab.isSignedIn) return fetch(request);

    // Sending a request uses up its body, so the copy is made first.
    const secondRequest = request.clone();
    const refusal = tab.accessToken ? await send(request, tab.accessToken) : undefined;
    if (refusal && refusal.status !== 401) return refusal;

    // Another request may have renewed the token while this one was on its way.
    if (state.value.isSignedIn && state.value.accessToken === tab.accessToken) await renew();

    const renewed = state.value;
    const isSameSession = renewed.isSignedIn && renewed.id === tab.id;
    // What a page asked for under one identity must never happen under the other.
    const isSameIdentity =
      isSameSession && (!tab.activeIdentity || renewed.activeIdentity === tab.activeIdentity);
    if (isSameIdentity && renewed.accessToken) return send(secondRequest, renewed.accessToken);
    return refusal ?? fetch(secondRequest);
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
    isSignedIn: computed(() => state.value.isSignedIn),
    endedBy: computed(() => (state.value.isSignedIn ? undefined : state.value.endedBy)),

    activeIdentity: computed(() =>
      state.value.isSignedIn ? state.value.activeIdentity : undefined,
    ),
    availableIdentities: computed(() =>
      state.value.isSignedIn ? (state.value.availableIdentities ?? []) : [],
    ),

    async signIn(credentials) {
      await takeSessionTurn(async () => {
        // The response also carries the refresh token. The browser already has it as an HttpOnly
        // cookie, so it is ignored here.
        const signal = AbortSignal.timeout(ANSWER_LIMIT_MS);
        const { accessToken, user } = await unwrap(
          authApi.POST("/api/v1/auth/login", { body: credentials, signal }),
        );
        const id = createSessionId();
        openSession(id, toAccess(accessToken, user));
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
      if (isReplaced(tab.id)) return followRecord();
      state.value = { isSignedIn: false, id: tab.id, endedBy };
    },
  };

  return {
    session,
    fetchWithSession,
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

function toAccess(accessToken: string, user: components["schemas"]["v1UserView"]): Access {
  return {
    accessToken,
    activeIdentity: toSessionIdentity(user.activeIdentity),
    availableIdentities: user.availableIdentities,
  };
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
