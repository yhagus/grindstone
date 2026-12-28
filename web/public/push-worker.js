// Shows notifications that arrive by Web Push, also while no page is open. `app/utils/browserPush.ts`
// registers it. It has no cache and handles no requests, and stays JavaScript because no build step
// touches the files in this directory. The API describes the message in its README, "Browser push".

// Without open requests to finish, a new version can take over at once.
self.addEventListener("install", () => self.skipWaiting());

self.addEventListener("push", (event) => {
  const { title, body, language, url, tag } = event.data.json();
  // One with the same tag replaces the other, so a message that is sent again shows once.
  event.waitUntil(
    self.registration.showNotification(title, { body, lang: language, tag, data: { url } }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil(openSource(event.notification.data.url));
});

/** Another page of the application stays as it is, because it can hold edits that are not saved. */
async function openSource(url) {
  const windows = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
  const shown = windows.find((window) => window.url === url);
  return shown ? shown.focus() : self.clients.openWindow(url);
}
