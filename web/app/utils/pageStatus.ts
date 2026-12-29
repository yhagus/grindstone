import type { LastingRefusal, PageSessionState } from "./pageSession";

/** What the user should know about the text of a page and its edits. */
export type PageStatus =
  | "opening"
  /** Three reasons why the text is not there yet. The application goes on trying. */
  | "offline"
  | "unreachable"
  | "tooMany"
  | "saved"
  | "saving"
  /** The user may only read, and changes of others arrive. */
  | "viewing"
  | "reconnecting"
  /** There is no connection, and the edits are only in this tab. */
  | "unsavedOffline"
  | "misunderstood"
  | LastingRefusal;

/** Tells which of the many things that can be at once matters most. `isOnline` is what the device says. */
export function findPageStatus(
  { connection, end, trouble, access, isLoaded, hasUnsavedEdits, refusal }: PageSessionState,
  isOnline: boolean,
): PageStatus {
  if (end === "misunderstood") return end;
  if (!isLoaded) {
    if (connection === "open" || connection === "ended") return "opening";
    return isOnline ? (trouble ?? "opening") : "offline";
  }
  if (hasUnsavedEdits && refusal) return refusal;
  if (connection !== "open") return hasUnsavedEdits ? "unsavedOffline" : "reconnecting";
  if (hasUnsavedEdits) return "saving";
  return access === "edit" ? "saved" : "viewing";
}

/** Whether something keeps the text from loading, so that waiting may not be enough. */
export function isKeptFromLoading(status: PageStatus): boolean {
  return ["offline", "unreachable", "tooMany"].includes(status);
}

/** Whether the edits stay in this tab unless the user does something. */
export function needsAction(status: PageStatus): boolean {
  return [
    "READ_ONLY",
    "INVALID_CONTENT",
    "PAGE_TOO_LARGE",
    "EDIT_TOO_LARGE",
    "misunderstood",
  ].includes(status);
}
