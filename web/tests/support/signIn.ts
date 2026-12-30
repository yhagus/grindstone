import { expect } from "@playwright/test";
import type { Browser, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import type { Credentials } from "./environment";

type Tokens = Pick<components["schemas"]["v1LoginResponse"], "accessToken" | "refreshToken">;

const ENGLISH = { locale: "en-US", password: "Password", signIn: "Sign in" };

/** Fills in and submits the form on the sign-in page, which must be open in the language of `text`. */
export async function submitSignInForm(
  page: Page,
  { email, password }: Credentials,
  text: Pick<typeof ENGLISH, "password" | "signIn"> = ENGLISH,
): Promise<void> {
  await page.getByLabel("Email").fill(email);
  await page.getByLabel(text.password).fill(password);
  await page.getByRole("button", { name: text.signIn }).click();
}

/** Signs in, waits for the dashboard and returns the tokens the API answered with. */
export async function signIn(page: Page, credentials: Credentials): Promise<Tokens> {
  await page.goto("/login");
  const loginResponse = page.waitForResponse(
    (response) => response.url().endsWith("/auth/login") && response.request().method() === "POST",
  );
  await submitSignInForm(page, credentials);
  const tokens: Tokens = await (await loginResponse).json();
  await expect(page.getByRole("heading", { name: "Dashboard" })).toBeVisible();

  return tokens;
}

/** Opens `path` in a browser of its own, signed in as `account` when there is one. */
export async function openAs(
  browser: Browser,
  path: string,
  text = ENGLISH,
  account?: Credentials,
): Promise<Page> {
  const context = await browser.newContext({ locale: text.locale });
  const page = await context.newPage();
  // Loading or closing a page with input would ask first.
  page.on("dialog", (dialog) => void dialog.accept());
  if (account) {
    await page.goto(`/login?redirect=${encodeURIComponent(path)}`);
    await submitSignInForm(page, account, text);
    // The session is there once the page has left the form.
    await page.waitForURL((url) => url.pathname !== "/login");
  } else {
    await page.goto(path);
  }
  return page;
}
