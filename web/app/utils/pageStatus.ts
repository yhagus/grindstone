import type { LastingRefusal, PageSessionState } from "./pageSession";

/** What the user should know about the text of a page and its edits. */
export type PageStatus =
  | "opening"
  | "saved"
  | "saving"
  /** The user may only read, and changes of others arrive. */
  | "viewing"
  | "reconnecting"
  /** There is no connection, and the edits are only in this tab. */
  | "unsavedOffline"
  | "misunderstood"
  | LastingRefusal;

/** Tells which of the many things that can be at once matters most. */
export function findPageStatus({
  connection,
  end,
  access,
  isLoaded,
  hasUnsavedEdits,
  refusal,
}: PageSessionState): PageStatus {
  if (end === "misunderstood") return end;
  if (!isLoaded) return "opening";
  if (hasUnsavedEdits && refusal) return refusal;
  if (connection !== "open") return hasUnsavedEdits ? "unsavedOffline" : "reconnecting";
  if (hasUnsavedEdits) return "saving";
  return access === "edit" ? "saved" : "viewing";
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
