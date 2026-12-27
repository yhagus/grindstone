import { expect } from "@playwright/test";
import type { BrowserContext, Page } from "@playwright/test";
import type { Router } from "vue-router";

import type { ApiClient } from "../../app/utils/api";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

declare global {
  interface Window {
    /** Nuxt puts this on the page. */
    useNuxtApp(): { $api: ApiClient; $router: Router; payload: { data: Record<string, unknown> } };
  }
}

export const REFRESH_URL = `${apiUrl}/api/v1/auth/refresh`;
export const PROFILE_URL = `${apiUrl}/api/v1/auth/me`;

/** Expects the dashboard of an account that registered itself, which is Staff. */
export async function expectDashboardOf(page: Page, account: Account): Promise<void> {
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Your profile" })).toContainText(account.email);
}

export async function expectSignedOut(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Dashboard" })).toBeHidden();
}

/** Expects the sign-in page now, after a reload and when the dashboard is opened directly. */
export async function expectSignedOutForGood(page: Page): Promise<void> {
  await expectSignedOut(page);
  await page.reload();
  await expectSignedOut(page);
  await page.goto("/");
  await expectSignedOut(page);
}

/**
 * Leaves the dashboard without loading the application again, for a page that anyone may open. No
 * dashboard links to one yet. The "Dashboard" link there leads back.
 */
export async function openPublicPage(page: Page): Promise<void> {
  await page.evaluate(async () => {
    await window.useNuxtApp().$router.push("/forgot-password");
  });
  await expect(page.getByRole("heading", { name: "Forgot your password?" })).toBeVisible();
}

/** Everything that the pages loaded and Nuxt still holds. */
export async function readCache(page: Page): Promise<string> {
  return page.evaluate(() => JSON.stringify(window.useNuxtApp().payload.data));
}

/** Lets the API handle the request but keeps its answer from the page until `release` is called. */
export async function holdAnswer(page: Page, url: string) {
  const answered = Promise.withResolvers<void>();
  const released = Promise.withResolvers<void>();
  await page.route(url, async (route) => {
    const response = await route.fetch();
    answered.resolve();
    await released.promise;
    await route.fulfill({ response });
  });
  return { answered: answered.promise, release: released.resolve };
}

/** Makes every page that opens from now on work as on plain HTTP, where browsers have no Web Locks. */
export async function removeLocks(target: BrowserContext | Page): Promise<void> {
  await target.addInitScript(() => Reflect.deleteProperty(Navigator.prototype, "locks"));
}

/** Keeps the page from hearing what other tabs do, as when the browser tells a tab in the background late. */
export async function silenceOtherTabs(page: Page): Promise<void> {
  await page.addInitScript(() => {
    window.addEventListener("storage", (event) => event.stopImmediatePropagation());
  });
}

/** Makes pages end without a word, as when the browser kills them, so that nothing is saved on the way out. */
export async function endPagesSilently(page: Page): Promise<void> {
  await page.addInitScript(() => {
    for (const name of ["pagehide", "visibilitychange"]) {
      window.addEventListener(name, (event) => event.stopImmediatePropagation(), true);
    }
  });
}

/** Puts the page in the background, as when the user opens another tab. Playwright shows every page. */
export async function leaveTab(page: Page): Promise<void> {
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", { configurable: true, value: "hidden" });
    window.dispatchEvent(new Event("blur"));
    document.dispatchEvent(new Event("visibilitychange"));
  });
}

/** Brings the page back to the user, in the order in which the browser says so. */
export async function returnToTab(page: Page): Promise<void> {
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", { configurable: true, value: "visible" });
    document.dispatchEvent(new Event("visibilitychange"));
    window.dispatchEvent(new Event("focus"));
  });
}
