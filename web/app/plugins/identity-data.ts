/** Drops everything the pages loaded once the session acts under another identity, or has ended. */
export default defineNuxtPlugin({
  name: "identity-data",
  dependsOn: ["api"],
  setup(nuxtApp) {
    watch(nuxtApp.$session.activeIdentity, (_, previous) => {
      // The first answer of the API after a failed start changes nothing for what is loading now.
      if (!previous) return;

      // This also discards the answers that are still on their way.
      nuxtApp.runWithContext(() => clearNuxtData());
    });
  },
});
