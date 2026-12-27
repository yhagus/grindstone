import { expect, test } from "@playwright/test";
import type { APIRequestContext, BrowserContext, Page, Response } from "@playwright/test";

import { revokeSessions } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  ENGLISH,
  expectAdministratorDashboard,
  expectStaffDashboard,
  IDENTITY_URL,
  LANGUAGES,
  listUsers,
  openUserMenu,
  refuseOnce,
  signInWithBothIdentities,
  USERS_URL,
} from "./support/dashboards";
import { holdAnswer, REFRESH_URL, removeLocks, silenceOtherTabs } from "./support/session";

/** Opens administration in two tabs that share the session of a new user with both identities. */
async function openAdministrationTabs(
  context: BrowserContext,
  request: APIRequestContext,
  text = ENGLISH,
): Promise<{ account: Account; first: Page; second: Page }> {
  const first = await context.newPage();
  const account = await signInWithBothIdentities(first, request, text);
  await first.getByRole("button", { name: text.administrator }).click();
  await expect(profileOf(first, text)).toContainText("admin");
  const second = await openAdministration(context, text);
  return { account, first, second };
}

/** Opens administration in another tab of a session that acts as Administrator. */
async function openAdministration(context: BrowserContext, text = ENGLISH): Promise<Page> {
  const tab = await context.newPage();
  await tab.goto("/admin");
  await expect(profileOf(tab, text)).toContainText("admin");
  return tab;
}

function profileOf(page: Page, text = ENGLISH) {
  return page.getByRole("region", { name: text.profile });
}

/** Notes on the page when it renders the dashboard `heading` from now on, even for a moment. */
async function watchForDashboard(tab: Page, heading: string): Promise<void> {
  await tab.evaluate((expected) => {
    new MutationObserver(() => {
      const headings = [...document.querySelectorAll("h1")].map((h1) => h1.textContent);
      if (headings.includes(expected)) document.documentElement.dataset.returned = "true";
    }).observe(document.body, { childList: true, subtree: true, characterData: true });
  }, heading);
}

async function expectNoReturn(tab: Page): Promise<void> {
  await expect(tab.locator("html")).not.toHaveAttribute("data-returned");
}

/** Watches the tabs from now on, when administration has to be over in all of them. */
async function watchForAdministration(tabs: Page[]) {
  const answers: Response[] = [];
  for (const tab of tabs) {
    tab.on("response", (response) => {
      if (response.url() === USERS_URL && response.ok()) answers.push(response);
    });
    await watchForDashboard(tab, ENGLISH.administrator);
  }
  return {
    async expectNone() {
      for (const tab of tabs) {
        expect(await listUsers(tab)).toBe(403);
        await expectNoReturn(tab);
      }
      expect(answers).toEqual([]);
    },
  };
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows one identity in both tabs until the session is revoked", async ({
      context,
      request,
    }) => {
      const { account, first, second } = await openAdministrationTabs(context, request, text);
      const tabs = [first, second];

      await openUserMenu(first);
      await first.getByRole("button", { name: text.switchToStaff }).click();
      for (const tab of tabs) {
        await expect(tab.getByRole("heading", { name: text.staff })).toBeVisible();
        await expect(tab).toHaveURL("/");
        await expect(profileOf(tab, text)).toContainText("user");
        await expect(profileOf(tab, text)).not.toContainText("admin");
      }
      expect(await listUsers(second)).toBe(403);

      await Promise.all(tabs.map((tab) => tab.reload()));
      for (const tab of tabs) {
        await expect(tab.getByRole("heading", { name: text.staff })).toBeVisible();
      }

      await openUserMenu(second);
      await second.getByRole("button", { name: text.switchToAdministrator }).click();
      for (const tab of tabs) {
        await expect(tab.getByRole("heading", { name: text.administrator })).toBeVisible();
        await expect(profileOf(tab, text)).toContainText("admin");
      }

      await revokeSessions(request, account);
      await listUsers(first);
      for (const tab of tabs) {
        await expect(tab.getByRole("heading", { name: text.signIn })).toBeVisible();
        await expect(tab.getByRole("main").getByRole("status")).toHaveText(text.expired);
        await expect(tab.getByText(account.email)).toBeHidden();
      }
    });

    test("closes administration in both tabs on a sign-out", async ({ context, request }) => {
      const { account, first, second } = await openAdministrationTabs(context, request, text);

      await first.getByRole("button", { name: text.signOut }).click();

      for (const tab of [first, second]) {
        await expect(tab.getByRole("heading", { name: text.signIn })).toBeVisible();
        await expect(tab.getByRole("main").getByRole("status")).toHaveText(text.signedOut);
        await expect(tab.getByText(account.email)).toBeHidden();
        expect(await listUsers(tab)).toBe(401);
      }
    });
  });
}

for (const { browser, hasLocks } of [
  { browser: "a browser with locks", hasLocks: true },
  { browser: "a browser without locks", hasLocks: false },
]) {
  test.describe(`in ${browser}`, () => {
    test.beforeEach(async ({ context }) => {
      if (!hasLocks) await removeLocks(context);
    });

    test("does not return to administration when a refresh answers after the switch", async ({
      context,
      request,
    }) => {
      const { first, second } = await openAdministrationTabs(context, request);
      const tabs = [first, second];
      const refresh = await holdAnswer(second, REFRESH_URL);
      await refuseOnce(second, USERS_URL, 401, "AUTH_UNAUTHENTICATED");
      const users = listUsers(second);
      await refresh.answered;

      await openUserMenu(first);
      await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
      // With locks, the switch waits for the refresh, and the request before it is still allowed.
      // Otherwise the switch overtakes the answer.
      if (hasLocks) {
        refresh.release();
        await users;
      }
      for (const tab of tabs) await expectStaffDashboard(tab);
      const administration = await watchForAdministration(tabs);
      refresh.release();
      await users;

      for (const tab of tabs) await expect(profileOf(tab)).toContainText("user");
      await administration.expectNone();
      for (const tab of tabs) await expectStaffDashboard(tab);
    });

    test("does not return to administration when the switch answers after a refresh", async ({
      context,
      request,
    }) => {
      const { first, second } = await openAdministrationTabs(context, request);
      const tabs = [first, second];
      const selection = await holdAnswer(first, IDENTITY_URL);
      await openUserMenu(first);
      await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
      await selection.answered;

      // The API refuses the token of the second tab, which then refreshes.
      const refusal = second.waitForResponse(USERS_URL);
      const users = listUsers(second);
      await refusal;
      if (hasLocks) selection.release();
      expect(await users).toBe(401);
      for (const tab of tabs) await expectStaffDashboard(tab);
      const administration = await watchForAdministration(tabs);
      selection.release();

      for (const tab of tabs) await expect(profileOf(tab)).toContainText("user");
      await administration.expectNone();
      for (const tab of tabs) await expectStaffDashboard(tab);
    });

    test("keeps the session when a switch makes several tabs refresh", async ({
      context,
      request,
    }) => {
      const { first, second } = await openAdministrationTabs(context, request);
      const tabs = [
        first,
        second,
        await openAdministration(context),
        await openAdministration(context),
      ];

      await openUserMenu(first);
      await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();

      for (const tab of tabs) {
        await expectStaffDashboard(tab);
        await expect(profileOf(tab)).toContainText("user");
      }
    });
  });
}

test("ignores a switch that answers after a later one", async ({ context, request }) => {
  await removeLocks(context);
  const { first, second } = await openAdministrationTabs(context, request);
  const tabs = [first, second];
  const selection = await holdAnswer(first, IDENTITY_URL);
  await openUserMenu(first);
  await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
  await selection.answered;
  await second.reload();
  for (const tab of tabs) await expectStaffDashboard(tab);
  await openUserMenu(second);
  await second.getByRole("button", { name: ENGLISH.switchToAdministrator }).click();
  for (const tab of tabs) await expectAdministratorDashboard(tab);

  await watchForDashboard(first, ENGLISH.staff);
  const answer = first.waitForResponse(IDENTITY_URL);
  selection.release();
  await (await answer).finished();

  expect(await listUsers(first)).toBe(200);
  for (const tab of tabs) await expectAdministratorDashboard(tab);
  await expectNoReturn(first);
});

test("hides administration while the next dashboard is still loading", async ({
  context,
  request,
}) => {
  const { first, second } = await openAdministrationTabs(context, request);
  const released = Promise.withResolvers<void>();
  const blocked: string[] = [];
  await second.route("**/_nuxt/**", async (route) => {
    blocked.push(route.request().url());
    await released.promise;
    await route.continue();
  });

  await openUserMenu(first);
  await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
  await expect.poll(() => blocked.length).toBeGreaterThan(0);
  await expect(second.getByRole("heading", { name: ENGLISH.administrator })).toBeHidden();
  await expect(profileOf(second)).toBeHidden();

  await openUserMenu(first);
  await first.getByRole("button", { name: ENGLISH.switchToAdministrator }).click();
  await expectAdministratorDashboard(first);
  const navigated = second.evaluate(
    () => new Promise<void>((resolve) => window.useNuxtApp().$router.afterEach(() => resolve())),
  );
  released.resolve();
  await navigated;
  await expectAdministratorDashboard(second);
  await expect(profileOf(second)).toContainText("admin");
});

test("sends nothing for a page whose identity another tab has left", async ({
  context,
  request,
}) => {
  const first = await context.newPage();
  await signInWithBothIdentities(first, request);
  await first.getByRole("button", { name: ENGLISH.administrator }).click();
  await expectAdministratorDashboard(first);
  const second = await context.newPage();
  await silenceOtherTabs(second);
  await second.goto("/admin");
  await expectAdministratorDashboard(second);
  await openUserMenu(first);
  await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
  await expectStaffDashboard(first);

  // Sent under the new identity, the API would answer 403.
  expect(await listUsers(second)).toBe(401);
  await expectStaffDashboard(second);
});
