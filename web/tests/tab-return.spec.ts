import { expect, test } from "@playwright/test";

import { createUser, revokeSessions, setIdentity } from "./support/accounts";
import {
  ENGLISH,
  expectAdministratorDashboard,
  expectStaffDashboard,
  openUserMenu,
  recordRequests,
  signInWithBothIdentities,
} from "./support/dashboards";
import {
  expectSignedOut,
  leaveTab,
  PROFILE_URL,
  REFRESH_URL,
  removeLocks,
  returnToTab,
  silenceOtherTabs,
} from "./support/session";
import { signIn } from "./support/signIn";

// What an open tab learns when the user comes back to it, without opening a page or pressing anything.

test("signs out a tab whose session was revoked meanwhile", async ({ page, request }) => {
  const account = await createUser(request, ["user"]);
  await signIn(page, account);
  await leaveTab(page);
  await revokeSessions(request, account);

  await returnToTab(page);

  await expectSignedOut(page);
  await expect(page.getByRole("main").getByRole("status")).toHaveText(ENGLISH.expired);
  await expect(page.getByText(account.email)).toBeHidden();
});

test("offers an identity that the user got meanwhile, until it is disabled", async ({
  page,
  request,
}) => {
  const account = await createUser(request, ["user"]);
  await signIn(page, account);
  const switchButton = page.getByRole("button", { name: ENGLISH.switchToAdministrator });
  await openUserMenu(page);
  await expect(switchButton).toBeHidden();

  await leaveTab(page);
  await setIdentity(request, account, "administrator", true);
  await returnToTab(page);
  await expect(switchButton).toBeVisible();

  await leaveTab(page);
  await setIdentity(request, account, "administrator", false);
  await returnToTab(page);
  await expect(switchButton).toBeHidden();
  await expectStaffDashboard(page);
});

test("leaves the dashboard of an identity that was disabled meanwhile", async ({
  page,
  request,
}) => {
  const account = await signInWithBothIdentities(page, request);
  await page.getByRole("button", { name: ENGLISH.administrator }).click();
  await expectAdministratorDashboard(page);
  await leaveTab(page);
  await setIdentity(request, account, "administrator", false);

  await returnToTab(page);

  await expectStaffDashboard(page);
  await openUserMenu(page);
  await expect(page.getByRole("button", { name: ENGLISH.switchToAdministrator })).toBeHidden();
});

test("opens the only dashboard that is left to choose", async ({ page, request }) => {
  const account = await signInWithBothIdentities(page, request);
  await leaveTab(page);
  await setIdentity(request, account, "administrator", false);

  await returnToTab(page);

  await expectStaffDashboard(page);
});

test("asks the API once for each return, and never while signed out", async ({ page, request }) => {
  await signIn(page, await createUser(request, ["user"]));
  const checks = recordRequests(page, "GET", PROFILE_URL);
  const refreshes = recordRequests(page, "POST", REFRESH_URL);

  for (const expected of [1, 2]) {
    await leaveTab(page);
    const check = page.waitForResponse(PROFILE_URL);
    await returnToTab(page);
    await (await check).finished();
    // More news of the same return, without leaving again.
    await returnToTab(page);
    await page.evaluate(() => navigator.locks.request("session", () => undefined));
    expect(checks).toHaveLength(expected);
  }
  expect(refreshes).toHaveLength(0);

  await page.getByRole("button", { name: ENGLISH.signOut }).click();
  await expectSignedOut(page);
  const requests: string[] = [];
  page.on("request", (sent) => requests.push(sent.url()));
  await leaveTab(page);
  await returnToTab(page);
  await page.evaluate(() => navigator.locks.request("session", () => undefined));
  expect(requests).toEqual([]);
});

for (const { browser, hasLocks } of [
  { browser: "a browser with locks", hasLocks: true },
  { browser: "a browser without locks", hasLocks: false },
]) {
  test(`keeps the latest identity when several tabs return at once in ${browser}`, async ({
    context,
    request,
  }) => {
    if (!hasLocks) await removeLocks(context);
    const first = await context.newPage();
    await signInWithBothIdentities(first, request);
    await first.getByRole("button", { name: ENGLISH.administrator }).click();
    await expectAdministratorDashboard(first);
    const others = [await context.newPage(), await context.newPage(), await context.newPage()];
    for (const tab of others) {
      await silenceOtherTabs(tab);
      await tab.goto("/admin");
      await expectAdministratorDashboard(tab);
      await leaveTab(tab);
    }
    await openUserMenu(first);
    await first.getByRole("button", { name: ENGLISH.switchToStaff }).click();
    await expectStaffDashboard(first);
    const refreshes = others.map((tab) => recordRequests(tab, "POST", REFRESH_URL));

    await Promise.all(others.map(returnToTab));

    for (const tab of [first, ...others]) {
      await expectStaffDashboard(tab);
      await expect(tab.getByRole("region", { name: ENGLISH.profile })).toContainText("user");
    }
    // Each tab needs an access token of its own, and asks for it once.
    expect(refreshes.map((requests) => requests.length)).toEqual([1, 1, 1]);
    await first.reload();
    await expectStaffDashboard(first);
  });
}
