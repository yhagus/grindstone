import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { SETTINGS_LANGUAGES, settingsOf } from "../support/notificationSettings";
import { submitSignInForm } from "../support/signIn";
import { createWorkspace } from "../support/workspaces";

for (const text of SETTINGS_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("offers only the inbox without email and push", async ({ page, request }) => {
      const ada = await createUser(request, ["user"], "Ada Lovelace");
      const workspace = await createWorkspace(request, ada);
      await page.goto(`/${workspace.slug}/notification-settings`);
      await submitSignInForm(page, ada, text);
      const settings = settingsOf(page, text);
      await expect(settings.main.getByText(text.noneOffered)).toBeVisible();
      await expect(settings.main.getByLabel(text.email)).toHaveCount(0);
      await expect(settings.main.getByLabel(text.push)).toHaveCount(0);
      await expect(settings.main.getByLabel(text.quiet)).toHaveCount(0);

      await settings.event(text.replies).getByLabel(text.inbox).click();
      await settings.save.click();
      await expect(settings.main.getByText(text.saved)).toBeVisible();
      await page.reload();
      await expect(settings.event(text.replies).getByLabel(text.inbox)).not.toBeChecked();
      await expect(settings.event(text.mentions).getByLabel(text.inbox)).toBeChecked();
    });
  });
}
