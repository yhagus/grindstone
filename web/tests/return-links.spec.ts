import { expect, test } from "@playwright/test";

import { createUser, createVerifiedAccount } from "./support/accounts";
import {
  expectAdministratorDashboard,
  expectStaffDashboard,
  IDENTITY_URL,
  LANGUAGES,
  recordRequests,
} from "./support/dashboards";
import { signIn, submitSignInForm } from "./support/signIn";

const DESTINATION = "/admin?from=bookmark#profile";

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("keeps the destination through sign-in, the choice and reloads", async ({
      page,
      request,
    }) => {
      const account = await createUser(request, ["user", "admin"]);
      const signInHeading = page.getByRole("heading", { name: text.signIn });
      const choice = page.getByRole("heading", { name: text.choose });
      const dashboard = page.getByRole("heading", { name: text.administrator });

      await page.goto(DESTINATION);
      await expect(signInHeading).toBeVisible();
      await page.reload();
      await expect(signInHeading).toBeVisible();
      await submitSignInForm(page, account, text);

      await expect(choice).toBeVisible();
      await page.reload();
      await expect(choice).toBeVisible();
      await page.getByRole("button", { name: text.administrator }).click();

      await expect(dashboard).toBeVisible();
      await expect(page).toHaveURL(DESTINATION);
      await page.reload();
      await expect(dashboard).toBeVisible();
      await expect(page).toHaveURL(DESTINATION);
    });

    test("opens the chosen dashboard when the destination belongs to the other", async ({
      page,
      request,
    }) => {
      const account = await createUser(request, ["user", "admin"]);
      await page.goto(DESTINATION);
      await submitSignInForm(page, account, text);

      await page.getByRole("button", { name: text.staff }).click();

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
    });
  });
}

test("keeps the destination of a session that ended before the choice", async ({
  page,
  request,
}) => {
  const account = await createUser(request, ["user", "admin"]);
  await page.goto(DESTINATION);
  await submitSignInForm(page, account);
  await expect(page.getByRole("heading", { name: "Choose a dashboard" })).toBeVisible();
  await page.context().clearCookies();
  await page.reload();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();

  await submitSignInForm(page, account);
  await page.getByRole("button", { name: "Administrator dashboard" }).click();

  await expect(page.getByRole("heading", { name: "Administrator dashboard" })).toBeVisible();
  await expect(page).toHaveURL(DESTINATION);
});

test("goes on from the sign-in page when another tab signed in", async ({
  page,
  context,
  request,
}) => {
  await page.goto(DESTINATION);
  await signIn(await context.newPage(), await createUser(request, ["admin"]));

  await page.reload();

  await expect(page.getByRole("heading", { name: "Administrator dashboard" })).toBeVisible();
  await expect(page).toHaveURL(DESTINATION);
});

test("refuses a link into administration without changing the identity", async ({
  page,
  request,
}) => {
  const account = await createUser(request, ["user", "admin"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await page.getByRole("button", { name: "Staff dashboard" }).click();
  await expectStaffDashboard(page);
  const selections = recordRequests(page, "POST", IDENTITY_URL);

  for (const link of [DESTINATION, "/login?redirect=/admin", "/choose?redirect=/admin"]) {
    await page.goto(link);
    await expectStaffDashboard(page);
  }

  expect(selections).toEqual([]);
});

const HOSTILE_DESTINATIONS = [
  "https://example.com/admin",
  "//example.com/admin",
  "///example.com/admin",
  "/\\example.com/admin",
  "\\\\example.com/admin",
  "/\t/example.com/admin",
  "/.//example.com/admin",
  "/admin/..//example.com",
  "/%2Fexample.com/admin",
  "/%5Cexample.com/admin",
  "%2F%2Fexample.com/admin",
  "https%3A%2F%2Fexample.com",
  "javascript:document.title='hostile'",
  "/javascript:document.title='hostile'",
  "java\tscript:document.title='hostile'",
  "data:text/html,hostile",
  "/login?redirect=//example.com",
  "/reset-password?token=hostile",
  "/no-such-page",
];

for (const destination of HOSTILE_DESTINATIONS) {
  test(`ignores the destination ${JSON.stringify(destination)}`, async ({ page, request }) => {
    const account = await createUser(request, ["user", "admin"]);
    const visited: string[] = [];
    page.on("framenavigated", (frame) => visited.push(new URL(frame.url()).origin));
    const query = `redirect=${encodeURIComponent(destination)}`;

    await page.goto(`/login?${query}`);
    await submitSignInForm(page, account);
    await expect(page.getByRole("heading", { name: "Choose a dashboard" })).toBeVisible();
    await page.goto(`/choose?${query}`);
    await page.getByRole("button", { name: "Administrator dashboard" }).click();

    await expectAdministratorDashboard(page);
    expect(new Set(visited)).toEqual(new Set([new URL(page.url()).origin]));
    await expect(page).toHaveTitle("Administrator dashboard - Web application");
  });
}

test("ignores a destination that is given twice", async ({ page, request }) => {
  await page.goto("/login?redirect=/admin&redirect=//example.com");
  await submitSignInForm(page, await createVerifiedAccount(request));

  await expectStaffDashboard(page);
});
