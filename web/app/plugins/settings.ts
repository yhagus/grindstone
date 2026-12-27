/**
 * Provides what users set up for themselves as `$settings`. Components use `usePreferences()`,
 * `useLocale()` and `useSidebar()` instead. This runs before anything is shown.
 * `settings-sync.ts` keeps it in line with the account.
 */
export default defineNuxtPlugin({
  name: "settings",
  enforce: "pre",
  setup(nuxtApp) {
    const { reportProblem } = useTreeNotice();
    const settings: Settings = createSettings(
      () => nuxtApp.$api,
      (workspaceId) => reportProblem({ kind: "pins-refused" }, workspaceId),
    );
    return { provide: { settings } };
  },
});
