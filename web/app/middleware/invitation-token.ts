/**
 * Moves the token of an invitation link out of the address, for the page that reads
 * `openedInvitationToken`. This runs before the page loads, so the token never reaches the page's
 * address or the history. It also runs when a second link is opened in the same tab, which changes
 * only the fragment.
 */
export default defineNuxtRouteMiddleware((to) => {
  const token = readInvitationToken(to.hash);
  if (token === undefined) return;

  openedInvitationToken.value = token;
  return navigateTo({ path: to.path, query: to.query }, { replace: true });
});
