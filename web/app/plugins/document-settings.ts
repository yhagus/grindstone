/**
 * Keeps the language and the appearance on `<html>`. A plugin outlives every page, so they also hold
 * on the error page. The startup script has already set them once, before the first paint.
 */
export default defineNuxtPlugin({
  name: "document-settings",
  // Before the plugin that waits for the session.
  enforce: "pre",
  dependsOn: ["settings"],
  setup() {
    const { locale } = useLocale();
    const { preferences } = usePreferences();

    useHead({ htmlAttrs: { lang: locale } });
    watch(preferences, showAppearance, { immediate: true });
  },
});
