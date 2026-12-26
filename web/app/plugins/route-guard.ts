import type { RouteLocationNormalized, RouteLocationRaw } from "vue-router";

declare module "#app" {
  interface PageMeta {
    /**
     * The identity that a session has to act under for this page. Send visitors who are not signed in
     * to the sign-in page, and every other session to its own start.
     */
    dashboard?: SessionIdentity;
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
    }: RouteLocationNormalized): RouteLocationRaw | undefined {
      if (!meta.dashboard) return undefined;
      if (!isSignedIn.value) return signInLocation(fullPath);

      // Unknown while the API cannot be reached. The page then asks it again and shows the problem.
      const identity = activeIdentity.value;
      if (!identity || identity === meta.dashboard) return undefined;
      return HOME_PATHS[identity];
    }

    addRouteMiddleware("dashboard", (to) => findRedirect(to), { global: true });

    watch([isSignedIn, activeIdentity], async () => {
      const redirect = findRedirect(router.currentRoute.value);
      if (!redirect) return;

      // Someone who signed out has finished here. Anyone else continues where they were.
      const hasFinished = !isSignedIn.value && endedBy.value !== "expired";
      await router.replace(hasFinished ? "/login" : redirect);
    });
  },
});
