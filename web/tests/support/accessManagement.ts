import { expect } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import type { Credentials } from "./environment";
import { submitSignInForm } from "./signIn";

/** What the pages under Access Management say in each language. */
export const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    navigation: "Administration",
    administrator: "Administrator dashboard",
    staff: "Staff dashboard",
    users: "Users",
    identities: "Identities",
    administrators: "Administrators",
    sessions: "Sessions",
    searchLabel: "Name or email",
    search: "Search",
    verified: "Email verified",
    unverified: "Email not verified",
    staffEnabled: "Staff: Enabled",
    staffDisabled: "Staff: Disabled",
    administratorEnabled: "Administrator: Enabled",
    administratorDisabled: "Administrator: Disabled",
    disableAdministrator: "Disable Administrator",
    enableAdministrator: "Enable Administrator",
    disableStaff: "Disable Staff",
    enableStaff: "Enable Staff",
    switchToStaff: "Switch to Staff",
    switchToAdministrator: "Switch to Administrator",
    revoke: "Revoke",
    thisSession: "This session",
    passwordProvider: "Email and password",
    forbidden: "You do not have permission for this. Ask an administrator for access.",
    lastAdministrator:
      "This is the last active administrator. Give someone else active Administrator access first.",
    workspaceOwnerProtected:
      "The owner of a workspace has to transfer its ownership to somebody else first.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Administrasi",
    administrator: "Dasbor Administrator",
    staff: "Dasbor Staf",
    users: "Pengguna",
    identities: "Identitas",
    administrators: "Para Administrator",
    sessions: "Sesi",
    searchLabel: "Nama atau email",
    search: "Cari",
    verified: "Email terverifikasi",
    unverified: "Email belum terverifikasi",
    staffEnabled: "Staf: Aktif",
    staffDisabled: "Staf: Nonaktif",
    administratorEnabled: "Administrator: Aktif",
    administratorDisabled: "Administrator: Nonaktif",
    disableAdministrator: "Nonaktifkan Administrator",
    enableAdministrator: "Aktifkan Administrator",
    disableStaff: "Nonaktifkan Staf",
    enableStaff: "Aktifkan Staf",
    switchToStaff: "Beralih ke Staf",
    switchToAdministrator: "Beralih ke Administrator",
    revoke: "Cabut",
    thisSession: "Sesi ini",
    passwordProvider: "Email dan kata sandi",
    forbidden: "Anda tidak memiliki izin untuk ini. Minta akses kepada administrator.",
    lastAdministrator:
      "Ini administrator aktif terakhir. Beri dahulu orang lain akses Administrator yang aktif.",
    workspaceOwnerProtected:
      "Pemilik ruang kerja harus mengalihkan kepemilikannya kepada orang lain terlebih dahulu.",
  },
] as const;

export type Text = (typeof LANGUAGES)[number];
export const [ENGLISH] = LANGUAGES;

/** Signs in a user whose only identity is Administrator. */
export async function signInAsAdministrator(
  page: Page,
  credentials: Credentials,
  text: Text = ENGLISH,
): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, credentials, text);
  await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
}

/** Opens a page of administration through the navigation. */
export async function openPage(page: Page, name: string, text: Text = ENGLISH): Promise<void> {
  await page
    .getByRole("navigation", { name: text.navigation })
    .getByRole("link", { name, exact: true })
    .click();
  await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
}

/** Searches the open list for the user and returns their row. */
export async function findUser(page: Page, email: string, text: Text = ENGLISH): Promise<Locator> {
  await page.getByLabel(text.searchLabel).fill(email);
  await page.getByRole("button", { name: text.search }).click();
  await expect(page.getByRole("main").getByText(/@/)).toHaveText([email]);
  return rowOf(page, email);
}

export function rowOf(page: Page, email: string): Locator {
  return page.getByRole("main").getByRole("listitem").filter({ hasText: email });
}

/** Presses the button of the row that `name` starts with, and confirms in the page. */
export async function confirmAction(row: Locator, name: string): Promise<void> {
  await row.getByRole("button", { name }).click();
  await row.getByRole("group").getByRole("button", { name }).click();
}
