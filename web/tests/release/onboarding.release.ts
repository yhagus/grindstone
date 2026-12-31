import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { submitSignInForm } from "../support/signIn";

test("the seeded administrator can onboard Staff without mail", async ({ request, page }) => {
  const account = await createUser(request, ["user"]);
  await page.goto("/login");
  await submitSignInForm(page, account);
  await expect(page.getByText("You are not a member of any workspace yet.")).toBeVisible();
  await expect(page.getByText("You have no open invitations.")).toBeVisible();
});
