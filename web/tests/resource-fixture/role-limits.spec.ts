import { expect, test } from "@playwright/test";

import { createUser } from "../support/accounts";
import { submitSignInForm } from "../support/signIn";
import {
  addMemberWith,
  createRole,
  permissionBox,
  readRole,
  readRoles,
  ROLE_LANGUAGES,
  roleRow,
  saveRole,
} from "../support/workspaceRoles";
import { createWorkspace } from "../support/workspaces";

// The API of these specs offers every permission, which the product does not do yet.
for (const text of ROLE_LANGUAGES) {
  const { permissions } = text;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("saves conditions, fields and a whole group, then removes one limit", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await createRole(request, workspace, owner, "Developer");
      await page.goto(`/${workspace.slug}/roles/${role.id}`);
      await submitSignInForm(page, owner, text);
      const items = page.getByRole("group", { name: permissions.viewWorkItems });
      const fields = page.getByRole("group", { name: permissions.viewFields });
      const addAnother = `${text.addAnother}: ${permissions.viewWorkItems}`;

      await permissionBox(page, permissions.viewWorkItems).check();
      await items.getByLabel(text.appliesTo).selectOption(text.createdByMe);
      await page.getByRole("button", { name: addAnother }).click();
      await items.nth(1).getByLabel(text.appliesTo).selectOption(text.assignedToMe);
      await permissionBox(page, permissions.viewFields).check();
      await fields.getByLabel(text.fields, { exact: true }).selectOption(text.oneField);
      await fields.getByLabel(text.fieldKey).fill("priority");
      await page.getByRole("button", { name: `${text.selectAll}: ${text.pages}` }).click();
      await saveRole(page, text);

      await page.reload();
      await expect(items).toHaveCount(2);
      await expect(items.getByLabel(text.appliesTo).first()).toHaveValue(/ME$/);
      await expect(fields.getByLabel(text.fieldKey)).toHaveValue("priority");
      await expect(permissionBox(page, permissions.createPages)).toBeChecked();
      const { grants } = await readRole(request, workspace, owner, "Developer");
      expect(grants).toHaveLength(10);
      expect(grants).toEqual(
        expect.arrayContaining([
          { permission: "work_item.view", condition: "CREATED_BY_ME", target: "" },
          { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
          { permission: "work_item.view_field", condition: "ALL", target: "priority" },
          { permission: "page.view", condition: "ALL", target: "" },
          { permission: "page.create", condition: "ALL", target: "" },
          { permission: "page.comment", condition: "ALL", target: "" },
          { permission: "page.edit", condition: "ALL", target: "" },
          { permission: "page.share", condition: "ALL", target: "" },
          { permission: "page.publish", condition: "ALL", target: "" },
          { permission: "page.delete", condition: "ALL", target: "" },
        ]),
      );

      await items
        .filter({ has: page.locator("option:checked", { hasText: text.assignedToMe }) })
        .getByRole("button")
        .click();
      await saveRole(page, text);
      const { grants: remaining } = await readRole(request, workspace, owner, "Developer");
      expect(remaining).toHaveLength(9);
      expect(remaining.filter(({ permission }) => permission === "work_item.view")).toEqual([
        { permission: "work_item.view", condition: "CREATED_BY_ME", target: "" },
      ]);
    });

    test("refuses a copy and a bulk selection beyond the condition of the user", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, manager, [
        "workspace.manage_roles",
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
      ]);
      await createRole(request, workspace, owner, "Viewer", ["work_item.view"]);
      const own = await createRole(request, workspace, owner, "Assignee", [
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
      ]);
      const before = await readRoles(request, workspace, owner);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, manager, text);

      const viewer = roleRow(page, "Viewer", text);
      await viewer.getByRole("button", { name: text.duplicate }).click();
      await page.getByLabel(text.copyName).fill("Second Viewer");
      await page.getByRole("button", { name: text.createCopy }).click();
      await expect(page.getByRole("alert")).toHaveText(text.delegationExceeded);

      await page.goto(`/${workspace.slug}/roles/${own.id}`);
      await page
        .getByRole("button", { name: `${text.selectAll}: ${text.workItems}`, exact: true })
        .click();
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByRole("alert")).toHaveText(text.delegationExceeded);
      expect(await readRoles(request, workspace, owner)).toEqual(before);

      // A copy within the same condition is allowed.
      await page.goto(`/${workspace.slug}/roles`);
      await roleRow(page, "Assignee", text).getByRole("button", { name: text.duplicate }).click();
      await page.getByLabel(text.copyName).fill("Second Assignee");
      await page.getByRole("button", { name: text.createCopy }).click();
      await expect(page.getByRole("heading", { name: "Second Assignee", level: 1 })).toBeVisible();
    });
  });
}
