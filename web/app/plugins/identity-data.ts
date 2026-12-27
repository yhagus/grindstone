/**
 * Drops everything the pages loaded once the session acts under another identity, or has ended, and what
 * the tree of a workspace keeps in memory also when the user leaves that workspace.
 */
export default defineNuxtPlugin({
  name: "identity-data",
  dependsOn: ["api"],
  setup(nuxtApp) {
    const { forgetWorkspace, forgetEverything } = useTreeMemory();
    const openWorkspace = useOpenWorkspace();

    watch(nuxtApp.$session.activeIdentity, (_, previous) => {
      // The first answer of the API after a failed start changes nothing for what is loading now.
      if (!previous) return;

      forgetEverything();
      // This also discards the answers that are still on their way.
      nuxtApp.runWithContext(() => clearNuxtData());
    });

    watch(
      () => openWorkspace.value?.id,
      (_, previousId) => {
        if (previousId) forgetWorkspace(previousId);
      },
      // The page of the next workspace may already add to what is dropped here.
      { flush: "sync" },
    );
  },
});
