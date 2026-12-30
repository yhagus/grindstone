import type { components } from "../generated/api";

export type PublicationState = components["schemas"]["v1PublicationState"];
export type PublicationEntry = components["schemas"]["v1PublicationEntry"];

/** What members can publish. Each kind has its texts in `publicationMessages` and a page at `/public/<kind>`. */
export type PublicationKind = "page" | "view" | "form";

/**
 * Who can read something besides its members. `open` is everybody with the link. The link lets nobody in when it is
 * `switchedOff`, because the installation has public sharing off, or `closed`, because fewer members may open
 * the resource than when it was published, a view or form was changed into one that nobody decided to publish, or a form
 * takes no requests.
 */
export type PublicationStatus = "unpublished" | "open" | "switchedOff" | "closed";

export function readPublicationStatus({
  isPublished,
  isOpen,
  isSharingEnabled,
}: PublicationState): PublicationStatus {
  if (!isPublished) return "unpublished";
  if (isOpen) return "open";
  return isSharingEnabled ? "closed" : "switchedOff";
}

/**
 * The link for readers, under the address that this application is open at. Whoever has the token can read the
 * resource. It is in the fragment, which a browser never sends to a server.
 */
export function buildPublicLink(kind: PublicationKind, token: string): string {
  return `${window.location.origin}/public/${kind}#${new URLSearchParams({ token })}`;
}

/** The token in the fragment of a public link, or `undefined` when there is none. */
export function readPublicToken(hash: string): string | undefined {
  return new URLSearchParams(hash.replace(/^#/, "")).get("token") || undefined;
}
