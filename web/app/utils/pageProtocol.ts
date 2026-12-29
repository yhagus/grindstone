import * as decoding from "lib0/decoding";
import * as encoding from "lib0/encoding";

/*
 * The messages of the connection to an open page. README.md of the API, "Writing on pages", explains them.
 * This file and the others of the session import nothing from Vue or Nuxt, so that Node.js can run them too.
 */

/** Why the API did not store an edit. */
export type PageEditRefusal =
  | "READ_ONLY"
  | "RESYNC"
  | "INVALID_CONTENT"
  | "PAGE_TOO_LARGE"
  | "CLIENT_ID_TAKEN";

export type PageMessage =
  /** What the user may do. It comes after each access token too. */
  | { type: "access"; isEditable: boolean }
  /** Asks for every edit that a document with this state vector lacks. */
  | { type: "request"; vector: Uint8Array }
  /** Everything that this side lacked. */
  | { type: "answer"; update: Uint8Array }
  | { type: "update"; update: Uint8Array }
  | { type: "presence"; update: Uint8Array }
  | { type: "stored" }
  | { type: "refused"; reason: PageEditRefusal };

const MESSAGE = { sync: 0, presence: 1, access: 2, status: 8 };
const SYNC = { request: 0, answer: 1, update: 2 };
const ACCESS = { token: 0, granted: 2 };
const STORED = 1;

function encodeMessage(write: (encoder: encoding.Encoder) => void): Uint8Array<ArrayBuffer> {
  return encoding.encode(write);
}

function encodeSync(kind: number, content: Uint8Array): Uint8Array<ArrayBuffer> {
  return encodeMessage((encoder) => {
    encoding.writeVarUint(encoder, MESSAGE.sync);
    encoding.writeVarUint(encoder, kind);
    encoding.writeVarUint8Array(encoder, content);
  });
}

export function encodeAccessToken(accessToken: string): Uint8Array<ArrayBuffer> {
  return encodeMessage((encoder) => {
    encoding.writeVarUint(encoder, MESSAGE.access);
    encoding.writeVarUint(encoder, ACCESS.token);
    encoding.writeVarString(encoder, accessToken);
  });
}

/** Asks for everything that a document with this state vector lacks. */
export function encodeRequest(vector: Uint8Array): Uint8Array<ArrayBuffer> {
  return encodeSync(SYNC.request, vector);
}

/** Answers a request with everything that the API lacks. */
export function encodeAnswer(update: Uint8Array): Uint8Array<ArrayBuffer> {
  return encodeSync(SYNC.answer, update);
}

export function encodeUpdate(update: Uint8Array): Uint8Array<ArrayBuffer> {
  return encodeSync(SYNC.update, update);
}

export function encodePresence(update: Uint8Array): Uint8Array<ArrayBuffer> {
  return encodeMessage((encoder) => {
    encoding.writeVarUint(encoder, MESSAGE.presence);
    encoding.writeVarUint8Array(encoder, update);
  });
}

/**
 * Returns `undefined` for a message that this application does not know, such as one of a later API. Throws
 * when `data` ends in the middle of a message.
 */
export function readPageMessage(data: Uint8Array): PageMessage | undefined {
  const decoder = decoding.createDecoder(data);
  switch (decoding.readVarUint(decoder)) {
    case MESSAGE.sync:
      return readSync(decoding.readVarUint(decoder), decoding.readVarUint8Array(decoder));
    case MESSAGE.presence:
      return { type: "presence", update: decoding.readVarUint8Array(decoder) };
    case MESSAGE.access: {
      if (decoding.readVarUint(decoder) !== ACCESS.granted) return undefined;
      return { type: "access", isEditable: decoding.readVarString(decoder) === "read-write" };
    }
    case MESSAGE.status: {
      if (decoding.readVarUint(decoder) === STORED) return { type: "stored" };
      return { type: "refused", reason: toRefusal(decoding.readVarString(decoder)) };
    }
    default:
      return undefined;
  }
}

function readSync(kind: number, content: Uint8Array): PageMessage | undefined {
  if (kind === SYNC.request) return { type: "request", vector: content };
  if (kind === SYNC.answer) return { type: "answer", update: content };
  return kind === SYNC.update ? { type: "update", update: content } : undefined;
}

/** A reason of a later API is one that trying again does not help against either. */
function toRefusal(reason: string): PageEditRefusal {
  switch (reason) {
    case "READ_ONLY":
    case "RESYNC":
    case "PAGE_TOO_LARGE":
    case "CLIENT_ID_TAKEN":
      return reason;
    default:
      return "INVALID_CONTENT";
  }
}
