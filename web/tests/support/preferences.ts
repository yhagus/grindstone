import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import { openUserMenu } from "./dashboards";
import { apiUrl } from "./environment";
import type { Credentials } from "./environment";

type Preferences = components["schemas"]["v1Preferences"];
type Navigation = components["schemas"]["v1Navigation"];

export const PREFERENCES_URL = `${apiUrl}/api/v1/auth/me/preferences`;

export function navigationUrl(workspaceId: string): string {
  return `${apiUrl}/api/v1/workspaces/${workspaceId}/navigation`;
}

/** Reads what the API holds for the account, as another device would. */
export async function readPreferences(
  request: APIRequestContext,
  account: Credentials,
): Promise<Preferences> {
  return asUser(request, account, async (headers) =>
    (await request.get(PREFERENCES_URL, { headers })).json(),
  );
}

/** Changes preferences of the account from another device. */
export async function savePreferences(
  request: APIRequestContext,
  account: Credentials,
  data: Partial<Preferences>,
): Promise<void> {
  await asUser(request, account, async (headers) => {
    expect((await request.patch(PREFERENCES_URL, { headers, data })).status()).toBe(200);
  });
}

export async function readNavigation(
  request: APIRequestContext,
  account: Credentials,
  workspaceId: string,
): Promise<Navigation> {
  return asUser(request, account, async (headers) =>
    (await request.get(navigationUrl(workspaceId), { headers })).json(),
  );
}

/** Changes the sidebar of the account in the workspace from another device. */
export async function saveNavigation(
  request: APIRequestContext,
  account: Credentials,
  workspaceId: string,
  data: Partial<Navigation>,
): Promise<void> {
  await asUser(request, account, async (headers) => {
    const change = await request.patch(navigationUrl(workspaceId), { headers, data });
    expect(change.status()).toBe(200);
  });
}

/** The background of the page in each theme. */
const BACKGROUNDS = { light: "rgb(255, 255, 255)", dark: "rgb(17, 17, 17)" };

/** Gives every page that `page` opens from now on this theme, as visitors choose it for their device. */
export async function setDeviceTheme(page: Page, theme: "light" | "dark"): Promise<void> {
  await page.addInitScript((chosen) => {
    localStorage.setItem("preferences", JSON.stringify({ theme: chosen }));
  }, theme);
}

/** Expects that the open page has the theme. Without this, a measured contrast can be that of another one. */
export async function expectTheme(page: Page, theme: "light" | "dark"): Promise<void> {
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
  await expect(page.locator("body")).toHaveCSS("background-color", BACKGROUNDS[theme]);
}

/** Opens the preferences from the menu of the signed-in user, in either language. */
export async function openPreferences(page: Page): Promise<Locator> {
  await openUserMenu(page);
  await page.getByRole("button", { name: /^(Preferences|Preferensi)$/ }).click();
  const dialog = page.getByRole("dialog", { name: /^(Preferences|Preferensi)$/ });
  await expect(dialog).toBeVisible();
  return dialog;
}

/** Closes the open dialog and the menu of the user. */
export async function closePreferences(page: Page): Promise<void> {
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.keyboard.press("Escape");
}

export function option(dialog: Locator, group: string, name: string): Locator {
  return dialog.getByRole("radiogroup", { name: group }).getByRole("radio", { name, exact: true });
}

/** Chooses the language in the header, or in the open menu of the user on a phone. */
export async function chooseLanguage(page: Page, name: string): Promise<void> {
  const switcher = page.getByLabel(/^(Language|Bahasa)$/).filter({ visible: true });
  await switcher.selectOption(name);
}

/** How much of the dialog is cut off at its right edge, in pixels. */
export function readHiddenWidth(dialog: Locator): Promise<number> {
  return dialog
    .locator("[data-slot=dialog-body]")
    .evaluate((body) => body.scrollWidth - body.clientWidth);
}
