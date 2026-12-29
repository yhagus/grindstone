import { until, useEventListener, useOnline } from "@vueuse/core";

import { createPageSession } from "~/utils/pageSession";
import type { PageDocument, PageSessionState } from "~/utils/pageSession";
import { findPageStatus } from "~/utils/pageStatus";
import type { PageStatus } from "~/utils/pageStatus";

/** Somebody else who has the page open, or the user in another tab. */
export interface PageParticipant {
  id: string;
  name: string;
  /** Dark enough for white text. */
  color: string;
}

interface PageText {
  state: Readonly<Ref<PageSessionState>>;
  /** The document to edit. An editor belongs to one, so another document needs another editor. */
  document: Readonly<Ref<PageDocument>>;
  status: ComputedRef<PageStatus>;
  participants: Readonly<Ref<readonly PageParticipant[]>>;
  /** Tries at once to connect, instead of at the next attempt. */
  retry(): void;
  /** Gives up what is unsaved and loads the page again. */
  startOver(): void;
  /** Waits a moment for edits that are on their way. */
  finishSaving(): Promise<void>;
}

/** Longer than a save takes, and short enough for somebody who waits to leave. */
const SAVING_PATIENCE_MS = 3_000;

/**
 * Keeps the text of a page in step with the API for as long as the calling component is open. It belongs to
 * one session and identity: the text is gone as soon as the tab gets another one.
 */
export function usePageText(workspaceId: string, pageId: string): PageText {
  const { $session, $authenticatePage } = useNuxtApp();
  const { apiBaseUrl } = useRuntimeConfig().public;

  const session = createPageSession({
    address: toLiveAddress(apiBaseUrl, `/api/v1/workspaces/${workspaceId}/pages/${pageId}/live`),
    authenticate: $authenticatePage,
    checkSession: $session.check,
    onChange: readSession,
  });
  const state = shallowRef(session.state);
  const document = shallowRef(session.document);
  const participants = shallowRef<readonly PageParticipant[]>([]);
  const isOnline = useOnline();
  const status = computed(() => findPageStatus(state.value, isOnline.value));

  function readSession(): void {
    state.value = session.state;
    document.value = session.document;
  }

  watch(
    document,
    ({ awareness }, _, onCleanup) => {
      const readParticipants = (): void => {
        participants.value = listParticipants(awareness.getStates(), awareness.clientID);
      };
      readParticipants();
      awareness.on("change", readParticipants);
      onCleanup(() => awareness.off("change", readParticipants));
    },
    { immediate: true, flush: "sync" },
  );

  function forget(): void {
    session.close();
    state.value = {
      connection: "ended",
      access: "unknown",
      isLoaded: false,
      hasUnsavedEdits: false,
    };
  }

  // Before anything else learns of it, so that nobody sees the text of the former identity.
  const stopWatching = watch(
    [$session.id, $session.activeIdentity],
    ([id, identity], [formerId, formerIdentity]) => {
      const isIdentityChanged = formerIdentity !== undefined && identity !== formerIdentity;
      if (id === formerId && !isIdentityChanged) return;
      stopWatching();
      forget();
    },
    { flush: "sync" },
  );
  useEventListener(window, "offline", session.pause);
  useEventListener(window, "online", session.resume);
  // Nobody can tell whether the connection survived while the device slept.
  onScopeDispose(onTabReturn(session.resume));
  onScopeDispose(session.close);
  session.connect();

  async function finishSaving(): Promise<void> {
    await until(status).not.toBe("saving", { timeout: SAVING_PATIENCE_MS });
  }
  announcePageText(() => ({
    pageId,
    hasUnsavedEdits: state.value.hasUnsavedEdits,
    isSaving: status.value === "saving",
    finishSaving,
  }));

  return {
    state,
    document,
    status,
    participants,
    retry: session.resume,
    startOver: session.startOver,
    finishSaving,
  };
}

/** Everybody once, also with several tabs. The API says who they are. */
function listParticipants(
  states: ReadonlyMap<number, unknown>,
  ownClient: number,
): PageParticipant[] {
  const people = new Map<string, PageParticipant>();
  for (const [client, state] of states) {
    const { id, name, color } = toRecord(toRecord(state).user);
    if (client === ownClient || typeof id !== "string" || typeof name !== "string") continue;
    people.set(id, {
      id,
      name,
      color: typeof color === "string" && isColor(color) ? color : FIRST_COLOR,
    });
  }
  return [...people.values()].toSorted((one, other) => one.name.localeCompare(other.name));
}
