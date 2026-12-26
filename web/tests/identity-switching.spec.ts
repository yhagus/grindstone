import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page, Request } from "@playwright/test";

import type { components } from "../app/generated/api";
import {
  createUser,
  createVerifiedAccount,
  replaceRoles,
  revokeSessions,
} from "./support/accounts";
import type { Account } from "./support/accounts";
import { administrator, apiUrl, webUrl } from "./support/environment";
import { holdAnswer, PROFILE_URL, REFRESH_URL } from "./support/session";
import { submitSignInForm } from "./support/signIn";

const IDENTITY_URL = `${apiUrl}/api/v1/auth/identity`;
const USERS_URL = `${apiUrl}/api/v1/users`;

const ENGLISH = {
  locale: "en-US",
  password: "Password",
  signIn: "Sign in",
  staff: "Staff dashboard",
  administrator: "Administrator dashboard",
  profile: "Your profile",
  choose: "Choose a dashboard",
  switchToStaff: "Switch to Staff",
  switchToAdministrator: "Switch to Administrator",
  unavailable: "You cannot open that dashboard with this sign-in. Ask an administrator for access.",
  choiceRequired: "Choose a dashboard before you continue.",
};
const INDONESIAN = {
  locale: "id-ID",
  password: "Kata sandi",
  signIn: "Masuk",
  staff: "Dasbor Staf",
  administrator: "Dasbor Administrator",
  profile: "Profil Anda",
  choose: "Pilih dasbor",
  switchToStaff: "Beralih ke Staf",
  switchToAdministrator: "Beralih ke Administrator",
  unavailable:
    "Anda tidak dapat membuka dasbor itu dengan sesi masuk ini. Minta akses kepada administrator.",
  choiceRequired: "Pilih dasbor sebelum melanjutkan.",
};
const LANGUAGES = [ENGLISH, INDONESIAN];

/** Signs in a new user with both identities and stops at the choice between them. */
async function signInWithBothIdentities(
  page: Page,
  request: APIRequestContext,
  text = ENGLISH,
): Promise<Account> {
  const account = await createUser(request, ["user", "admin"]);
  await page.goto("/login");
  await submitSignInForm(page, account, text);
  await expect(page.getByRole("heading", { name: text.choose })).toBeVisible();
  return account;
}

/** Presses the button `name` and returns the access token that the choice of an identity gave. */
async function selectIdentity(page: Page, name: string): Promise<string> {
  const selection = page.waitForResponse(
    (response) => response.url() === IDENTITY_URL && response.request().method() === "POST",
  );
  await page.getByRole("button", { name }).click();
  const answer: components["schemas"]["v1SelectIdentityResponse"] = await (await selection).json();
  return answer.accessToken;
}

async function expectStaffDashboard(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: ENGLISH.staff })).toBeVisible();
  await expect(page).toHaveURL("/");
}

async function expectAdministratorDashboard(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: ENGLISH.administrator })).toBeVisible();
  await expect(page).toHaveURL("/admin");
}

/** Requests the list of users as a page would, and returns the status of the answer. */
async function listUsers(page: Page): Promise<number> {
  return page.evaluate(async () => {
    const { response } = await window.useNuxtApp().$api.GET("/api/v1/users");
    return response.status;
  });
}

/** Refuses the next request to `url` in place of the API. */
async function refuseOnce(
  page: Page,
  url: string,
  statusCode: number,
  errorCode: string,
): Promise<void> {
  await page.route(
    url,
    (route) =>
      route.fulfill({
        status: statusCode,
        headers: {
          "Access-Control-Allow-Origin": webUrl,
          "Access-Control-Allow-Credentials": "true",
        },
        json: { statusCode, errorCode, message: "Refused" },
      }),
    { times: 1 },
  );
}

/** Lists the requests with `method` that the page sends to `url` from now on. */
function recordRequests(page: Page, method: string, url: string): Request[] {
  const requests: Request[] = [];
  page.on("request", (sent) => {
    if (sent.url() === url && sent.method() === method) requests.push(sent);
  });
  return requests;
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("opens the chosen dashboard and keeps it after a reload", async ({ page, request }) => {
      await signInWithBothIdentities(page, request, text);

      await page.getByRole("button", { name: text.staff }).click();

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await page.reload();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
    });

    test("switches both ways without another sign-in", async ({ page, request }) => {
      await signInWithBothIdentities(page, request, text);
      const roles = page.getByRole("region", { name: text.profile }).getByText(/^(admin|user)$/);

      await page.getByRole("button", { name: text.administrator }).click();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(page).toHaveURL("/admin");
      await expect(roles).toHaveText("admin");

      await page.getByRole("button", { name: text.switchToStaff }).click();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(roles).toHaveText("user");

      await page.getByRole("button", { name: text.switchToAdministrator }).click();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await page.reload();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(page).toHaveURL("/admin");
      await expect(roles).toHaveText("admin");
    });

    test("offers no switch to a Staff user", async ({ page, request }) => {
      const account = await createVerifiedAccount(request);
      await page.goto("/login");
      await submitSignInForm(page, account, text);

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page.getByRole("region", { name: text.profile })).toContainText(account.email);
      await expect(page.getByRole("button", { name: text.switchToAdministrator })).toBeHidden();
    });

    test("offers no switch to an Administrator", async ({ page }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);

      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(page.getByRole("region", { name: text.profile })).toContainText(
        administrator.email,
      );
      await expect(page.getByRole("button", { name: text.switchToStaff })).toBeHidden();
    });

    test("explains that a dashboard is no longer available", async ({ page, request }) => {
      const account = await signInWithBothIdentities(page, request, text);
      const problem = page.getByRole("main").getByRole("alert");
      await replaceRoles(request, account, ["user"]);

      await page.getByRole("button", { name: text.administrator }).click();
      await expect(problem).toHaveText(text.unavailable);
      await expect(page).toHaveURL("/choose");

      await page.getByRole("button", { name: text.staff }).click();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(problem).toBeHidden();
    });

    test("explains a refused switch and stays on the dashboard", async ({ page, request }) => {
      const account = await signInWithBothIdentities(page, request, text);
      await page.getByRole("button", { name: text.staff }).click();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await replaceRoles(request, account, ["user"]);

      await page.getByRole("button", { name: text.switchToAdministrator }).click();

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.unavailable);
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
    });

    // No page needs a permission yet, so the refusal is made up.
    test("explains that a page needs a chosen dashboard", async ({ page, request }) => {
      await signInWithBothIdentities(page, request, text);
      await refuseOnce(page, PROFILE_URL, 403, "AUTH_IDENTITY_REQUIRED");

      await page.getByRole("button", { name: text.staff }).click();

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.choiceRequired);
    });
  });
}

test("withdraws administration on a switch to Staff", async ({ page, request }) => {
  await signInWithBothIdentities(page, request);
  const earlierToken = await selectIdentity(page, ENGLISH.administrator);
  const headers = { Authorization: `Bearer ${earlierToken}` };
  await expectAdministratorDashboard(page);
  expect((await request.get(USERS_URL, { headers })).status()).toBe(200);

  await page.getByRole("button", { name: ENGLISH.switchToStaff }).click();
  await expectStaffDashboard(page);

  expect((await request.get(USERS_URL, { headers })).status()).toBe(401);
  await refuseOnce(page, USERS_URL, 401, "AUTH_UNAUTHENTICATED");
  const refreshed = page.waitForResponse(REFRESH_URL);
  expect(await listUsers(page)).toBe(403);
  await refreshed;
  await expectStaffDashboard(page);
});

test("keeps the access tokens of both identities out of storage", async ({ page, request }) => {
  await signInWithBothIdentities(page, request);
  const administratorToken = await selectIdentity(page, ENGLISH.administrator);
  await expectAdministratorDashboard(page);
  const staffToken = await selectIdentity(page, ENGLISH.switchToStaff);
  await expectStaffDashboard(page);

  const readable = await page.evaluate(() =>
    JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie]),
  );

  // The identity is there, so the check has something to find.
  expect(readable).toContain("staff");
  expect(readable).not.toContain(administratorToken);
  expect(readable).not.toContain(staffToken);
});

test("shows nothing of the earlier dashboard while the next one loads", async ({
  page,
  request,
}) => {
  await signInWithBothIdentities(page, request);
  await page.getByRole("button", { name: ENGLISH.administrator }).click();
  const profile = page.getByRole("region", { name: ENGLISH.profile });
  await expect(profile).toContainText("admin");
  const released = Promise.withResolvers<void>();
  await page.route(PROFILE_URL, async (route) => {
    await released.promise;
    await route.continue();
  });

  await page.getByRole("button", { name: ENGLISH.switchToStaff }).click();

  await expectStaffDashboard(page);
  await expect(profile.getByRole("status")).toHaveText("Loading your profile");
  await expect(profile).not.toContainText("admin");
  released.resolve();
  await expect(profile).toContainText("user");
});

for (const { browser, hasLocks } of [
  { browser: "a browser with locks", hasLocks: true },
  { browser: "a browser without locks", hasLocks: false },
]) {
  test(`does not return to administration after a slow refresh in ${browser}`, async ({
    page,
    request,
  }) => {
    if (!hasLocks) {
      await page.addInitScript(() => Reflect.deleteProperty(Navigator.prototype, "locks"));
    }
    await page.clock.install();
    await signInWithBothIdentities(page, request);
    await page.getByRole("button", { name: ENGLISH.administrator }).click();
    await expectAdministratorDashboard(page);
    const refresh = await holdAnswer(page, REFRESH_URL);
    await refuseOnce(page, USERS_URL, 401, "AUTH_UNAUTHENTICATED");
    const users = listUsers(page);
    await refresh.answered;

    const selections = recordRequests(page, "POST", IDENTITY_URL);
    const switchButton = page.getByRole("button", { name: ENGLISH.switchToStaff });
    await switchButton.click();
    await expect(switchButton).toHaveAttribute("aria-disabled", "true");
    // Longer than a tab waits for the refresh of a tab that was closed.
    await page.clock.fastForward(3_000);
    expect(selections).toHaveLength(0);
    refresh.release();

    await expectStaffDashboard(page);
    await users;
    expect(await listUsers(page)).toBe(403);
    await expectStaffDashboard(page);
  });
}

test("does not repeat a request of one identity under the other", async ({ page, request }) => {
  await signInWithBothIdentities(page, request);
  await page.getByRole("button", { name: ENGLISH.staff }).click();
  await expectStaffDashboard(page);
  await expect(page.getByRole("region", { name: ENGLISH.profile })).toContainText("user");
  const requests = recordRequests(page, "PATCH", PROFILE_URL);
  const released = Promise.withResolvers<void>();
  await page.route(PROFILE_URL, async (route) => {
    if (route.request().method() === "PATCH") await released.promise;
    await route.continue();
  });
  const change = page.evaluate(async () => {
    const { $api } = window.useNuxtApp();
    const { response } = await $api.PATCH("/api/v1/auth/me", { body: { name: "Countess" } });
    return response.status;
  });
  await expect.poll(() => requests.length).toBe(1);

  await page.getByRole("button", { name: ENGLISH.switchToAdministrator }).click();
  await expectAdministratorDashboard(page);
  released.resolve();

  expect(await change).toBe(401);
  expect(requests).toHaveLength(1);
});

test("follows a choice made with an outdated access token", async ({ page, context, request }) => {
  await signInWithBothIdentities(page, request);
  const other = await context.newPage();
  await other.goto("/choose");
  await page.getByRole("button", { name: ENGLISH.staff }).click();
  await expectStaffDashboard(page);

  await other.getByRole("button", { name: ENGLISH.administrator }).click();

  await expectAdministratorDashboard(other);
  await other.reload();
  await expectAdministratorDashboard(other);
});

test("does not repeat a choice that another tab already made", async ({
  page,
  context,
  request,
}) => {
  await signInWithBothIdentities(page, request);
  const other = await context.newPage();
  await other.goto("/choose");
  await page.getByRole("button", { name: ENGLISH.staff }).click();
  await expectStaffDashboard(page);
  const selections = recordRequests(other, "POST", IDENTITY_URL);

  await other.getByRole("button", { name: ENGLISH.staff }).click();

  await expectStaffDashboard(other);
  expect(selections).toHaveLength(1);
});

test("does not repeat a choice that is no longer available", async ({ page, request }) => {
  const account = await signInWithBothIdentities(page, request);
  await page.getByRole("button", { name: ENGLISH.staff }).click();
  await expectStaffDashboard(page);
  await replaceRoles(request, account, ["user"]);
  await refuseOnce(page, IDENTITY_URL, 401, "AUTH_UNAUTHENTICATED");
  const selections = recordRequests(page, "POST", IDENTITY_URL);

  await page.getByRole("button", { name: ENGLISH.switchToAdministrator }).click();

  await expect(page.getByRole("main").getByRole("alert")).toHaveText(ENGLISH.unavailable);
  await expectStaffDashboard(page);
  expect(selections).toHaveLength(1);
  await expect(page.getByRole("button", { name: ENGLISH.switchToAdministrator })).toBeHidden();
});

test("goes to sign-in when the session has ended before the choice", async ({ page, request }) => {
  const account = await signInWithBothIdentities(page, request);
  await revokeSessions(request, account);

  await page.getByRole("button", { name: ENGLISH.staff }).click();

  await expect(page.getByRole("main").getByRole("status")).toContainText("session has ended");
});
