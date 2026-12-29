/**
 * Provides the shared API client as `$api`, the session, which signs its requests, as `$session` and the
 * live connection, which the session authenticates, as `$live`. `$authenticatePage` does that for the
 * connection to an open page.
 * Restores the session first, so that no page or route guard sees a signed-in user as signed out.
 */
export default defineNuxtPlugin({
  name: "api",
  async setup() {
    const { apiBaseUrl } = useRuntimeConfig().public;
    const { locale } = useLocale();
    const options = { baseUrl: apiBaseUrl, locale };
    const { session, restore, fetchWithSession, authenticateSocket, authenticatePageSocket } =
      createSession(createApiClient(options));
    await restore();

    const api = createApiClient({ ...options, customFetch: fetchWithSession });
    api.use({
      onResponse({ response }) {
        if (response.status === 429) pauseAutomaticReads(response);
      },
    });
    const live = createLiveConnection({
      address: toLiveAddress(apiBaseUrl),
      session,
      authenticate: authenticateSocket,
    });
    return { provide: { api, session, live, authenticatePage: authenticatePageSocket } };
  },
});
