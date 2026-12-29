import {
  applyAwarenessUpdate,
  Awareness,
  encodeAwarenessUpdate,
  removeAwarenessStates,
} from "y-protocols/awareness";
import * as Y from "yjs";

import { renameAuthors } from "./pageAuthors.ts";
import {
  encodeAnswer,
  encodePresence,
  encodeRequest,
  encodeUpdate,
  readPageMessage,
} from "./pageProtocol.ts";
import type { PageEditRefusal } from "./pageProtocol.ts";

/** The copy of a page in this tab, and who else has the page open. */
export interface PageDocument {
  doc: Y.Doc;
  awareness: Awareness;
}

/** Why edits stay in this tab until the user does something. */
export type LastingRefusal =
  | Exclude<PageEditRefusal, "RESYNC" | "CLIENT_ID_TAKEN">
  /** What is unsaved does not fit in one message. */
  | "EDIT_TOO_LARGE";

export interface PageSessionState {
  /** `interrupted` is between two attempts, and nothing follows after `ended`. */
  connection: "connecting" | "open" | "interrupted" | "ended";
  /** Why the connection ended: the user may not view the page, or the API did not understand a message. */
  end?: "unavailable" | "misunderstood";
  /** What the user may do, as the API last said. It holds during an interruption, for work offline. */
  access: "unknown" | "view" | "edit";
  /** Whether the document has what the API has, so that the user may see it. */
  isLoaded: boolean;
  /** Whether the document has edits without the word of the API that they are stored. */
  hasUnsavedEdits: boolean;
  refusal?: LastingRefusal;
}

export interface PageSessionOptions {
  /** The address of the connection to the page. */
  address: string;
  /**
   * Sends the access token as `encodeAccessToken()` writes it, a new one when it is about to expire or
   * `isRefused`. Returns after how many milliseconds to call this again, or `undefined` when there is nobody
   * signed in any more.
   */
  authenticate(socket: WebSocket, isRefused: boolean): Promise<number | undefined>;
  /** Finds out whether the session has ended or changed its identity. */
  checkSession(): Promise<void>;
  /** Runs after each change of `state` or `document`. */
  onChange(): void;
}

export interface PageSession {
  readonly state: PageSessionState;
  /** Another one takes its place at times, so an editor belongs to one document only. */
  readonly document: PageDocument;
  connect(): void;
  /** Gives the connection up until `resume()`, because the device has no network. */
  pause(): void;
  /** Connects at once, or asks whether an open connection still works. */
  resume(): void;
  /** Gives up what is unsaved and loads the page again. */
  startOver(): void;
  /** Ends everything and forgets the text. */
  close(): void;
}

/** The close codes of the API that decide what comes next. */
const CLOSE = {
  misunderstood: 4400,
  unauthenticated: 4401,
  accessEnded: 4403,
  pageGone: 4404,
  clientTaken: 4409,
  tooMany: 4429,
  tooLong: 1009,
};

/** Each update is a transaction of the API, so the keystrokes of this time share one. */
const JOIN_MS = 50;
/** The same for the moves of the cursor. */
const PRESENCE_MS = 100;
/** How long to wait with another attempt when the user changes a text that was refused. */
const CORRECTION_MS = 1_000;
/** The API says it when the user may not edit any more. Without a word, they may again. */
const ACCESS_PATIENCE_MS = 5_000;

const FIRST_RETRY_MS = 1_000;
const LAST_RETRY_MS = 30_000;
const TOO_MANY_RETRY_MS = 60_000;
/** A connection that lasted this long was a good one, so the delays start again. */
const STABLE_MS = 30_000;
/** How often to ask whether the other side is still there. The browser hides the pings of the API. */
const CHECK_MS = 60_000;
const SHORTEST_CHECK_MS = 500;
const ANSWER_LIMIT_MS = 10_000;

type Timer = ReturnType<typeof setTimeout>;

/** An edit that the API has not answered yet. */
interface SentEdit {
  /** How many edits were made when it was sent. All of them are stored if this one is. */
  edits: number;
  /** The Yjs client IDs that they were made under. */
  clients: number[];
}

/** Marks the changes that come from the API. */
const REMOTE = Symbol("page session");

/**
 * Keeps the copy of a page in this tab in step with the API, over a connection that it opens again by itself.
 * The document holds what is unsaved, so an interruption loses nothing: the API asks for what it lacks.
 */
export function createPageSession({
  address,
  authenticate,
  checkSession,
  onChange,
}: PageSessionOptions): PageSession {
  let state: PageSessionState = {
    connection: "interrupted",
    access: "unknown",
    isLoaded: false,
    hasUnsavedEdits: false,
  };
  let page = attach(new Y.Doc());

  let socket: WebSocket | undefined;
  /** Whether the API has let the user in on this connection. */
  let isAdmitted = false;
  let admittedAt = 0;
  let failedAttempts = 0;
  let isTokenRefused = false;
  let isPaused = false;
  let isClosed = false;

  /** What the API has, as it last said on this connection. Without it, the API takes no edits. */
  let vector: Uint8Array | undefined;
  /** Updates since the last message, to send as one. */
  let unsent: Uint8Array[] = [];
  /** Whether the API needs everything that it lacks, and not only the next update. */
  let isWholeDue = true;
  /** Only one edit is on its way at a time. The next one takes what is written meanwhile. */
  let sent: SentEdit | undefined;
  /** Whether to wait for a change by the user, because the same edits would be refused again. */
  let isHeld = false;
  let editsMade = 0;
  let editsStored = 0;
  /** Up to which clock this tab wrote under each Yjs client ID of the document. */
  let ownEnds = new Map<number, number>();
  /** Those of them that have a stored edit, which makes them those of the user for good. */
  let storedClients = new Set<number>();

  let retryTimer: Timer | undefined;
  let checkTimer: Timer | undefined;
  let answerTimer: Timer | undefined;
  let statusTimer: Timer | undefined;
  let editTimer: Timer | undefined;
  let presenceTimer: Timer | undefined;

  function setState(changes: Partial<PageSessionState>): void {
    const next = { ...state, ...changes, hasUnsavedEdits: editsMade > editsStored };
    const keys = ["connection", "end", "access", "isLoaded", "hasUnsavedEdits", "refusal"] as const;
    if (keys.every((key) => next[key] === state[key])) return;
    state = next;
    onChange();
  }

  function attach(doc: Y.Doc): PageDocument {
    const awareness = new Awareness(doc);
    doc.on("update", handleUpdate);
    awareness.on("update", handlePresence);
    return { doc, awareness };
  }

  function detach({ doc, awareness }: PageDocument): void {
    doc.off("update", handleUpdate);
    awareness.off("update", handlePresence);
    awareness.destroy();
    doc.destroy();
  }

  function replaceDocument(doc: Y.Doc): void {
    const former = page;
    page = attach(doc);
    ownEnds = new Map();
    storedClients = new Set();
    onChange();
    detach(former);
  }

  function handleUpdate(change: Uint8Array, origin: unknown, doc: Y.Doc): void {
    if (origin === REMOTE) return;
    ownEnds.set(doc.clientID, Y.getState(doc.store, doc.clientID));
    // The editor also repairs what others left behind. That is nothing a reader could lose.
    if (state.access !== "edit") return;
    editsMade += 1;
    isHeld = false;
    if (vector && !isWholeDue) unsent.push(change);
    planEdit(state.refusal ? CORRECTION_MS : JOIN_MS);
    setState({});
  }

  function handlePresence(
    { added, updated }: { added: number[]; updated: number[] },
    origin: unknown,
  ): void {
    const isOwn = [...added, ...updated].includes(page.awareness.clientID);
    if (origin === REMOTE || !isOwn || !isAdmitted) return;
    presenceTimer ??= setTimeout(sendPresence, PRESENCE_MS);
  }

  function send(message: Uint8Array<ArrayBuffer>): void {
    if (socket?.readyState === WebSocket.OPEN) socket.send(message);
  }

  function sendPresence(): void {
    clearTimeout(presenceTimer);
    presenceTimer = undefined;
    const { awareness } = page;
    if (awareness.getLocalState() === null) return;
    send(encodePresence(encodeAwarenessUpdate(awareness, [awareness.clientID])));
  }

  function planEdit(delay: number): void {
    editTimer ??= setTimeout(sendEdit, delay);
  }

  function cancelEdit(): void {
    clearTimeout(editTimer);
    editTimer = undefined;
  }

  /** Sends what is unsaved, unless something has to happen first. Whatever that is then calls this again. */
  function sendEdit(): void {
    cancelEdit();
    if (!vector || sent || isHeld || (!isWholeDue && unsent.length === 0)) return;
    send(
      isWholeDue
        ? encodeAnswer(Y.encodeStateAsUpdate(page.doc, vector))
        : encodeUpdate(Y.mergeUpdates(unsent)),
    );
    unsent = [];
    isWholeDue = false;
    sent = { edits: editsMade, clients: [...ownEnds.keys()] };
    expectStatus();
  }

  function expectStatus(): void {
    const current = socket;
    clearTimeout(statusTimer);
    // The API answers in the order of the messages, so an answer to this comes after the status.
    statusTimer = setTimeout(() => {
      if (current && current === socket) void prove(current);
    }, ANSWER_LIMIT_MS);
  }

  function handleStored(): void {
    clearTimeout(statusTimer);
    if (!sent) return;
    editsStored = sent.edits;
    for (const client of sent.clients) storedClients.add(client);
    sent = undefined;
    setState({ refusal: undefined });
    if (isWholeDue || unsent.length > 0) sendEdit();
  }

  function handleRefused(reason: PageEditRefusal): void {
    clearTimeout(statusTimer);
    const hasNewEdits = sent !== undefined && editsMade > sent.edits;
    sent = undefined;
    unsent = [];
    isWholeDue = true;
    cancelEdit();
    switch (reason) {
      case "RESYNC":
        return sendEdit();
      case "CLIENT_ID_TAKEN":
        return lose(CLOSE.clientTaken);
      case "READ_ONLY":
        planEdit(ACCESS_PATIENCE_MS);
        break;
      default:
        isHeld = !hasNewEdits;
        if (hasNewEdits) planEdit(CORRECTION_MS);
    }
    setState({ refusal: reason });
  }

  /** Moves the text into a new document, where the edits whose author ID belongs to somebody else get a new one. */
  function leaveTakenClients(): void {
    const taken = new Map([...ownEnds].filter(([client]) => !storedClients.has(client)));
    const doc = new Y.Doc();
    const content = Y.encodeStateAsUpdate(page.doc);
    Y.applyUpdate(doc, taken.size > 0 ? renameAuthors(content, taken) : content, REMOTE);
    replaceDocument(doc);
  }

  /** Ends the connection without a word. Nothing that it still sends counts. */
  function disconnect(): void {
    const former = socket;
    socket = undefined;
    isAdmitted = false;
    for (const timer of [retryTimer, checkTimer, answerTimer, statusTimer, presenceTimer]) {
      clearTimeout(timer);
    }
    presenceTimer = undefined;
    cancelEdit();
    vector = undefined;
    sent = undefined;
    unsent = [];
    isWholeDue = true;
    forgetOthers();
    former?.close();
  }

  function forgetOthers(): void {
    const { awareness } = page;
    const others = [...awareness.getStates().keys()].filter((id) => id !== awareness.clientID);
    removeAwarenessStates(awareness, others, REMOTE);
    // The API repeats the same states later. With their clocks still known, they would look outdated.
    for (const id of others) awareness.meta.delete(id);
  }

  function connect(): void {
    clearTimeout(retryTimer);
    if (socket || isClosed || state.connection === "ended") return;
    isPaused = false;
    const opened = new WebSocket(address);
    opened.binaryType = "arraybuffer";
    socket = opened;
    const isCurrent = (): boolean => opened === socket;
    opened.addEventListener("open", () => {
      if (isCurrent()) void prove(opened);
    });
    opened.addEventListener("message", ({ data }) => {
      if (isCurrent() && data instanceof ArrayBuffer) receive(new Uint8Array(data));
    });
    opened.addEventListener("close", ({ code }) => {
      if (isCurrent()) lose(code);
    });
    expectAnswer();
    setState({ connection: "connecting" });
  }

  function expectAnswer(): void {
    clearTimeout(answerTimer);
    answerTimer = setTimeout(() => lose(), ANSWER_LIMIT_MS);
  }

  /** Shows the API who this is. Its answer also tells that the connection still works. */
  async function prove(current: WebSocket): Promise<void> {
    clearTimeout(checkTimer);
    expectAnswer();
    try {
      const renewalDelay = await authenticate(current, isTokenRefused);
      if (current !== socket) return;
      if (renewalDelay === undefined) return lose();
      checkTimer = setTimeout(
        () => void prove(current),
        Math.max(SHORTEST_CHECK_MS, Math.min(CHECK_MS, renewalDelay)),
      );
    } catch {
      if (current === socket) lose();
    }
  }

  function lose(code?: number): void {
    if (isAdmitted && Date.now() - admittedAt >= STABLE_MS) failedAttempts = 0;
    disconnect();
    isTokenRefused = code === CLOSE.unauthenticated || code === CLOSE.accessEnded;
    switch (code) {
      case CLOSE.pageGone:
        return end("unavailable");
      case CLOSE.misunderstood:
        return end("misunderstood");
      case CLOSE.accessEnded:
        // Nobody sees the text until the API lets the user in again. What is unsaved waits for that.
        setState({ access: "unknown", isLoaded: false });
        void checkSession();
        break;
      case CLOSE.clientTaken:
        leaveTakenClients();
        break;
      case CLOSE.tooLong:
        isHeld = true;
        setState({ refusal: "EDIT_TOO_LARGE" });
        break;
    }
    setState({ connection: "interrupted" });
    if (isPaused) return;
    const longest =
      code === CLOSE.tooMany
        ? TOO_MANY_RETRY_MS
        : Math.min(LAST_RETRY_MS, FIRST_RETRY_MS * 2 ** failedAttempts);
    // At random, so that everybody on the page does not return in the same instant.
    const share = 0.3 + 0.7 * Math.random();
    failedAttempts += 1;
    retryTimer = setTimeout(
      connect,
      code === CLOSE.tooMany ? longest * (1 + share) : longest * share,
    );
  }

  function end(why: NonNullable<PageSessionState["end"]>): void {
    if (why === "unavailable") forgetText();
    setState({ connection: "ended", end: why });
  }

  function forgetText(): void {
    editsMade = 0;
    editsStored = 0;
    isHeld = false;
    replaceDocument(new Y.Doc());
    setState({ access: "unknown", isLoaded: false, refusal: undefined });
  }

  function receive(data: Uint8Array): void {
    try {
      const message = readPageMessage(data);
      if (message) handleMessage(message);
    } catch {
      // The next connection brings what is missing.
      lose();
    }
  }

  function handleMessage(message: NonNullable<ReturnType<typeof readPageMessage>>): void {
    const { doc, awareness } = page;
    switch (message.type) {
      case "access":
        return handleAccess(message.isEditable);
      case "request":
        vector = message.vector;
        isWholeDue = true;
        return sendEdit();
      case "answer":
        Y.applyUpdate(doc, message.update, REMOTE);
        return setState({ isLoaded: true });
      case "update":
        Y.applyUpdate(doc, message.update, REMOTE);
        return;
      case "presence":
        applyAwarenessUpdate(awareness, message.update, REMOTE);
        return;
      case "stored":
        return handleStored();
      case "refused":
        return handleRefused(message.reason);
    }
  }

  function handleAccess(isEditable: boolean): void {
    clearTimeout(answerTimer);
    isTokenRefused = false;
    if (!isEditable) {
      vector = undefined;
      cancelEdit();
    }
    if (!isAdmitted) {
      isAdmitted = true;
      admittedAt = Date.now();
      const { doc, awareness } = page;
      send(encodeRequest(Y.encodeStateVector(doc)));
      // Setting the same state again raises its clock. Otherwise, the others take it for outdated.
      awareness.setLocalState(awareness.getLocalState() ?? {});
      sendPresence();
    }
    const isUnsaved = editsMade > editsStored;
    const refusalAsReader = isUnsaved ? "READ_ONLY" : undefined;
    const refusalAsEditor = state.refusal === "READ_ONLY" ? undefined : state.refusal;
    setState({
      connection: "open",
      access: isEditable ? "edit" : "view",
      refusal: isEditable ? refusalAsEditor : refusalAsReader,
    });
  }

  return {
    get state() {
      return state;
    },
    get document() {
      return page;
    },
    connect,
    pause() {
      isPaused = true;
      if (socket) lose();
      else clearTimeout(retryTimer);
    },
    resume() {
      isPaused = false;
      failedAttempts = 0;
      if (isAdmitted && socket) void prove(socket);
      else connect();
    },
    startOver() {
      if (isClosed) return;
      disconnect();
      failedAttempts = 0;
      forgetText();
      setState({ connection: "interrupted", end: undefined });
      connect();
    },
    close() {
      isClosed = true;
      disconnect();
      detach(page);
    },
  };
}
