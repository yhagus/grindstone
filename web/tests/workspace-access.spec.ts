import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { NAVIGATION_LANGUAGES, PHONE } from "./support/navigation";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  ACCESS_LANGUAGES,
  editRoles,
  ENGLISH,
  listedPermissions,
  roleBox,
  rowOfMember,
} from "./support/workspaceAccess";
import {
  addMemberWith,
  assignRoles,
  createRole,
  readHeldRoles,
  withholdPages,
} from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

for (const text of ACCESS_LANGUAGES) {
  const { permissions } = text;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("explains their own access to a member, and no other", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await addMemberWith(request, workspace, owner, member, ["workspace.update"]);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, member, text);
      await page.getByRole("navigation").getByRole("link", { name: text.access }).click();
      await expect(page).toHaveURL(`/${workspace.slug}/access`);

      const access = page.getByRole("region", { name: text.ownAccess });
      await expect(access.getByRole("listitem")).toHaveText([permissions.update]);
      await expect(access).toContainText(text.decidedAtWorkspace);
      await expect(access).toContainText(role.name);
      await expect(access).toContainText(text.everythingElse);
      await expect(page.getByLabel(text.member, { exact: true })).toHaveCount(0);
      await expect(page.getByLabel(text.resource).getByRole("option")).toHaveText([
        text.workspaceResource("Atlas"),
      ]);

      // A reduction applies when the member comes back.
      await leaveTab(page);
      await assignRoles(request, workspace, owner, member, []);
      await returnToTab(page);
      await expect(access).toContainText(text.noRole);
      await expect(access).toContainText(text.permitsNothing);
      await expect(access.getByRole("listitem")).toHaveCount(0);
    });

    test("explains the access of members with two roles and with none", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const both = await createUser(request, ["user"]);
      const none = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const developer = await createRole(request, workspace, owner, "Developer", [
        "workspace.update",
      ]);
      const host = await createRole(request, workspace, owner, "Host", ["membership.invite"]);
      await addMember(request, workspace, owner, both);
      await addMember(request, workspace, owner, none);
      await assignRoles(request, workspace, owner, both, [developer, host]);
      await page.goto(`/${workspace.slug}/access`);
      await submitSignInForm(page, owner, text);
      const own = page.getByRole("region", { name: text.ownAccess });
      await expect(own).toContainText(text.recovery);
      const member = page.getByLabel(text.member, { exact: true });
      await expect(member.getByRole("option")).toHaveCount(3);

      const access = page.getByRole("region", { name: text.accessOf("Grace Hopper") });
      await member.selectOption(`Grace Hopper (${both.email})`);
      await expect(access.getByRole("listitem")).toHaveText([
        permissions.update,
        permissions.invite,
      ]);
      await expect(access).toContainText("Developer, Host");
      await expect(access).not.toContainText(text.recovery);

      await member.selectOption(`Grace Hopper (${none.email})`);
      await expect(access).toContainText(text.noRole);
      await expect(access).toContainText(text.permitsNothing);
      await expect(access.getByRole("listitem")).toHaveCount(0);
    });

    test("names what only the ownership gives", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await assignRoles(request, workspace, owner, owner, []);
      await page.goto(`/${workspace.slug}/access`);
      await submitSignInForm(page, owner, text);

      const access = page.getByRole("region", { name: text.ownAccess });
      await expect(access).toContainText(text.noRole);
      await expect(access).toContainText(text.recovery);
      await expect(access.getByRole("listitem")).toHaveText([
        permissions.manageRoles,
        permissions.assignRoles,
      ]);
    });

    test("keeps the chosen member across a reload and Back", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, member, ["membership.invite"]);
      await page.goto(`/${workspace.slug}/access`);
      await submitSignInForm(page, owner, text);
      const choice = page.getByLabel(text.member, { exact: true });
      const own = page.getByRole("region", { name: text.ownAccess });
      const access = page.getByRole("region", { name: text.accessOf("Grace Hopper") });
      await expect(own).toBeVisible();

      await choice.selectOption(`Grace Hopper (${member.email})`);
      await expect(access.getByRole("listitem")).toHaveText([permissions.invite]);
      await page.reload();
      await expect(access.getByRole("listitem")).toHaveText([permissions.invite]);
      await expect(choice.getByRole("option", { selected: true })).toContainText(member.email);

      await page
        .getByRole("navigation")
        .getByRole("link", { name: text.members, exact: true })
        .click();
      await expect(page).toHaveURL(`/${workspace.slug}/members`);
      await page.goBack();
      await expect(access.getByRole("listitem")).toHaveText([permissions.invite]);

      await choice.selectOption(`Grace Hopper (${owner.email})`);
      await expect(own).toBeVisible();
      await expect(page).toHaveURL(`/${workspace.slug}/access`);
    });

    test("refuses an address that names nobody here or somebody whom the user may not ask about", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      await page.goto(`/${workspace.slug}/access?member=${workspace.id}`);
      await submitSignInForm(page, owner, text);
      await expect(page.getByText(text.notMember)).toBeVisible();
      await expect(page.getByRole("main").getByRole("region")).toHaveCount(0);
      await page.goto(`/${workspace.slug}/access?member=nobody`);
      await expect(page.getByText(text.notMember)).toBeVisible();
      await page
        .getByLabel(text.member, { exact: true })
        .selectOption(`Grace Hopper (${member.email})`);
      await expect(page.getByRole("region", { name: text.accessOf("Grace Hopper") })).toBeVisible();
      await expect(page.getByText(text.notMember)).toHaveCount(0);

      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto(`/${workspace.slug}/access?member=${workspace.ownerId}`);
      await submitSignInForm(elsewhere, member, text);
      await expect(elsewhere.getByText(text.accessNotPermitted)).toBeVisible();
      await expect(elsewhere.getByRole("main").getByRole("region")).toHaveCount(0);
      await elsewhere.context().close();
    });

    test("refuses to show others when the right to see them is gone", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, manager, ["membership.assign_roles"]);
      await page.goto(`/${workspace.slug}/access`);
      await submitSignInForm(page, manager, text);
      const member = page.getByLabel(text.member, { exact: true });
      await expect(member).toBeVisible();
      await assignRoles(request, workspace, owner, manager, []);

      await member.selectOption(`Grace Hopper (${owner.email})`);
      await expect(page.getByRole("alert")).toHaveText(text.permissionLost);
      await expect(member).toHaveCount(0);
      await expect(page.getByText(text.accessNotPermitted)).toBeVisible();
      await page.getByRole("navigation").getByRole("link", { name: text.access }).first().click();
      await expect(page.getByRole("region", { name: text.ownAccess })).toContainText(text.noRole);
    });
  });
}

test("marks what a role gives but the product does not have yet", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await withholdPages(page);
  await page.goto(`/${workspace.slug}/access`);
  await submitSignInForm(page, owner);

  const listed = listedPermissions(page, ENGLISH.ownAccess);
  await expect(listed.filter({ hasText: "Create pages" })).toContainText("Not available yet");
  await expect(listed.filter({ hasText: "Invite people" })).not.toContainText("Not available yet");
});

test("assigns a role with the keyboard alone", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const row = rowOfMember(page, member, ENGLISH);
  const change = row.getByRole("button", { name: ENGLISH.changeRoles });
  await change.press("Enter");
  await expect(row.getByRole("group").first()).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(change).toBeFocused();

  await page.keyboard.press("Enter");
  await expect(roleBox(row, "Admin")).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(roleBox(row, "Admin")).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(roleBox(row, "Guest")).toBeFocused();
  await page.keyboard.press("Space");
  await row.getByRole("button", { name: ENGLISH.seeEffect }).press("Enter");
  await expect(page.getByRole("region", { name: ENGLISH.effect })).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(row.getByRole("button", { name: ENGLISH.save })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByText(ENGLISH.saved(member.email))).toBeFocused();
  expect(await readHeldRoles(request, workspace, owner, member)).toEqual(["Guest"]);
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and stays readable in the ${theme} theme`, async ({ page, request }) => {
    await page.setViewportSize(PHONE);
    await page.emulateMedia({ colorScheme: theme });
    const owner = await createUser(request, ["user"]);
    const member = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const role = await createRole(request, workspace, owner, "D".repeat(100), [
      "membership.invite",
    ]);
    await addMember(request, workspace, owner, member);
    await page.goto(`/${workspace.slug}/members`);
    await submitSignInForm(page, owner);
    const row = await editRoles(page, member, ENGLISH);
    await roleBox(row, role.name).check();
    // Only after a key does the outline of the focus show.
    await row.getByRole("button", { name: ENGLISH.seeEffect }).press("Enter");
    await expect(page.getByRole("region", { name: ENGLISH.effect })).toBeFocused();
    expect(await overflow(page)).toBe(0);
    expect(await findFaintParts(page)).toEqual([]);
    expect(await countSmallTargets(page)).toBe(0);
    await row.getByRole("button", { name: ENGLISH.save }).click();
    await expect(row).toContainText(`Roles: ${role.name}`);

    await page.getByRole("button", { name: NAVIGATION_LANGUAGES[0].menu }).click();
    await page.getByRole("dialog").getByRole("link", { name: ENGLISH.access }).click();
    await expect(page.getByRole("heading", { name: ENGLISH.access, level: 1 })).toBeVisible();
    await page
      .getByLabel(ENGLISH.member, { exact: true })
      .selectOption(`Grace Hopper (${member.email})`);
    await expect(listedPermissions(page, ENGLISH.accessOf("Grace Hopper"))).toHaveText([
      ENGLISH.permissions.invite,
    ]);
    await page.keyboard.press("Tab");
    expect(await overflow(page)).toBe(0);
    expect(await findFaintParts(page)).toEqual([]);
    expect(await countSmallTargets(page)).toBe(0);
  });
}

/** By how many pixels the page is wider than the screen. */
function overflow(page: Page): Promise<number> {
  return page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
}

/** How many controls for roles and access are too low for a finger. */
function countSmallTargets(page: Page): Promise<number> {
  return page
    .getByRole("main")
    .locator("select, [role=checkbox] + label, li form button:not([role=checkbox])")
    .evaluateAll(
      (targets) => targets.filter((target) => target.getBoundingClientRect().height < 44).length,
    );
}
