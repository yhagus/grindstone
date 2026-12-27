const LINK_PATH = "/accept-invitation";

/**
 * The token of the invitation link that was opened last, for the page it opens. Held in memory only:
 * storage and `useState`, which Nuxt can copy to storage, would outlive the page.
 */
export const openedInvitationToken = shallowRef<string>();

/**
 * The link to hand over, under the address that this application is open at. The token is in the
 * fragment, which a browser never sends to a server.
 */
export function buildInvitationLink(token: string): string {
  return `${window.location.origin}${LINK_PATH}#${new URLSearchParams({ token })}`;
}

/** The token in the fragment of an invitation link, or `undefined` when the fragment is another. */
export function readInvitationToken(hash: string): string | undefined {
  return new URLSearchParams(hash.replace(/^#/, "")).get("token") ?? undefined;
}

/** The form on the page of the members, for links that lead right to it. */
export const INVITATION_FORM_ID = "invite";
