import { randomUUID } from "node:crypto";

import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import type { components } from "../app/generated/api";
import {
  confirmAction,
  ENGLISH,
  findUser,
  LANGUAGES,
  openPage,
  rowOf,
  signInAsAdministrator,
} from "./support/accessManagement";
import {
  asAdministrator,
  createUnverifiedAccount,
  createUser,
  createVerifiedAccount,
  newAccount,
} from "./support/accounts";
import type { Account } from "./support/accounts";
import { openUserMenu } from "./support/dashboards";
import { apiUrl } from "./support/environment";
import {
  expectSignedOut,
  expectSignedOutForGood,
  holdAnswer,
  PROFILE_URL,
  REFRESH_URL,
} from "./support/session";
import { signIn, submitSignInForm } from "./support/signIn";

const PATHS = ["/admin/users", "/admin/identities", "/admin/administrators", "/admin/sessions"];

/** Creates a user who opens the Administrator dashboard but may only read the settings. */
async function createSettingsReader(request: APIRequestContext): Promise<Account> {
  const account = newAccount();
  await asAdministrator(request, async (headers) => {
    const creation = await request.post(`${apiUrl}/api/v1/roles`, {
      headers,
      data: { name: `reader-${randomUUID()}`, permissions: ["settings:read"] },
    });
    expect(creation.status()).toBe(201);
    const role: components["schemas"]["v1RoleView"] = await creation.json();
    const data = { ...account, roleIds: [role.id], emailVerified: true };
    const user = await request.post(`${apiUrl}/api/v1/users`, { headers, data });
    expect(user.status()).toBe(201);
  });
  return account;
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("finds a user with their verification and identities", async ({ page, request }) => {
      const administrator = await createUser(request, ["admin"]);
      const both = await createUser(request, ["admin", "user"]);
      const unverified = await createUnverifiedAccount(request);
      await signInAsAdministrator(page, administrator, text);
      await openPage(page, text.users, text);
      await expect(page).toHaveURL("/admin/users");

      const row = await findUser(page, both.email, text);
      await expect(row).toContainText(text.verified);
      await expect(row).toContainText(text.administratorEnabled);
      await expect(row).toContainText(text.staffEnabled);

      const other = await findUser(page, unverified.email, text);
      await expect(other).toContainText(text.unverified);
      await expect(other).toContainText(text.staffEnabled);
      await expect(other).not.toContainText(text.administratorEnabled);
    });

    test("ends the use of an identity in an open session", async ({ page, request, browser }) => {
      const administrator = await createUser(request, ["admin"]);
      const user = await createUser(request, ["admin", "user"]);
      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto("/login");
      await submitSignInForm(elsewhere, user, text);
      await elsewhere.getByRole("button", { name: text.administrator }).click();
      await openPage(elsewhere, text.users, text);

      await signInAsAdministrator(page, administrator, text);
      await openPage(page, text.identities, text);
      const row = await findUser(page, user.email, text);
      await confirmAction(row, text.disableAdministrator);
      await expect(row).toContainText(text.administratorDisabled);
      await expect(row).toContainText(text.staffEnabled);

      await elsewhere.getByRole("link", { name: text.sessions, exact: true }).click();
      await expect(elsewhere.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(elsewhere).toHaveURL("/");
      await elsewhere.reload();
      await expect(elsewhere.getByRole("heading", { name: text.staff })).toBeVisible();
      const refusal = await elsewhere.evaluate(async () => {
        const { error, response } = await window.useNuxtApp().$api.POST("/api/v1/auth/identity", {
          body: { identityType: "administrator" },
        });
        return [response.status, error?.errorCode];
      });
      expect(refusal).toEqual([403, "AUTH_IDENTITY_UNAVAILABLE"]);
      await elsewhere.context().close();
    });

    test("revokes a listed session", async ({ page, request, browser }) => {
      const administrator = await createUser(request, ["admin"]);
      const user = await createVerifiedAccount(request);
      const elsewhere = await (await browser.newContext()).newPage();
      await signInAsAdministrator(page, administrator, text);
      await elsewhere.goto("/login");
      const login = elsewhere.waitForResponse(
        (response) =>
          response.url().endsWith("/auth/login") && response.request().method() === "POST",
      );
      await submitSignInForm(elsewhere, user, text);
      const { accessToken, refreshToken }: components["schemas"]["v1LoginResponse"] = await (
        await login
      ).json();
      await expect(elsewhere.getByRole("heading", { name: text.staff })).toBeVisible();

      await openPage(page, text.sessions, text);
      await expect(rowOf(page, administrator.email)).toContainText(text.thisSession);
      const row = rowOf(page, user.email);
      await expect(row).toContainText(text.passwordProvider);
      await expect(row).toContainText("Chrome");
      await expect(row).toContainText("127.0.0.1");
      await expect(row).not.toContainText(text.thisSession);
      await confirmAction(row, text.revoke);
      await expect(row).toBeHidden();
      await expect(page.getByRole("status").filter({ hasText: user.email })).toBeFocused();

      const headers = { Authorization: `Bearer ${accessToken}` };
      expect((await request.get(PROFILE_URL, { headers })).status()).toBe(401);
      const refresh = await request.post(REFRESH_URL, { data: { refreshToken } });
      expect(refresh.status()).toBe(401);
      await elsewhere.reload();
      await expect(elsewhere.getByRole("heading", { name: text.signIn })).toBeVisible();
      await elsewhere.context().close();
    });

    test("keeps Staff out of every page and operation", async ({ page, request }) => {
      const staff = await createUser(request, ["user"]);
      await page.goto("/login");
      await submitSignInForm(page, staff, text);
      const dashboard = page.getByRole("heading", { name: text.staff });
      await expect(dashboard).toBeVisible();

      for (const path of PATHS) {
        await page.goto(path);
        await expect(dashboard).toBeVisible();
        await expect(page).toHaveURL("/");
      }

      const refusals = await page.evaluate(async () => {
        const { $api } = window.useNuxtApp();
        const id = "00000000-0000-4000-8000-000000000001";
        const answers = [
          await $api.GET("/api/v1/users"),
          await $api.PUT("/api/v1/users/{id}/identities/{identityType}", {
            params: { path: { id, identityType: "administrator" } },
            body: { enabled: false },
          }),
          await $api.GET("/api/v1/sessions"),
          await $api.DELETE("/api/v1/users/{id}/sessions/{sessionId}", {
            params: { path: { id, sessionId: id } },
          }),
        ];
        return answers.map(({ error, response }) => [response.status, error?.errorCode]);
      });
      expect(refusals).toEqual([
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
      ]);
    });

    test("explains a missing permission on every page", async ({ page, request }) => {
      await signInAsAdministrator(page, await createSettingsReader(request), text);
      // The navigation leaves these pages out, but a link from elsewhere can lead there.
      for (const path of ["users", "identities", "administrators", "sessions"]) {
        await page.goto(`/admin/${path}`);
        await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.forbidden);
      }
    });

    test("offers administrators only the dashboards they left themselves", async ({
      page,
      request,
    }) => {
      const both = await createUser(request, ["admin", "user"]);
      await page.goto("/login");
      await submitSignInForm(page, both, text);
      await page.getByRole("button", { name: text.administrator }).click();
      await openPage(page, text.identities, text);
      const row = await findUser(page, both.email, text);
      const switchButton = page.getByRole("button", { name: text.switchToStaff });
      await openUserMenu(page);
      await expect(switchButton).toBeVisible();

      await confirmAction(row, text.disableStaff);
      await openUserMenu(page);
      await expect(switchButton).toBeHidden();

      await row.getByRole("button", { name: text.enableStaff }).click();
      await openUserMenu(page);
      await expect(switchButton).toBeVisible();
    });

    test("takes administrators who demote themselves where they may go", async ({
      page,
      request,
    }) => {
      const both = await createUser(request, ["admin", "user"]);
      await page.goto("/login");
      await submitSignInForm(page, both, text);
      await page.getByRole("button", { name: text.administrator }).click();
      await openPage(page, text.administrators, text);
      await confirmAction(await findUser(page, both.email, text), text.disableAdministrator);
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await openUserMenu(page);
      await expect(page.getByRole("button", { name: text.switchToAdministrator })).toBeHidden();
      await page.context().clearCookies();

      const only = await createUser(request, ["admin"]);
      await page.evaluate(() => localStorage.clear());
      await signInAsAdministrator(page, only, text);
      await openPage(page, text.administrators, text);
      await confirmAction(await findUser(page, only.email, text), text.disableAdministrator);
      await expect(page.getByRole("heading", { name: text.signIn })).toBeVisible();
    });
  });
}

test("pages through the users that match", async ({ page, request }) => {
  const name = `Page ${randomUUID()}`;
  await asAdministrator(request, async (headers) => {
    for (let index = 0; index < 21; index += 1) {
      const data = { ...newAccount(), name, emailVerified: true };
      const creation = await request.post(`${apiUrl}/api/v1/users`, { headers, data });
      expect(creation.status()).toBe(201);
    }
  });
  await signInAsAdministrator(page, await createUser(request, ["admin"]));
  await openPage(page, "Users");
  await page.getByLabel("Name or email").fill(name);
  await page.getByLabel("Name or email").press("Enter");

  const pages = page.getByRole("navigation", { name: "Pages" });
  await expect(pages).toContainText("Page 1 of 2");
  await expect(page.getByText(name)).toHaveCount(20);
  await pages.getByRole("button", { name: "Next" }).click();
  await expect(pages).toContainText("Page 2 of 2");
  await expect(page.getByText(name)).toHaveCount(1);

  // Another search starts at its first page.
  await page.getByLabel("Name or email").fill("example.test");
  await page.getByLabel("Name or email").press("Enter");
  await expect(pages).toContainText("Page 1 of");
  await page.getByLabel("Name or email").fill(`${name} nobody`);
  await page.getByLabel("Name or email").press("Enter");
  await expect(page.getByText("No users match.")).toBeVisible();
});

test("steps back when the last page disappears", async ({ page, request }) => {
  const name = `Step ${randomUUID()}`;
  await signInAsAdministrator(page, await createUser(request, ["admin"]));
  const removedIds: string[] = [];
  await asAdministrator(request, async (headers) => {
    for (let index = 0; index < 22; index += 1) {
      const data = { ...newAccount(), name, emailVerified: true };
      const creation = await request.post(`${apiUrl}/api/v1/users`, { headers, data });
      expect(creation.status()).toBe(201);
    }
    const list = await request.get(`${apiUrl}/api/v1/users`, { headers, params: { search: name } });
    const { items }: components["schemas"]["v1ListUsersResponse"] = await list.json();
    removedIds.push(...items.slice(0, 2).map(({ id }) => id));
  });
  await openPage(page, "Identities");
  await page.getByLabel("Name or email").fill(name);
  await page.getByLabel("Name or email").press("Enter");
  const pages = page.getByRole("navigation", { name: "Pages" });
  await pages.getByRole("button", { name: "Next" }).click();
  await expect(pages).toContainText("Page 2 of 2");
  await expect(page.getByText(name)).toHaveCount(2);

  await asAdministrator(request, async (headers) => {
    for (const id of removedIds) {
      expect((await request.delete(`${apiUrl}/api/v1/users/${id}`, { headers })).status()).toBe(
        204,
      );
    }
  });
  await confirmAction(page.getByRole("main").getByRole("listitem").first(), "Disable Staff");

  await expect(page.getByText(name)).toHaveCount(20);
  await expect(pages).toBeHidden();
});

test("filters the users by identity", async ({ page, request }) => {
  const staff = await createUser(request, ["user"]);
  await signInAsAdministrator(page, await createUser(request, ["admin"]));
  await openPage(page, "Identities");
  await expect(page.getByRole("main")).toContainText(
    "A user with both identities disabled cannot sign in",
  );
  await findUser(page, staff.email);

  await page.getByLabel("Show").selectOption("Holders of the Administrator identity");
  await expect(page.getByText("No users match.")).toBeVisible();
  await page.getByLabel("Show").selectOption("Holders of the Staff identity");
  await expect(rowOf(page, staff.email)).toBeVisible();
});

test("ends every use of an account whose last identity is disabled", async ({
  page,
  request,
  browser,
}) => {
  const user = await createVerifiedAccount(request);
  const elsewhere = await (await browser.newContext()).newPage();
  const { refreshToken } = await signIn(elsewhere, user);

  await signInAsAdministrator(page, await createUser(request, ["admin"]));
  await openPage(page, "Identities");
  const row = await findUser(page, user.email);
  await row.getByRole("button", { name: "Disable Staff" }).click();
  const question = row.getByRole("group");
  await expect(question).toContainText("They can no longer sign in");
  await question.getByRole("button", { name: "Disable Staff" }).click();
  await expect(row).toContainText("Staff: Disabled");

  expect((await request.post(REFRESH_URL, { data: { refreshToken } })).status()).toBe(401);
  await elsewhere.reload();
  await expectSignedOut(elsewhere);
  await submitSignInForm(elsewhere, user);
  await expect(elsewhere.getByRole("alert")).toContainText("no access to a dashboard");
  await elsewhere.context().close();
});

test("offers the next action before the header has caught up", async ({ page, request }) => {
  const user = await createUser(request, ["admin", "user"]);
  await signInAsAdministrator(page, await createUser(request, ["admin"]));
  await page.goto("/admin/administrators");
  const row = await findUser(page, user.email);
  const check = await holdAnswer(page, PROFILE_URL);

  await row.getByRole("button", { name: ENGLISH.disableAdministrator }).click();
  await row.getByRole("group").getByRole("button").first().click();
  await check.answered;
  await expect(row.getByRole("group")).toBeHidden();
  await row.getByRole("button", { name: ENGLISH.enableAdministrator }).click();
  await expect(row).toContainText(ENGLISH.administratorEnabled);
  check.release();
  await page.unrouteAll({ behavior: "wait" });
});

test("signs out for good when the current session is revoked", async ({ page, request }) => {
  const administrator = await createUser(request, ["admin"]);
  await signInAsAdministrator(page, administrator);
  await openPage(page, "Sessions");
  const row = rowOf(page, administrator.email);
  await row.getByRole("button", { name: "Revoke" }).click();
  await expect(row.getByRole("group")).toContainText("Revoking it signs you out here.");
  await row.getByRole("group").getByRole("button", { name: "Revoke" }).click();

  await expect(page.getByText("You are signed out.")).toBeVisible();
  await expectSignedOutForGood(page);
});

test.describe("on a narrow screen", () => {
  test.use({ viewport: { width: 320, height: 640 } });

  test("works with the keyboard and fits", async ({ page, request }) => {
    const user = await createUser(request, ["admin", "user"]);
    await signInAsAdministrator(page, await createUser(request, ["admin"]));
    for (const path of PATHS) {
      await page.goto(path);
      await expect(page.getByRole("main").getByRole("listitem").first()).toBeVisible();
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
      );
      expect(overflow, path).toBe(0);
    }

    await page.goto("/admin/administrators");
    const row = await findUser(page, user.email);
    const disable = row.getByRole("button", { name: ENGLISH.disableAdministrator });
    await disable.focus();
    await page.keyboard.press("Enter");
    await expect(row.getByRole("group")).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(row.getByRole("group")).toBeHidden();
    await expect(disable).toBeFocused();

    await page.keyboard.press("Enter");
    await expect(row.getByRole("group")).toBeFocused();
    await page.keyboard.press("Tab");
    await page.keyboard.press("Enter");
    const enable = row.getByRole("button", { name: ENGLISH.enableAdministrator });
    await expect(enable).toBeFocused();
    await expect(row).toContainText(ENGLISH.administratorDisabled);

    await page.keyboard.press("Enter");
    await expect(row).toContainText(ENGLISH.administratorEnabled);
    await expect(disable).toBeFocused();
  });
});
