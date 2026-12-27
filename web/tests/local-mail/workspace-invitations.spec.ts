import { expect, test } from "@playwright/test";

import { createUser, uniqueEmail } from "../support/accounts";
import { issueInvitationLink } from "../support/invitations";
import { submitSignInForm } from "../support/signIn";
import { acceptOnPage, inviteOnPage, MEMBER_LANGUAGES } from "../support/workspaceMembers";
import { createWorkspace } from "../support/workspaces";

for (const text of MEMBER_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("brings a person without an account into a workspace", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner);
      const email = uniqueEmail();
      await page.goto(`/${slug}/members`);
      await submitSignInForm(page, owner, text);
      await inviteOnPage(page, email, text);

      const colleague = await (await browser.newContext()).newPage();
      await colleague.goto(await issueInvitationLink(request, email));
      await colleague.getByLabel(text.name).fill("Grace Hopper");
      await colleague.getByLabel(text.password).fill("first-password");
      await colleague.getByRole("button", { name: text.createAccount }).click();
      await expect(colleague.getByRole("heading", { name: text.staff })).toBeVisible();
      await acceptOnPage(colleague, "Atlas", text);
      await expect(colleague).toHaveURL(`/${slug}`);
      await colleague.context().close();

      await page.reload();
      const members = page.getByRole("region", { name: text.allMembers });
      await expect(members.getByText(text.twoMembers, { exact: true })).toBeVisible();
      await expect(members.getByRole("listitem").filter({ hasText: email })).toBeVisible();
    });
  });
}
