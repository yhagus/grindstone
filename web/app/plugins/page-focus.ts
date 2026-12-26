/**
 * Moves the focus to the content of each page that replaces another one. The button or link that had
 * it is often gone, and a user of the keyboard or a screen reader would start over at the top.
 */
export default defineNuxtPlugin({
  name: "page-focus",
  setup(nuxtApp) {
    const router = useRouter();
    let shownPath: string | undefined;

    nuxtApp.hook("page:finish", async () => {
      const { path } = router.currentRoute.value;
      const hasReplacedPage = shownPath !== undefined && shownPath !== path;
      shownPath = path;
      if (!hasReplacedPage) return;

      await nextTick();
      // The router has already set the scroll position. The skip link leads here too.
      document.getElementById("main-content")?.focus({ preventScroll: true });
    });
  },
});
