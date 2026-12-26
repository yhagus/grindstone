import { expect } from "@playwright/test";
import type { Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import type { Credentials } from "./environment";

type Tokens = Pick<components["schemas"]["v1LoginResponse"], "accessToken" | "refreshToken">;

const ENGLISH = { password: "Password", signIn: "Sign in" };

/** Fills in and submits the form on the sign-in page, which must be open in the language of `text`. */
export async function submitSignInForm(
  page: Page,
  { email, password }: Credentials,
  text = ENGLISH,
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
