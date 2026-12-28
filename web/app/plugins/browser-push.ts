import type { BrowserPush } from "~/utils/browserPush";

/** Provides `$push`, which keeps the browser subscribed for as long as the user is signed in. */
export default defineNuxtPlugin({
  name: "browser-push",
  dependsOn: ["api"],
  setup(): { provide: { push: BrowserPush } } {
    const { $api, $session } = useNuxtApp();
    return { provide: { push: createBrowserPush($api, $session) } };
  },
});
