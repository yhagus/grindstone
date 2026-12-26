import { expect } from "@playwright/test";
import type { Page } from "@playwright/test";
import type { Router } from "vue-router";

import type { ApiClient } from "../../app/utils/api";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

declare global {
  interface Window {
    /** Nuxt puts this on the page. */
    useNuxtApp(): { $api: ApiClient; $router: Router };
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
