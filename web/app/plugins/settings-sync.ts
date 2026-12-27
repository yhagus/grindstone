/** Loads the settings of the account for each sign-in and saves what is left when the page closes. */
export default defineNuxtPlugin({
  name: "settings-sync",
  dependsOn: ["api"],
  setup(nuxtApp) {
    const { $session, $settings } = nuxtApp;

    watch(
      $session.id,
      (id) => {
        const previous = $settings.sessionId.value;
        $settings.sessionId.value = id;
        if (previous && previous !== id) removeAccountCopies(previous);
      },
      { immediate: true, flush: "sync" },
    );

    watch(
      $session.activeIdentity,
      (identity) => {
        $settings.activeIdentity.value = identity;
      },
      { immediate: true, flush: "sync" },
    );

    // The API refuses a request that was on its way while the identity changed, so this asks again.
    watch(
      [$session.id, $session.activeIdentity],
      () => {
        void $settings.accountPreferences.refresh();
        // Changes to them wait while another identity is active.
        for (const sidebar of $settings.workspaceSidebars.values()) void sidebar.save();
        for (const display of $settings.workItemDisplays.values()) void display.save();
      },
      { immediate: true },
    );
    onTabReturn(() => void $settings.accountPreferences.refresh());

    function saveOnLeave(): void {
      for (const settings of $settings.accountSettings.value) settings.saveOnLeave();
    }
    window.addEventListener("pagehide", saveOnLeave);
    // A phone can end a page in the background without another word.
    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "hidden") saveOnLeave();
    });
  },
});
