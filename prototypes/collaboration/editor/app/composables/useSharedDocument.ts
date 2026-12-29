import { Session } from "collaboration-session";
import { Awareness } from "y-protocols/awareness";
import * as Y from "yjs";

export interface Participant {
  clientId: number;
  name: string;
  color: string;
  isThisWindow: boolean;
}

interface SharedDocumentOptions {
  serverUrl: string;
  documentId: string;
  token: string;
}

/** Joins a document for as long as the component lives. Call connect once its editor exists. */
export function useSharedDocument({ serverUrl, documentId, token }: SharedDocumentOptions) {
  const doc = new Y.Doc();
  const awareness = new Awareness(doc);

  const pausedByUser = ref(false);
  // The last decision of the server. The session forgets it when the connection is lost, but an
  // editor may go on writing offline.
  const lastScope = shallowRef<Session["scope"]>(null);
  const session = new Session({
    url: `${serverUrl}/documents/${encodeURIComponent(documentId)}/live`,
    token,
    doc,
    awareness,
    onChange: readSession,
  });
  const facts = shallowRef(factsOf(session));
  const participants = shallowRef<Participant[]>([]);

  function readSession(changed: Session) {
    facts.value = factsOf(changed);
    lastScope.value = changed.scope ?? lastScope.value;
    participants.value = [...awareness.getStates()].map(([clientId, state]) =>
      toParticipant(clientId, state, clientId === doc.clientID),
    );
  }

  function connect() {
    pausedByUser.value = false;
    session.connect();
  }

  function disconnect() {
    pausedByUser.value = true;
    session.disconnect();
  }

  onScopeDispose(() => {
    session.destroy();
    awareness.destroy();
    doc.destroy();
  });

  return {
    doc,
    awareness,
    participants,
    connection: computed(() => facts.value.connection),
    connectionText: computed(() =>
      describeConnection({ ...facts.value, pausedByUser: pausedByUser.value }),
    ),
    editsText: computed(() => describeEdits(facts.value)),
    hasUnsavedEdits: computed(() => facts.value.unsaved),
    isReadOnly: computed(() => lastScope.value === "readonly"),
    canEdit: computed(
      () => lastScope.value === "read-write" && facts.value.connection !== "closed",
    ),
    connect,
    disconnect,
  };
}

// The session is a plain object, so its state is copied into a ref whenever it changes.
function factsOf(session: Session): Omit<ConnectionFacts, "pausedByUser"> & EditFacts {
  return {
    connection: session.connection,
    closeCode: session.close?.code ?? null,
    unsaved: session.unsaved,
    refused: session.refused,
    waitingEdits: session.waiting.length,
  };
}

function toParticipant(clientId: number, state: unknown, isThisWindow: boolean): Participant {
  const user = readField(state, "user");
  const name = readField(user, "name");
  const color = readField(user, "color");
  return {
    clientId,
    name: typeof name === "string" ? name : "Unnamed",
    color: typeof color === "string" ? color : "#475467",
    isThisWindow,
  };
}

function readField(value: unknown, field: string): unknown {
  if (typeof value !== "object" || value === null) return undefined;
  return Reflect.get(value, field);
}
