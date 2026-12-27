import { expect } from "@playwright/test";
import type { APIRequestContext, Page, Request } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { createUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl, webUrl } from "./environment";
import { submitSignInForm } from "./signIn";

export const IDENTITY_URL = `${apiUrl}/api/v1/auth/identity`;
export const USERS_URL = `${apiUrl}/api/v1/users`;

export const ENGLISH = {
  locale: "en-US",
  password: "Password",
  signIn: "Sign in",
  staff: "Staff dashboard",
  administrator: "Administrator dashboard",
  profile: "Your profile",
  choose: "Choose a dashboard",
  switchToStaff: "Switch to Staff",
  workspaceSwitcher: "Workspace switcher",
  workspace: "Workspace:",
  account: "Account:",
  switchToAdministrator: "Switch to Administrator",
  unavailable: "You cannot open that dashboard with this sign-in. Ask an administrator for access.",
  choiceRequired: "Choose a dashboard before you continue.",
  signOut: "Sign out",
  signedOut: "You are signed out.",
  expired: "Your session has ended. Sign in again to continue.",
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
  workspaceSwitcher: "Pemilih ruang kerja",
  workspace: "Ruang kerja:",
  account: "Akun:",
  switchToAdministrator: "Beralih ke Administrator",
  unavailable:
    "Anda tidak dapat membuka dasbor itu dengan sesi masuk ini. Minta akses kepada administrator.",
  choiceRequired: "Pilih dasbor sebelum melanjutkan.",
  signOut: "Keluar",
  signedOut: "Anda sudah keluar.",
  expired: "Sesi Anda sudah berakhir. Masuk lagi untuk melanjutkan.",
};
export const LANGUAGES = [ENGLISH, INDONESIAN];

/** Signs in a new user with both identities and stops at the choice between them. */
export async function signInWithBothIdentities(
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

/** Opens the menu of the signed-in user in the header of a dashboard, in either language. */
export async function openUserMenu(page: Page): Promise<void> {
  await page.getByRole("button", { name: /^(Account|Akun):/, expanded: false }).click();
}

/** Presses the button `name` and returns the access token that the choice of an identity gave. */
export async function selectIdentity(page: Page, name: string): Promise<string> {
  const selection = page.waitForResponse(
    (response) => response.url() === IDENTITY_URL && response.request().method() === "POST",
  );
  await page.getByRole("button", { name }).click();
  const answer: components["schemas"]["v1SelectIdentityResponse"] = await (await selection).json();
  return answer.accessToken;
}

export async function expectStaffDashboard(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: ENGLISH.staff })).toBeVisible();
  await expect(page).toHaveURL("/");
}

export async function expectAdministratorDashboard(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: ENGLISH.administrator })).toBeVisible();
  await expect(page).toHaveURL("/admin");
}

/** Requests the list of users as a page would, and returns the status of the answer. */
export async function listUsers(page: Page): Promise<number> {
  return page.evaluate(async () => {
    const { response } = await window.useNuxtApp().$api.GET("/api/v1/users");
    return response.status;
  });
}

/** Refuses the next request to `url` in place of the API. */
export async function refuseOnce(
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
export function recordRequests(page: Page, method: string, url: string): Request[] {
  const requests: Request[] = [];
  page.on("request", (sent) => {
    if (sent.url() === url && sent.method() === method) requests.push(sent);
  });
  return requests;
}
