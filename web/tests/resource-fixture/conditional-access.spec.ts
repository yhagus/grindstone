import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { submitSignInForm } from "../support/signIn";
import { ACCESS_LANGUAGES, listedPermissions } from "../support/workspaceAccess";
import { addMemberWith, ROLE_LANGUAGES } from "../support/workspaceRoles";
import { createWorkspace } from "../support/workspaces";

for (const text of ACCESS_LANGUAGES) {
  const [english, indonesian] = ROLE_LANGUAGES;
  const roleText = text.locale === english.locale ? english : indonesian;
  const { viewWorkItems, viewFields } = roleText.permissions;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("shows the conditions and fields that limit the access", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, member, [
        { permission: "work_item.view", condition: "CREATED_BY_ME", target: "" },
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
        { permission: "work_item.view_field", condition: "ASSIGNED_TO_ME", target: "priority" },
      ]);
      await page.goto(`/${workspace.slug}/access`);
      await submitSignInForm(page, member, text);

      const listed = listedPermissions(page, text.ownAccess);
      const items = listed.filter({ hasText: viewWorkItems });
      await expect(items).toContainText(roleText.createdByMe);
      await expect(items).toContainText(roleText.assignedToMe);
      const fields = listed.filter({ hasText: viewFields });
      await expect(fields).toContainText("priority");
      await expect(fields).toContainText(roleText.assignedToMe);
      await expect(fields).not.toContainText(roleText.createdByMe);
    });
  });
}
