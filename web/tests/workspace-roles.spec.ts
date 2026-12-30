import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { confirmAction } from "./support/accessManagement";
import { asUser, createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu } from "./support/dashboards";
import { apiUrl } from "./support/environment";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  addMemberWith,
  assignRoles,
  changeRole,
  createRole,
  openRole,
  permissionBox,
  readPermissions,
  readRole,
  readRoles,
  refuseUnavailable,
  ROLE_LANGUAGES,
  roleRow,
  saveRole,
  withholdPages,
} from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

for (const text of ROLE_LANGUAGES) {
  const { permissions } = text;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("customizes a copy of a preset and leaves the other workspace alone", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const borealis = await createWorkspace(request, owner, "Borealis");
      await createRole(request, borealis, owner, "Developer", ["membership.remove"]);
      const before = await readRoles(request, borealis, owner);
      await page.goto(`/${atlas.slug}/roles`);
      await submitSignInForm(page, owner, text);

      const member = roleRow(page, "Member", text);
      await expect(member).toContainText(text.presets.member);
      await member.getByRole("button", { name: text.duplicate }).click();
      const copyName = page.getByLabel(text.copyName);
      await expect(copyName).toBeFocused();
      await expect(copyName).toHaveValue(text.copySuggestion);
      await copyName.fill("Admin");
      await page.getByRole("button", { name: text.createCopy }).click();
      await expect(copyName).toHaveAccessibleDescription(text.nameTaken);
      await copyName.fill("Developer");
      await page.getByRole("button", { name: text.createCopy }).click();

      await expect(page.getByRole("heading", { name: "Developer", level: 1 })).toBeVisible();
      await expect(page.getByText(text.presets.member)).toHaveCount(0);
      await expect(permissionBox(page, permissions.viewFolders)).toBeChecked();
      await permissionBox(page, permissions.createPages).uncheck();
      await permissionBox(page, permissions.invite).check();
      await expect(page.getByText(text.unsaved)).toBeVisible();
      await saveRole(page, text);

      expect(await readPermissions(request, atlas, owner, "Developer")).toEqual([
        "approval.request",
        "attachment.create",
        "comment.create",
        "folder.create",
        "folder.update",
        "folder.view",
        "intake.submit",
        "list.create",
        "list.update",
        "membership.invite",
        "page.comment",
        "page.edit",
        "page.view",
        "time_entry.create",
        "work_item.archive",
        "work_item.create",
        "work_item.edit_field",
        "work_item.edit_relationships",
        "work_item.edit_sub_items",
        "work_item.view",
        "work_item.view_field",
      ]);
      expect(await readPermissions(request, atlas, owner, "Member")).toContain("page.create");
      expect(await readRoles(request, borealis, owner)).toEqual(before);
      await page.goto(`/${borealis.slug}/roles`);
      await openRole(page, "Developer", text);
      await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(1);
      await expect(permissionBox(page, permissions.remove)).toBeChecked();
    });

    test("renames the Owner preset without changing the owner", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, owner, text);
      await openRole(page, "Owner", text);
      await expect(page.getByText(text.ownership)).toBeVisible();

      await page.getByLabel(text.name, { exact: true }).fill("Captain");
      await saveRole(page, text);
      await expect(page.getByRole("heading", { name: "Captain", level: 1 })).toBeVisible();
      await page
        .getByRole("navigation", { name: /Breadcrumbs|Jejak halaman/ })
        .getByRole("link", { name: text.roles })
        .click();
      await expect(roleRow(page, "Captain", text)).toContainText(text.presets.owner);
      await expect(roleRow(page, "Owner", text)).toHaveCount(0);

      await page.goto(`/${workspace.slug}/members`);
      await expect(
        page.getByRole("main").getByRole("listitem").filter({ hasText: owner.email }),
      ).toContainText(text.owner);
      const ownerId = await asUser(request, owner, async (headers) => {
        const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
        const current: components["schemas"]["v1WorkspaceView"] = await (
          await request.get(url, { headers })
        ).json();
        return current.ownerId;
      });
      expect(ownerId).toBe(workspace.ownerId);
    });

    test("selects one permission, a whole group and all search results", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, owner, text);
      await page.getByLabel(text.name, { exact: true }).fill("Coordinator");
      await page.getByRole("button", { name: text.create, exact: true }).click();
      await expect(page.getByRole("heading", { name: "Coordinator", level: 1 })).toBeVisible();
      await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(0);

      await permissionBox(page, permissions.update).check();
      await saveRole(page, text);
      expect(await readPermissions(request, workspace, owner, "Coordinator")).toEqual([
        "workspace.update",
      ]);

      await page.getByLabel(text.search).fill(text.searchForMembers);
      await expect(page.getByText(text.threeResults, { exact: true })).toBeVisible();
      await expect(page.getByRole("checkbox")).toHaveCount(3);
      await page.getByRole("button", { name: text.selectResults }).click();
      await page.getByLabel(text.search).fill("");
      await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(4);
      await saveRole(page, text);
      expect(await readPermissions(request, workspace, owner, "Coordinator")).toEqual([
        "membership.assign_roles",
        "membership.invite",
        "membership.remove",
        "workspace.update",
      ]);

      await page.getByLabel(text.search).fill(text.searchForMembers);
      await page.getByRole("button", { name: text.clearResults }).click();
      await page.getByLabel(text.search).fill("");
      await page
        .getByRole("button", { name: `${text.selectAll}: ${text.groups[0]}`, exact: true })
        .click();
      await saveRole(page, text);
      expect(await readPermissions(request, workspace, owner, "Coordinator")).toEqual([
        "workspace.manage_roles",
        "workspace.update",
      ]);
    });

    test("names every permission and offers only those that are available", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await createRole(request, workspace, owner, "Developer");
      await withholdPages(page);
      const catalogAnswer = page.waitForResponse(`**/workspaces/${workspace.id}/permissions`);
      await page.goto(`/${workspace.slug}/roles/${role.id}`);
      await submitSignInForm(page, owner, text);
      const catalog: components["schemas"]["v1WorkspacePermissionView"][] = await (
        await catalogAnswer
      ).json();

      await expect(page.getByRole("checkbox")).toHaveCount(53);
      await expect(page.getByRole("main").getByRole("heading", { level: 3 })).toHaveText([
        ...text.groups,
      ]);
      const shown = await page.getByRole("main").innerText();
      expect(catalog.map(({ name }) => name).filter((name) => shown.includes(name))).toEqual([]);

      const createPages = permissionBox(page, permissions.createPages);
      await expect(createPages).toBeDisabled();
      await expect(createPages).toHaveAccessibleDescription(text.unavailable);
      await expect(
        page.getByRole("button", { name: `${text.selectAll}: ${text.pages}`, exact: true }),
      ).toBeDisabled();

      // Every group and permission has this letter, in both languages.
      await page.getByLabel(text.search).fill("e");
      await expect(page.getByRole("checkbox")).toHaveCount(53);
      await page.getByRole("button", { name: text.selectResults }).click();
      await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(46);
      await expect(createPages).not.toBeChecked();
    });

    test("removes a permission that is not available yet, but never adds it", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await withholdPages(page);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, owner, text);
      await openRole(page, "Guest", text);
      const viewPages = permissionBox(page, permissions.viewPages);

      await viewPages.uncheck();
      await expect(viewPages).toBeEnabled();
      await saveRole(page, text);
      expect(await readPermissions(request, workspace, owner, "Guest")).toEqual([
        "comment.create",
        "folder.view",
        "page.comment",
        "work_item.view",
        "work_item.view_field",
      ]);
      await expect(viewPages).toBeDisabled();
    });

    test("limits a permission by condition and field, and keeps the edit when it is refused", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await createRole(request, workspace, owner, "Developer");
      await refuseUnavailable(page);
      await page.goto(`/${workspace.slug}/roles/${role.id}`);
      await submitSignInForm(page, owner, text);

      await permissionBox(page, permissions.viewWorkItems).check();
      const viewing = page.getByRole("group", { name: permissions.viewWorkItems });
      await viewing.getByLabel(text.appliesTo).selectOption(text.createdByMe);
      await page
        .getByRole("button", { name: `${text.addAnother}: ${permissions.viewWorkItems}` })
        .click();
      await expect(viewing.nth(1).getByLabel(text.appliesTo)).toHaveValue("ASSIGNED_TO_ME");
      await permissionBox(page, permissions.viewFields).check();
      const fields = page.getByRole("group", { name: permissions.viewFields });
      await fields.getByLabel(text.fields, { exact: true }).selectOption(text.oneField);
      await fields.getByLabel(text.fieldKey).fill("priority");
      await fields.getByLabel(text.appliesTo).selectOption(text.assignedToMe);
      await permissionBox(page, permissions.viewPages).check();
      const change = page.waitForRequest((sent) => sent.method() === "PATCH");
      await page.getByRole("button", { name: text.save }).click();

      expect((await change).postDataJSON()).toEqual({
        updatedAt: role.updatedAt,
        grants: [
          { permission: "work_item.view", condition: "CREATED_BY_ME", target: "" },
          { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
          { permission: "work_item.view_field", condition: "ASSIGNED_TO_ME", target: "priority" },
          { permission: "page.view", condition: "ALL", target: "" },
        ],
      });
      await expect(page.getByRole("alert")).toHaveText(text.unavailableAdded);
      await expect(fields.getByLabel(text.fieldKey)).toHaveValue("priority");
      expect(await readRole(request, workspace, owner, "Developer")).toEqual(role);
    });

    test("refuses an edit and a copy beyond the rights of the user", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, manager, ["workspace.manage_roles"]);
      await createRole(request, workspace, owner, "Developer");
      const before = await readRoles(request, workspace, owner);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, manager, text);

      const preset = roleRow(page, "Admin", text);
      await preset.getByRole("button", { name: text.duplicate }).click();
      await page.getByLabel(text.copyName).fill("Second Admin");
      await page.getByRole("button", { name: text.createCopy }).click();
      await expect(page.getByRole("alert")).toHaveText(text.delegationExceeded);

      await openRole(page, "Developer", text);
      await permissionBox(page, permissions.invite).check();
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByRole("alert")).toHaveText(text.delegationExceeded);
      await expect(permissionBox(page, permissions.invite)).toBeChecked();
      expect(await readRoles(request, workspace, owner)).toEqual(before);
    });

    test("keeps an edit on top of a change from another tab", async ({
      page,
      request,
      context,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await createRole(request, workspace, owner, "Developer", ["workspace.update"]);
      await page.goto(`/${workspace.slug}/roles/${role.id}`);
      await submitSignInForm(page, owner, text);
      const name = page.getByLabel(text.name, { exact: true });
      await name.fill("Engineer");
      await permissionBox(page, permissions.invite).check();
      const otherTab = await context.newPage();
      await otherTab.goto(`/${workspace.slug}/roles/${role.id}`);
      await otherTab.getByLabel(text.name, { exact: true }).fill("Coder");
      await permissionBox(otherTab, permissions.update).uncheck();
      await permissionBox(otherTab, permissions.remove).check();
      await saveRole(otherTab, text);

      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByRole("alert")).toHaveText(text.changedMeanwhile);
      await expect(name).toHaveValue("Engineer");
      await expect(name).toHaveAccessibleDescription(text.storedNow("Coder"));
      await expect(permissionBox(page, permissions.invite)).toBeChecked();
      await expect(permissionBox(page, permissions.remove)).toBeChecked();
      await expect(permissionBox(page, permissions.update)).not.toBeChecked();
      expect(await readPermissions(request, workspace, owner, "Coder")).toEqual([
        "membership.remove",
      ]);

      await saveRole(page, text);
      await expect(page.getByRole("alert")).toHaveCount(0);
      expect(await readPermissions(request, workspace, owner, "Engineer")).toEqual([
        "membership.invite",
        "membership.remove",
      ]);

      await otherTab.getByLabel(text.name, { exact: true }).fill("Tester");
      await otherTab.getByRole("button", { name: text.save }).click();
      await expect(otherTab.getByRole("alert")).toHaveText(text.changedMeanwhile);
      await otherTab.getByRole("button", { name: text.discard }).click();
      await expect(otherTab.getByLabel(text.name, { exact: true })).toHaveValue("Engineer");
      await expect(otherTab.getByRole("alert")).toHaveCount(0);
    });

    test("asks before the user leaves an edit behind", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await createRole(request, workspace, owner, "Developer");
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, owner, text);
      const question = page.getByRole("dialog", { name: text.leaveQuestion });
      const toList = page
        .getByRole("navigation", { name: /^(Breadcrumbs|Jejak halaman)$/ })
        .getByRole("link", { name: text.roles });
      const invite = permissionBox(page, permissions.invite);

      // Nothing is edited, and then the edit is saved.
      await openRole(page, "Developer", text);
      await toList.click();
      await openRole(page, "Developer", text);
      await invite.check();
      await saveRole(page, text);
      await toList.click();
      await openRole(page, "Developer", text);

      await invite.uncheck();
      await toList.click();
      await question.getByRole("button", { name: text.stay }).click();
      await expect(question).toHaveCount(0);
      await expect(invite).not.toBeChecked();
      await page.goBack();
      await expect(question).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(question).toHaveCount(0);
      await expect(page).toHaveURL(`/${workspace.slug}/roles/${role.id}`);
      await expect(invite).not.toBeChecked();

      await toList.click();
      await question.getByRole("button", { name: text.leave }).click();
      await expect(roleRow(page, "Developer", text)).toBeVisible();
      await expect(page.getByRole("main")).toBeFocused();
      await expect(page).toHaveURL(`/${workspace.slug}/roles`);
      expect(await readPermissions(request, workspace, owner, "Developer")).toEqual([
        "membership.invite",
      ]);
    });

    test("deletes a role that nobody holds, and explains why another one stays", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createRole(request, workspace, owner, "Developer");
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, owner, text);

      const used = roleRow(page, "Owner", text);
      await confirmAction(used, text.remove);
      await expect(used.getByRole("alert")).toHaveText(text.inUse);
      await confirmAction(roleRow(page, "Developer", text), text.remove);
      await expect(page.getByText(text.removed("Developer"))).toBeFocused();
      await expect(roleRow(page, "Developer", text)).toHaveCount(0);
      const names = (await readRoles(request, workspace, owner)).map(({ name }) => name);
      expect(names).toEqual(["Admin", "Guest", "Member", "Owner"]);
    });

    test("shows a role without controls to those who may only read it", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const inviter = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const held = await addMemberWith(request, workspace, owner, inviter, ["membership.invite"]);
      await page.goto(`/${workspace.slug}/roles`);
      await submitSignInForm(page, inviter, text);

      await expect(page.getByRole("main").getByRole("listitem")).toHaveCount(5);
      await expect(page.getByRole("main").getByRole("button")).toHaveCount(0);
      await openRole(page, held.name, text);
      await expect(page.getByText(text.readOnly)).toBeVisible();
      await expect(page.getByRole("main").getByRole("listitem")).toHaveText([permissions.invite]);
      await expect(page.getByRole("main").getByRole("button")).toHaveCount(0);
      await expect(page.getByRole("main").getByRole("textbox")).toHaveCount(0);
    });
  });
}

const [ENGLISH] = ROLE_LANGUAGES;

test("lets an owner without roles recover the roles", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await assignRoles(request, workspace, owner, owner, []);
  await page.goto(`/${workspace.slug}/roles`);
  await submitSignInForm(page, owner);

  await openRole(page, "Guest", ENGLISH);
  await permissionBox(page, "Invite people").check();
  await saveRole(page, ENGLISH);
  expect(await readPermissions(request, workspace, owner, "Guest")).toContain("membership.invite");
});

test("takes the form from a manager who may no longer manage roles", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const manager = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const held = await addMemberWith(request, workspace, owner, manager, [
    "workspace.manage_roles",
    "membership.invite",
  ]);
  await page.goto(`/${workspace.slug}/roles/${held.id}`);
  await submitSignInForm(page, manager);
  await page.getByLabel("Name", { exact: true }).fill("Boss");
  await changeRole(request, workspace, owner, held.name, { permissions: ["membership.invite"] });

  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("alert")).toHaveText(
    "Nothing was changed. You no longer have the permission for this.",
  );
  await expect(page.getByText(ENGLISH.readOnly)).toBeVisible();
  await expect(page.getByRole("button", { name: "Save changes" })).toHaveCount(0);
});

test("drops the controls of a user who takes a permission from their own role", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await page.goto(`/${workspace.slug}/roles`);
  await submitSignInForm(page, owner);
  const settings = page.getByRole("link", { name: "Settings", exact: true });
  await expect(settings).toBeVisible();

  await openRole(page, "Owner", ENGLISH);
  // Each of the two opens a page of the settings.
  await permissionBox(page, "Change the name and address").uncheck();
  await permissionBox(page, "Manage intake forms").uncheck();
  await saveRole(page, ENGLISH);
  await expect(settings).toHaveCount(0);
});

test("shows the current role to a user who returns to the tab, and one that is gone", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  await page.goto(`/${workspace.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("heading", { name: "Developer", level: 1 })).toBeVisible();

  await leaveTab(page);
  await changeRole(request, workspace, owner, "Developer", { permissions: ["membership.invite"] });
  await returnToTab(page);
  await expect(permissionBox(page, "Invite people")).toBeChecked();

  await page.goto(`/${workspace.slug}/roles/${workspace.id}`);
  await expect(page.getByRole("heading", { name: ENGLISH.missing })).toBeVisible();
  await page.goto(`/${workspace.slug}/roles/no-such-role`);
  await expect(page.getByRole("heading", { name: ENGLISH.missing })).toBeVisible();
  await page.getByRole("main").getByRole("link", { name: "Go to the roles" }).click();
  await expect(roleRow(page, "Developer", ENGLISH)).toBeVisible();
});

test("asks before a tab with an unsaved edit closes", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  await page.goto(`/${workspace.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner);
  await permissionBox(page, "Invite people").click();

  const asked = page.waitForEvent("dialog");
  await page.close({ runBeforeUnload: true });
  const question = await asked;
  expect(question.type()).toBe("beforeunload");
  await question.dismiss();
  await expect(permissionBox(page, "Invite people")).toBeChecked();

  await page.getByRole("button", { name: ENGLISH.discard }).click();
  const closed = page.waitForEvent("close");
  await page.close({ runBeforeUnload: true });
  await closed;
});

test("signs out a user with an unsaved edit without asking", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  await page.goto(`/${workspace.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner);
  await permissionBox(page, "Invite people").click();

  await openUserMenu(page);
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
});

test("drops an unsaved edit without asking when somebody else signs in", async ({
  page,
  request,
  context,
}) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  const otherTab = await context.newPage();
  await otherTab.goto("/login");
  await page.goto(`/${workspace.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner);
  await permissionBox(page, "Invite people").click();
  const questions: string[] = [];
  page.on("dialog", async (dialog) => {
    questions.push(dialog.type());
    await dialog.accept();
  });

  await submitSignInForm(otherTab, successor);
  await expect(
    page.getByRole("heading", { name: "This workspace is not available" }),
  ).toBeVisible();
  expect(questions).toEqual([]);
});

test("never turns an empty field key into a grant for every field", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  await page.goto(`/${workspace.slug}/roles/${role.id}`);
  await submitSignInForm(page, owner);

  await permissionBox(page, "View fields").check();
  const fields = page.getByRole("group", { name: "View fields" });
  await fields.getByLabel("Fields", { exact: true }).selectOption("One field");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("alert")).toHaveText(
    "Nothing was saved. Check the fields and transitions that you limited a permission to. A transition may have been deleted in the meantime.",
  );
  expect(await readRole(request, workspace, owner, "Developer")).toEqual(role);

  await fields.getByLabel("Field key").fill("due date");
  await expect(fields.getByLabel("Field key")).toHaveAccessibleDescription(
    "Use up to 64 letters, digits, dashes and underscores.",
  );
});

test("works with the keyboard alone", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await createRole(request, workspace, owner, "Developer");
  await page.goto(`/${workspace.slug}/roles`);
  await submitSignInForm(page, owner);
  const duplicate = roleRow(page, "Developer", ENGLISH).getByRole("button", { name: "Duplicate" });
  await duplicate.press("Enter");
  await expect(page.getByLabel(ENGLISH.copyName)).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(duplicate).toBeFocused();
  await roleRow(page, "Developer", ENGLISH).getByRole("link").press("Enter");

  await page.getByLabel(ENGLISH.search).focus();
  await page.keyboard.type("member");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: ENGLISH.selectResults })).toBeFocused();
  await page.keyboard.press("Enter");
  await permissionBox(page, "Remove members").focus();
  await page.keyboard.press("Space");
  await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(2);
  expect(await readPermissions(request, workspace, owner, "Developer")).toEqual([]);
  await page.getByRole("button", { name: ENGLISH.save }).press("Enter");
  await expect(page.getByText(ENGLISH.saved)).toBeVisible();
  expect(await readPermissions(request, workspace, owner, "Developer")).toEqual([
    "membership.assign_roles",
    "membership.invite",
  ]);
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and stays readable in the ${theme} theme`, async ({ page, request }) => {
    await page.setViewportSize(PHONE);
    await page.emulateMedia({ colorScheme: theme });
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const role = await createRole(request, workspace, owner, "D".repeat(100));
    await page.goto(`/${workspace.slug}/roles`);
    await submitSignInForm(page, owner);
    await roleRow(page, role.name, ENGLISH).getByRole("button", { name: "Duplicate" }).click();
    expect(await overflow(page)).toBe(0);
    expect(await findFaintParts(page)).toEqual([]);

    await page.goto(`/${workspace.slug}/roles/${role.id}`);
    await permissionBox(page, "View fields").check();
    const fields = page.getByRole("group", { name: "View fields" });
    await fields.getByLabel("Fields", { exact: true }).selectOption("One field");
    await page.getByRole("button", { name: "Add another: View fields" }).click();
    await page.getByLabel(ENGLISH.search).fill("fields");
    expect(await overflow(page)).toBe(0);
    expect(await findFaintParts(page)).toEqual([]);
    expect(await smallTargets(page, "main")).toEqual([]);
  });
}

test("makes every target of the pages of a workspace large enough for a finger", async ({
  page,
  request,
}) => {
  await page.setViewportSize(PHONE);
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  await savePreferences(request, owner, { density: "compact", fontSize: "small" });
  const workspace = await createWorkspace(request, owner);
  await addMemberWith(request, workspace, owner, member, ["workspace.update"]);
  await page.goto(`/${workspace.slug}/roles`);
  await submitSignInForm(page, owner);
  await expect(page.locator("html")).toHaveCSS("font-size", "15px");
  const row = roleRow(page, "Guest", ENGLISH);
  await row.getByRole("button", { name: "Delete" }).click();
  await row.getByRole("button", { name: "Duplicate" }).click();
  expect(await smallTargets(page, "main")).toEqual([]);

  await page.goto(`/${workspace.slug}/members`);
  await page.getByRole("button", { name: `Change roles: ${member.email}` }).click();
  await expect(page.getByRole("button", { name: "See the effect" })).toBeVisible();
  expect(await smallTargets(page, "main")).toEqual([]);

  await page.goto(`/${workspace.slug}/settings`);
  await expect(page.getByRole("button", { name: "Save changes" })).toBeVisible();
  expect(await smallTargets(page, "main")).toEqual([]);
});

/** By how many pixels the page is wider than the screen. */
function overflow(page: Page): Promise<number> {
  return page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
}
