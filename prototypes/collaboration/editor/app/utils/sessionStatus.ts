export type Connection = "connecting" | "connected" | "disconnected" | "closed";

const sessionEndedCode = 4401;
const accessRemovedCode = 4403;

export interface ConnectionFacts {
  connection: Connection;
  /** The code of the last close, or null before the first one. */
  closeCode: number | null;
  pausedByUser: boolean;
}

export interface EditFacts {
  /** Whether the document holds edits that the server has not stored. */
  unsaved: boolean;
  refused: boolean;
  /** How many sent edits wait for their answer. */
  waitingEdits: number;
}

export function describeConnection({
  connection,
  closeCode,
  pausedByUser,
}: ConnectionFacts): string {
  if (connection === "connected") return "Connected";
  if (connection === "closed") return describeEnd(closeCode);
  if (pausedByUser) return "Disconnected by you";
  return closeCode === null ? "Connecting" : "Disconnected, reconnecting";
}

function describeEnd(closeCode: number | null): string {
  if (closeCode === sessionEndedCode) return "Access ended: the session is over";
  if (closeCode === accessRemovedCode) return "Access ended: you may not read this document";
  return "Stopped: the server rejected a message";
}

export function describeEdits({ unsaved, refused, waitingEdits }: EditFacts): string {
  if (refused) return "Edits refused, kept only here";
  if (waitingEdits > 0) return "Saving";
  return unsaved ? "Unsaved edits" : "All edits saved";
}
