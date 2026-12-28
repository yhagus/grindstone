import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "../support/accounts";
import type { Account } from "../support/accounts";
import {
  deliverPush,
  endPushOutage,
  fakePushService,
  findWorker,
  readEndpoint,
  recordSubscriptions,
  setPermission,
  startPushOutage,
} from "../support/browserPush";
import { findFaintParts } from "../support/contrast";
import { openUserMenu } from "../support/dashboards";
import { webUrl } from "../support/environment";
import { SETTINGS_LANGUAGES, settingsOf } from "../support/notificationSettings";
import type { SettingsText } from "../support/notificationSettings";
import { submitSignInForm } from "../support/signIn";
import { createWorkspace } from "../support/workspaces";

// Browser push from the choice in the settings to the click on a notification. Chromium without a window
// reaches no push service and shows no notifications, so a stand-in takes the place of each. What the API
// sends has its tests with the API.

async function openSettings(
  page: Page,
  request: APIRequestContext,
  user: Account,
  text: SettingsText,
) {
  const workspace = await createWorkspace(request, user);
  const path = `/${workspace.slug}/notification-settings`;
  await page.goto(path);
  await submitSignInForm(page, user, text);
  const settings = settingsOf(page, text);
  await expect(settings.push).toBeVisible();
  return { ...settings, path };
}

async function signOut(page: Page, text: SettingsText): Promise<void> {
  await openUserMenu(page);
  await page.getByRole("button", { name: text.signOut }).first().click();
  await expect(page).toHaveURL("/login");
}

for (const text of SETTINGS_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("explains every answer to the question of the browser", async ({ page, request }) => {
      const requests = await recordSubscriptions(page);
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const { push } = await openSettings(page, request, ada, text);
      await expect(push).toContainText(text.pushOff);
      // Without a window, the browser closes the question at once.
      await push.getByRole("button", { name: text.turnOn }).click();
      await expect(push).toContainText(text.dismissed);

      await setPermission(page, "denied");
      await push.getByRole("button", { name: text.turnOn }).click();
      await expect(push).toContainText(text.denied);

      // The permission is there, but the headless browser has no push service.
      await setPermission(page, "granted");
      await push.getByRole("button", { name: text.turnOn }).click();
      await expect(push.getByRole("alert")).toContainText(text.serviceUnreachable);
      await expect(push).toContainText(text.pushOff);
      expect(requests).toEqual([]);
    });

    test("turns push on, renews it with a sign-in and ends it with a sign-out", async ({
      page,
      context,
      request,
    }) => {
      await fakePushService(context);
      const requests = await recordSubscriptions(page);
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const ben = await createUser(request, ["user"], "Ben Carter");
      const settings = await openSettings(page, request, ada, text);
      expect(context.serviceWorkers()).toEqual([]);
      await context.grantPermissions(["notifications"]);
      await settings.push.getByRole("button", { name: text.turnOn }).click();
      await expect(settings.push).toContainText(text.pushOn);
      await expect(settings.push).toContainText(text.nothingChosen);
      // The focus ring shows for the keyboard only.
      await page.keyboard.press("Tab");
      expect(await findFaintParts(page, "main")).toEqual([]);
      await settings.event(text.mentions).getByLabel(text.push).click();
      await settings.save.click();
      await expect(settings.main.getByText(text.saved)).toBeVisible();
      await expect(settings.push).not.toContainText(text.nothingChosen);
      const first = await readEndpoint(page);
      expect(requests).toEqual([`PUT 204 ${first}`]);

      await page.reload();
      await expect(settings.push).toContainText(text.pushOn);
      expect(requests).toHaveLength(1);

      await signOut(page, text);
      await expect.poll(() => readEndpoint(page)).toBeNull();
      // Somebody else in the same browser gets nothing without asking for it.
      await submitSignInForm(page, ben, text);
      await expect(page).toHaveURL("/");
      await signOut(page, text);
      expect(requests).toHaveLength(1);
      expect(await readEndpoint(page)).toBeNull();

      await submitSignInForm(page, ada, text);
      await expect.poll(() => requests).toHaveLength(2);
      const second = await readEndpoint(page);
      expect(second).not.toBe(first);
      expect(requests[1]).toBe(`PUT 204 ${second}`);

      await page.goto(settings.path);
      await settings.push.getByRole("button", { name: text.turnOff }).click();
      await expect(settings.push).toContainText(text.pushOff);
      await expect.poll(() => requests.at(-1)).toBe("DELETE 204");
      expect(await readEndpoint(page)).toBeNull();
    });

    test("ends what somebody else left on when a person signs in", async ({
      page,
      context,
      request,
    }) => {
      await fakePushService(context);
      await context.grantPermissions(["notifications"]);
      const requests = await recordSubscriptions(page);
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const ben = await createUser(request, ["user"], "Ben Carter");
      const settings = await openSettings(page, request, ada, text);
      await settings.push.getByRole("button", { name: text.turnOn }).click();
      await expect(settings.push).toContainText(text.pushOn);

      const left = await readEndpoint(page);
      await startPushOutage(page);
      await signOut(page, text);
      await endPushOutage(page);
      expect(requests).toEqual([`PUT 204 ${left}`]);
      expect(await readEndpoint(page)).toBe(left);

      await submitSignInForm(page, ben, text);
      await expect(page).toHaveURL("/");
      await expect.poll(() => readEndpoint(page)).toBeNull();
      // Nor does the API hear of a subscription for the new session.
      expect(requests).toHaveLength(1);
    });
  });
}

test("the worker shows a message and opens its source", async ({ page, context, request }) => {
  await fakePushService(context);
  await context.grantPermissions(["notifications"]);
  const [text] = SETTINGS_LANGUAGES;
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const { push, path } = await openSettings(page, request, ada, text);
  await push.getByRole("button", { name: text.turnOn }).click();
  await expect(push).toContainText(text.pushOn);

  const worker = await findWorker(context);
  // Chromium opens and focuses windows only after a real click on a notification.
  await worker.evaluate(() => {
    const seen: unknown[] = [];
    Object.assign(self, { seen });
    const { registration, clients, WindowClient } = self as unknown as {
      registration: object;
      clients: object;
      WindowClient: { prototype: object };
    };
    Object.assign(registration, {
      showNotification: async (...shown: unknown[]) => void seen.push(["show", ...shown]),
    });
    Object.assign(clients, { openWindow: async (url: string) => void seen.push(["open", url]) });
    Object.assign(WindowClient.prototype, {
      async focus(this: { url: string }) {
        seen.push(["focus", this.url]);
      },
    });
  });
  const readSeen = (): Promise<unknown> => worker.evaluate(() => Reflect.get(self, "seen"));
  const click = (url: string): Promise<void> =>
    worker.evaluate((source) => {
      const seen: unknown[] = Reflect.get(self, "seen");
      const notification = { data: { url: source }, close: () => seen.push(["close"]) };
      const event = Object.assign(new Event("notificationclick"), {
        notification,
        waitUntil: () => undefined,
      });
      self.dispatchEvent(event);
    }, url);

  const source = `${webUrl}/atlas/work-items/ATL-142?comment=7`;
  await deliverPush(page, {
    title: "ATL-142",
    body: "Ada menyebut Anda",
    language: "id",
    url: source,
    tag: "n-1",
  });
  const options = { body: "Ada menyebut Anda", lang: "id", tag: "n-1", data: { url: source } };
  const shown = ["show", "ATL-142", options];
  await expect.poll(readSeen).toEqual([shown]);

  await click(source);
  const opened = [shown, ["close"], ["open", source]];
  await expect.poll(readSeen).toEqual(opened);
  const openPage = `${webUrl}${path}`;
  await click(openPage);
  await expect.poll(readSeen).toEqual([...opened, ["close"], ["focus", openPage]]);
});
