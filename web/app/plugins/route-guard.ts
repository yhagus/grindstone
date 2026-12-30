import type { RouteLocationNormalized, RouteLocationRaw } from "vue-router";

declare module "#app" {
  interface PageMeta {
    /**
     * The identity that a session has to act under for this page. Send visitors who are not signed in
     * to the sign-in page, and every other session to its own start.
     */
    dashboard?: SessionIdentity;
    /** Whether a page of a project also serves those who reach only a part of it. */
    isOpenToPart?: boolean;
    /** Whether a page of a project also serves those who may use nothing but its intake. */
    isOpenToIntake?: boolean;
    /** Whether the page has the room of the window, outside the dashboards. For content in columns. */
    isWide?: boolean;
  }
}

/** Keeps pages with `dashboard` closed to everyone else, on entry and while open. */
export default defineNuxtPlugin({
  name: "route-guard",
  dependsOn: ["api"],
  setup(nuxtApp) {
    const { isSignedIn, endedBy, activeIdentity } = nuxtApp.$session;
    const router = useRouter();

    /** Where a visitor who may not see the page at `to` belongs. */
    function findRedirect({
      meta,
      fullPath,
      query,
    }: RouteLocationNormalized): RouteLocationRaw | undefined {
      if (!meta.dashboard) return undefined;

      // The page of the choice is never a destination itself. It holds the one to go on to.
      const isChoice = meta.dashboard === "not-chosen";
      if (!isSignedIn.value) {
        return signInLocation(isChoice ? readReturnPath(query.redirect) : fullPath);
      }

      // Unknown while the API cannot be reached. The page then asks it again and shows the problem.
      const identity = activeIdentity.value;
      if (!identity || identity === meta.dashboard) return undefined;
      if (identity === "not-chosen") return choiceLocation(fullPath);
      return isChoice ? readReturnPath(query.redirect) : HOME_PATHS[identity];
    }

    async function leaveForbiddenPage(): Promise<void> {
      const redirect = findRedirect(router.currentRoute.value);
      if (!redirect) return;

      // Someone who signed out has finished here. Anyone else continues where they were.
      const hasFinished = !isSignedIn.value && endedBy.value !== "expired";
      await router.replace(hasFinished ? "/login" : redirect);
    }

    addRouteMiddleware("dashboard", (to) => findRedirect(to), { global: true });

    watch([isSignedIn, activeIdentity], leaveForbiddenPage);
    // The session can change while a page that it was allowed to open is still loading.
    router.afterEach((_to, _from, failure) => {
      if (!failure) void leaveForbiddenPage();
    });
  },
});
