import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser, uniqueEmail } from "../support/accounts";
import { administrator, apiUrl, webUrl } from "../support/environment";
import { ACCEPT_URL, issueInvitationLink, issueInvitations } from "../support/invitations";
import { expectDashboardOf, holdAnswer, PROFILE_URL } from "../support/session";
import { signIn, submitSignInForm } from "../support/signIn";

const PASSWORD = "first-password";

const ENGLISH = {
  locale: "en-US",
  password: "Password",
  signIn: "Sign in",
  invitations: "Invitations",
  email: "Email",
  issue: "Create invitation",
  link: "Invitation link",
  warning:
    "Anyone who has this link can use it. Hand it over privately, only to the person you invited. It is shown only now and works once.",
  copy: "Copy link",
  copied: "The link is copied.",
  open: "Open",
  accepted: "Accepted",
  revoked: "Revoked",
  revoke: "Revoke",
  accept: "Accept your invitation",
  name: "Name",
  createAccount: "Create account",
  staffDashboard: "Staff dashboard",
  profile: "Your profile",
  refused: "This invitation link no longer works",
};

const INDONESIAN: typeof ENGLISH = {
  locale: "id-ID",
  password: "Kata sandi",
  signIn: "Masuk",
  invitations: "Undangan",
  email: "Email",
  issue: "Buat undangan",
  link: "Tautan undangan",
  warning:
    "Siapa pun yang memiliki tautan ini dapat memakainya. Serahkan secara pribadi, hanya kepada orang yang Anda undang. Tautan hanya ditampilkan sekarang dan berlaku satu kali.",
  copy: "Salin tautan",
  copied: "Tautan sudah disalin.",
  open: "Terbuka",
  accepted: "Diterima",
  revoked: "Dicabut",
  revoke: "Cabut",
  accept: "Terima undangan Anda",
  name: "Nama",
  createAccount: "Buat akun",
  staffDashboard: "Dasbor Staf",
  profile: "Profil Anda",
  refused: "Tautan undangan ini tidak berlaku lagi",
};

async function openInvitations(page: Page, text = ENGLISH): Promise<void> {
  await page.goto("/login?redirect=/admin/invitations");
  await submitSignInForm(page, administrator, text);
  await expect(page.getByRole("heading", { name: text.invitations, level: 1 })).toBeVisible();
}

/** Issues an invitation on the page, which must be open, and returns the link it shows. */
async function issueOnPage(page: Page, email: string, text = ENGLISH): Promise<string> {
  await page.getByLabel(text.email).fill(email);
  await page.getByRole("button", { name: text.issue }).click();
  await expect(page.getByRole("heading", { name: email })).toBeFocused();

  return page.getByRole("textbox", { name: text.link }).inputValue();
}

function invitationsFor(page: Page, email: string) {
  return page.getByRole("main").getByRole("listitem").filter({ hasText: email });
}

async function submitAcceptance(page: Page, text = ENGLISH): Promise<void> {
  await page.getByLabel(text.name).fill("Grace Hopper");
  await page.getByLabel(text.password).fill(PASSWORD);
  await page.getByRole("button", { name: text.createAccount }).click();
}

for (const text of [ENGLISH, INDONESIAN]) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("brings a colleague from the invitation to the Staff dashboard", async ({
      page,
      context,
      browser,
    }) => {
      const email = uniqueEmail();
      await context.grantPermissions(["clipboard-read", "clipboard-write"]);
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await page.getByRole("link", { name: text.invitations }).click();
      const link = await issueOnPage(page, email, text);

      expect(link).toMatch(/\/accept-invitation#token=[\w-]{43}$/);
      expect(new URL(link).origin).toBe(webUrl);
      await expect(page.getByText(text.warning)).toBeVisible();
      await page.getByRole("button", { name: text.copy }).click();
      await expect(page.getByText(text.copied)).toBeVisible();
      expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(link);
      await expect(invitationsFor(page, email)).toContainText(text.open);

      const colleagueContext = await browser.newContext({ locale: text.locale });
      const colleague = await colleagueContext.newPage();
      await colleague.goto(link);
      await expect(colleague.getByRole("heading", { name: text.accept })).toBeVisible();
      await submitAcceptance(colleague, text);
      await expect(colleague.getByRole("heading", { name: text.staffDashboard })).toBeVisible();
      await expect(colleague).toHaveURL("/");
      await expect(colleague.getByRole("region", { name: text.profile })).toContainText(email);
      await colleagueContext.close();

      await page.reload();
      await expect(invitationsFor(page, email)).toContainText(text.accepted);
      await expect(page.getByRole("textbox", { name: text.link })).toBeHidden();
      expect(await page.content()).not.toContain(new URL(link).hash);
    });

    test("refuses the link of an invitation that was revoked on the page", async ({
      page,
      browser,
    }) => {
      const email = uniqueEmail();
      await openInvitations(page, text);
      const link = await issueOnPage(page, email, text);

      const invitation = invitationsFor(page, email);
      await invitation.getByRole("button", { name: text.revoke }).click();
      await expect(invitation).toContainText(text.open);
      await invitation.getByRole("group").getByRole("button", { name: text.revoke }).click();
      await expect(invitation).toContainText(text.revoked);
      await expect(invitation.getByText(email).locator("..")).toBeFocused();
      await expect(invitation.getByRole("button")).toHaveCount(0);
      await expect(page.getByRole("textbox", { name: text.link })).toBeHidden();

      const visitorContext = await browser.newContext({ locale: text.locale });
      const visitor = await visitorContext.newPage();
      await visitor.goto(link);
      await submitAcceptance(visitor, text);
      await expect(visitor.getByRole("heading", { name: text.refused })).toBeFocused();
      await expect(visitor.getByLabel(text.password)).toBeHidden();
      await visitorContext.close();
    });

    test("refuses a used link", async ({ page, request }) => {
      const email = uniqueEmail();
      const link = await issueInvitationLink(request, email);
      const token = new URLSearchParams(new URL(link).hash.slice(1)).get("token");
      const data = { token, name: "Grace Hopper", password: PASSWORD };
      expect((await request.post(ACCEPT_URL, { data })).status()).toBe(201);

      await page.goto(link);
      await submitAcceptance(page, text);

      await expect(page.getByRole("heading", { name: text.refused })).toBeFocused();
    });

    test("replaces the earlier invitation for the same address", async ({ page, browser }) => {
      const email = uniqueEmail();
      await openInvitations(page, text);
      const earlierLink = await issueOnPage(page, email, text);
      await expect(invitationsFor(page, email)).toHaveCount(1);
      await page.getByLabel(text.email).fill(email);
      await page.getByRole("button", { name: text.issue }).click();

      await expect(invitationsFor(page, email)).toHaveCount(2);
      await expect(invitationsFor(page, email).first()).toContainText(text.open);
      await expect(invitationsFor(page, email).last()).toContainText(text.revoked);
      const link = await page.getByRole("textbox", { name: text.link }).inputValue();
      expect(link).not.toBe(earlierLink);

      // The visitor tries the links in one tab, where the second changes only the fragment.
      const visitorContext = await browser.newContext({ locale: text.locale });
      const visitor = await visitorContext.newPage();
      await visitor.goto(earlierLink);
      await submitAcceptance(visitor, text);
      await expect(visitor.getByRole("heading", { name: text.refused })).toBeVisible();
      await visitor.goto(link);
      await expect(visitor).toHaveURL("/accept-invitation");
      await submitAcceptance(visitor, text);
      await expect(visitor.getByRole("heading", { name: text.staffDashboard })).toBeVisible();
      await visitorContext.close();
    });

    test("keeps Staff out of the page and the operations", async ({ page, request }) => {
      const staff = await createUser(request, ["user"]);
      await page.goto("/login?redirect=/admin/invitations");
      await submitSignInForm(page, staff, text);

      await expect(page.getByRole("heading", { name: text.staffDashboard })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("link", { name: text.invitations })).toBeHidden();

      const refusals = await page.evaluate(async () => {
        const { $api } = window.useNuxtApp();
        const id = "00000000-0000-4000-8000-000000000000";
        const answers = [
          await $api.GET("/api/v1/invitations"),
          await $api.POST("/api/v1/invitations", { body: { email: "user@example.test" } }),
          await $api.DELETE("/api/v1/invitations/{id}", { params: { path: { id } } }),
        ];
        return answers.map(({ error, response }) => [response.status, error?.errorCode]);
      });
      expect(refusals).toEqual([
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
      ]);
    });
  });
}

test("keeps the token out of the address, the history, storage and request addresses", async ({
  page,
  request,
}) => {
  const link = await issueInvitationLink(request, uniqueEmail());
  const token = new URL(link).hash.replace("#token=", "");
  const sent: string[] = [];
  page.on("request", (made) => sent.push(made.url(), made.headers()["referer"] ?? ""));

  await page.goto("/login");
  await page.goto(link);
  await expect(page.getByRole("heading", { name: "Accept your invitation" })).toBeVisible();
  await expect(page).toHaveURL("/accept-invitation");
  const kept = await page.evaluate(() =>
    JSON.stringify([history.state, { ...localStorage }, { ...sessionStorage }, document.cookie]),
  );
  expect(kept).not.toContain(token);

  await submitAcceptance(page);
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  // Playwright reports the address given to page.goto with its fragment, which no browser sends.
  const addresses = sent.map((address) => address.replace(/#.*/, ""));
  expect(addresses.filter((address) => address.includes(token))).toEqual([]);

  await page.goBack();
  await expect(page).toHaveURL("/");
});

test("asks for the link again after a reload", async ({ page, request }) => {
  await page.goto(await issueInvitationLink(request, uniqueEmail()));
  await expect(page.getByLabel("Password")).toBeVisible();

  await page.reload();

  await expect(
    page.getByRole("heading", { name: "Open your invitation link again" }),
  ).toBeVisible();
  await expect(page.getByLabel("Password")).toBeHidden();
});

test("leaves the link selected where the browser offers no clipboard", async ({ page }) => {
  // As on plain HTTP under any name but localhost.
  await page.addInitScript(() => {
    Object.defineProperty(Navigator.prototype, "clipboard", { value: undefined });
  });
  await openInvitations(page);
  const link = await issueOnPage(page, uniqueEmail());

  await page.getByRole("button", { name: "Copy link" }).click();

  await expect(page.getByText("The browser did not copy the link.")).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Invitation link" })).toBeFocused();
  expect(await page.evaluate(() => getSelection()?.toString())).toBe(link);
});

test("invites no address that is invalid or has an account", async ({ page, request }) => {
  const account = await createUser(request, ["user"]);
  await openInvitations(page);
  const email = page.getByLabel("Email");

  await email.fill("grace");
  await page.getByRole("button", { name: "Create invitation" }).click();
  await expect(email).toHaveAccessibleDescription(
    "Enter a valid email address, such as name@example.com.",
  );
  await expect(email).toBeFocused();

  await email.fill(account.email);
  await page.getByRole("button", { name: "Create invitation" }).click();
  await expect(email).toHaveAccessibleDescription("This address already has an account.");
  await expect(page.getByRole("textbox", { name: "Invitation link" })).toBeHidden();
});

test("says when an invitation was used before it could be revoked", async ({ page, request }) => {
  const email = uniqueEmail();
  await openInvitations(page);
  const link = await issueOnPage(page, email);
  const invitation = invitationsFor(page, email);
  await invitation.getByRole("button", { name: "Revoke" }).click();

  const token = new URL(link).hash.replace("#token=", "");
  const data = { token, name: "Grace Hopper", password: PASSWORD };
  expect((await request.post(ACCEPT_URL, { data })).status()).toBe(201);
  await invitation.getByRole("group").getByRole("button", { name: "Revoke" }).click();

  await expect(invitation).toContainText("Accepted");
  await expect(invitation).toContainText("This invitation was no longer open.");
});

test("reaches older invitations and returns to a new one", async ({ page, request }) => {
  const [oldest, ...newer] = Array.from({ length: 21 }, uniqueEmail);
  await issueInvitations(request, [oldest ?? "", ...newer]);
  await openInvitations(page);
  await expect(invitationsFor(page, newer.at(-1) ?? "")).toBeVisible();
  await expect(invitationsFor(page, oldest ?? "")).toBeHidden();

  await page.getByRole("button", { name: "Next" }).click();
  await expect(invitationsFor(page, oldest ?? "")).toBeVisible();

  // A new invitation shows at once, although it is on another page.
  const latest = uniqueEmail();
  await issueOnPage(page, latest);
  await expect(invitationsFor(page, latest)).toBeVisible();
});

test("corrects a rejected password and keeps the link usable", async ({ page, request }) => {
  const email = uniqueEmail();
  await page.goto(await issueInvitationLink(request, email));
  await page.getByLabel("Name").fill("Grace Hopper");
  await page.getByLabel("Password").fill("short");
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByLabel("Password")).toHaveAccessibleDescription(
    "Choose a password of 8 to 128 characters.",
  );

  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Create account" }).click();

  await expectDashboardOf(page, { name: "Grace Hopper", email, password: PASSWORD });
});

test("explains that the address got an account meanwhile", async ({ page, request }) => {
  const email = uniqueEmail();
  const link = await issueInvitationLink(request, email);
  // Changing the address of an existing user leaves the invitation for the new one open.
  const account = await createUser(request, ["user"]);
  const session = await request.post(`${apiUrl}/api/v1/auth/login`, { data: administrator });
  const headers = { Authorization: `Bearer ${(await session.json()).accessToken}` };
  const search = await request.get(`${apiUrl}/api/v1/users`, {
    headers,
    params: { search: account.email },
  });
  const id: string = (await search.json()).items[0].id;
  const change = await request.patch(`${apiUrl}/api/v1/users/${id}`, { headers, data: { email } });
  expect(change.status()).toBe(200);

  await page.goto(link);
  await submitAcceptance(page);

  await expect(
    page.getByRole("heading", { name: "This address already has an account" }),
  ).toBeFocused();
  await page.getByRole("link", { name: "Go to sign in" }).click();
  await expect(page).toHaveURL("/login");
});

test("continues at sign-in when only the sign-in fails", async ({ page, request }) => {
  const email = uniqueEmail();
  await page.goto(await issueInvitationLink(request, email));
  await page.route("**/api/v1/auth/login", (route) => route.abort());
  await submitAcceptance(page);

  await expect(page).toHaveURL("/login");
  await expect(page.getByRole("main").getByRole("status")).toHaveText(
    "Your account is ready. Sign in with the email address that was invited and the password you just chose.",
  );

  await page.unroute("**/api/v1/auth/login");
  await submitSignInForm(page, { email, password: PASSWORD });
  await expectDashboardOf(page, { name: "Grace Hopper", email, password: PASSWORD });
});

test("ends an open session only when the visitor says so", async ({ page, request }) => {
  const staff = await createUser(request, ["user"]);
  const email = uniqueEmail();
  const link = await issueInvitationLink(request, email);
  await signIn(page, staff);

  await page.goto(link);
  await expect(page.getByRole("heading", { name: "You are already signed in" })).toBeVisible();
  await expect(page.getByLabel("Password")).toBeHidden();
  await page.getByRole("link", { name: "Stay signed in" }).click();
  await expectDashboardOf(page, staff);

  await page.goto(link);
  await page.getByRole("button", { name: "Sign out and continue" }).click();
  await submitAcceptance(page);
  await expectDashboardOf(page, { name: "Grace Hopper", email, password: PASSWORD });
});

test("keeps a session that another tab opened during the acceptance", async ({
  page,
  context,
  request,
}) => {
  const staff = await createUser(request, ["user"]);
  await page.goto(await issueInvitationLink(request, uniqueEmail()));
  const { answered, release } = await holdAnswer(page, ACCEPT_URL);
  await submitAcceptance(page);
  await answered;
  const otherTab = await context.newPage();
  await signIn(otherTab, staff);
  release();

  await expect(page.getByRole("heading", { name: "Your account is created" })).toBeVisible();
  const profile = page.waitForResponse(PROFILE_URL);
  await page.getByRole("link", { name: "Go to the dashboard" }).click();
  expect((await profile).status()).toBe(200);
  await expectDashboardOf(page, staff);
});
