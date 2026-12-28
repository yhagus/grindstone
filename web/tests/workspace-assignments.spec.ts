import { expect, test } from "@playwright/test";

import { asUser, createUser, newAccount } from "./support/accounts";
import { apiUrl } from "./support/environment";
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
  readRole,
} from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

for (const text of ACCESS_LANGUAGES) {
  const { permissions } = text;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("assigns, changes and takes the roles of one member alone", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const colleague = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const developer = await createRole(request, workspace, owner, "Developer");
      await createRole(request, workspace, owner, "QA");
      await addMember(request, workspace, owner, member);
      await addMember(request, workspace, owner, colleague);
      await assignRoles(request, workspace, owner, colleague, [developer]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      const row = rowOfMember(page, member, text);
      const others = rowOfMember(page, colleague, text);
      await expect(row).toContainText(text.noRoles);
      await expect(others).toContainText(text.held("Developer"));

      await editRoles(page, member, text);
      await roleBox(row, "Developer").check();
      await roleBox(row, "QA").check();
      await row.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.saved(member.email))).toBeFocused();
      await expect(row).toContainText(text.held("Developer, QA"));

      await editRoles(page, member, text);
      await roleBox(row, "Developer").uncheck();
      await row.getByRole("button", { name: text.save }).click();
      await expect(row).toContainText(text.held("QA"));
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual(["QA"]);

      await editRoles(page, member, text);
      await roleBox(row, "QA").uncheck();
      await row.getByRole("button", { name: text.save }).click();
      await expect(row).toContainText(text.noRoles);
      await expect(others).toContainText(text.held("Developer"));
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual([]);
      expect(await readHeldRoles(request, workspace, owner, colleague)).toEqual(["Developer"]);
    });

    test("shows an effect that the pages and the API then have", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const colleague = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createRole(request, workspace, owner, "Developer", ["workspace.update"]);
      const host = await createRole(request, workspace, owner, "Host", ["membership.invite"]);
      await addMember(request, workspace, owner, member);
      await addMember(request, workspace, owner, colleague);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      const row = await editRoles(page, member, text);
      await roleBox(row, "Developer").check();
      await roleBox(row, "Host").check();

      await row.getByRole("button", { name: text.seeEffect }).click();
      const effect = page.getByRole("region", { name: text.effect });
      await expect(effect).toBeFocused();
      await expect(listedPermissions(page, text.effect)).toHaveText([
        permissions.update,
        permissions.invite,
      ]);
      await expect(effect).toContainText("Developer, Host");
      await expect(effect).toContainText(text.everythingElse);
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual([]);

      // The effect of another selection is not known yet.
      await roleBox(row, "Developer").uncheck();
      await expect(effect).toHaveCount(0);
      await roleBox(row, "Developer").check();
      await row.getByRole("button", { name: text.save }).click();
      await expect(row).toContainText(text.held("Developer, Host"));

      const elsewhere = await (await browser.newContext({ locale: text.locale })).newPage();
      await elsewhere.goto(`/${workspace.slug}/members`);
      await submitSignInForm(elsewhere, member, text);
      await expect(elsewhere.getByRole("button", { name: text.invite, exact: true })).toBeVisible();
      await expect(elsewhere.getByRole("link", { name: text.settings, exact: true })).toBeVisible();
      await expect(elsewhere.getByRole("button", { name: text.remove })).toHaveCount(0);
      await expect(elsewhere.getByRole("button", { name: text.changeRoles })).toHaveCount(0);
      await elsewhere.context().close();

      const outcomes = await asUser(request, member, async (headers) => {
        const url = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
        const { updatedAt } = await (await request.get(url, { headers })).json();
        const members = await (await request.get(`${url}/members`, { headers })).json();
        const [first] = members.items;
        const answers = [
          await request.patch(url, { headers, data: { name: "Borealis", updatedAt } }),
          await request.post(`${url}/invitations`, {
            headers,
            data: { email: newAccount().email },
          }),
          await request.delete(`${url}/members/${first.user.id}`, { headers }),
          await request.post(`${url}/roles`, {
            headers,
            data: { name: "Tester", grants: [] },
          }),
          await request.put(`${url}/scopes/${workspace.id}/assignments/${first.user.id}`, {
            headers,
            data: { roleIds: [host.id], expectedRoleIds: [] },
          }),
        ];
        return answers.map((answer) => answer.status());
      });
      expect(outcomes).toEqual([200, 201, 403, 403, 403]);
    });

    test("keeps an edit on top of a change from elsewhere", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const developer = await createRole(request, workspace, owner, "Developer");
      const tester = await createRole(request, workspace, owner, "Tester");
      await createRole(request, workspace, owner, "QA");
      await addMember(request, workspace, owner, member);
      await assignRoles(request, workspace, owner, member, [developer]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      const row = await editRoles(page, member, text);
      await roleBox(row, "QA").check();
      await assignRoles(request, workspace, owner, member, [tester]);

      await row.getByRole("button", { name: text.save }).click();
      await expect(row.getByRole("alert")).toHaveText(text.changedMeanwhile);
      await expect(roleBox(row, "Developer")).not.toBeChecked();
      await expect(roleBox(row, "Tester")).toBeChecked();
      await expect(roleBox(row, "QA")).toBeChecked();
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual(["Tester"]);

      await row.getByRole("button", { name: text.save }).click();
      await expect(row).toContainText(text.held("QA, Tester"));
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual(["QA", "Tester"]);
    });

    test("refuses to pass on more than the user has", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createRole(request, workspace, owner, "Host", ["membership.invite"]);
      await addMemberWith(request, workspace, owner, manager, [
        "membership.assign_roles",
        "membership.invite",
      ]);
      await addMember(request, workspace, owner, member);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, manager, text);
      const row = await editRoles(page, member, text);
      await roleBox(row, "Host").check();
      await roleBox(row, "Admin").check();

      await row.getByRole("button", { name: text.seeEffect }).click();
      await expect(row.getByRole("alert")).toHaveText(text.delegationExceeded);
      await row.getByRole("button", { name: text.save }).click();
      await expect(row.getByRole("alert")).toHaveText(text.delegationExceeded);
      await expect(roleBox(row, "Admin")).toBeChecked();
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual([]);

      await roleBox(row, "Admin").uncheck();
      await expect(row.getByRole("alert")).toHaveCount(0);
      await row.getByRole("button", { name: text.save }).click();
      await expect(row).toContainText(text.held("Host"));
      expect(await readHeldRoles(request, workspace, owner, member)).toEqual(["Host"]);
    });

    test("lets an owner without roles take the preset Owner again", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await assignRoles(request, workspace, owner, owner, []);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      const row = rowOfMember(page, owner, text);
      await expect(row).toContainText(text.noRoles);
      const invite = page.getByRole("button", { name: text.invite, exact: true });
      await expect(invite).toHaveCount(0);

      await editRoles(page, owner, text);
      await roleBox(row, "Owner").check();
      await row.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.saved(owner.email))).toBeFocused();
      await expect(row).toContainText(text.held("Owner"));
      await expect(invite).toBeVisible();
      await expect(page.getByRole("link", { name: text.settings, exact: true })).toBeVisible();
    });

    test("applies a reduction from elsewhere to the next action and on return", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const role = await addMemberWith(request, workspace, owner, manager, [
        "membership.assign_roles",
      ]);
      await addMember(request, workspace, owner, member);
      const elsewhere = await (await browser.newContext({ locale: text.locale })).newPage();
      await elsewhere.goto(`/${workspace.slug}/members`);
      await submitSignInForm(elsewhere, owner, text);
      const rowElsewhere = rowOfMember(elsewhere, manager, text);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, manager, text);
      const row = await editRoles(page, member, text);
      await expect(roleBox(row, role.name)).toBeVisible();

      const changeOfManager = async (change: "check" | "uncheck") => {
        await editRoles(elsewhere, manager, text);
        await roleBox(rowElsewhere, role.name)[change]();
        await rowElsewhere.getByRole("button", { name: text.save }).click();
        // The confirmation of the previous change can still be there.
        await expect(rowElsewhere).toContainText(
          change === "check" ? text.held(role.name) : text.noRoles,
        );
      };
      await changeOfManager("uncheck");
      await row.getByRole("button", { name: text.seeEffect }).click();
      const refusal = page.getByRole("alert");
      await expect(refusal).toHaveText(text.permissionLost);
      await expect(refusal).toBeFocused();
      await expect(page.getByRole("button", { name: text.changeRoles })).toHaveCount(0);
      await expect(row.getByRole("checkbox")).toHaveCount(0);

      const change = page.getByRole("button", { name: text.changeRoles });
      await leaveTab(page);
      await changeOfManager("check");
      await returnToTab(page);
      await expect(change).toHaveCount(3);
      await leaveTab(page);
      await changeOfManager("uncheck");
      await returnToTab(page);
      await expect(change).toHaveCount(0);
      await elsewhere.context().close();
    });
  });
}

test("explains that a selected role was deleted", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await createRole(request, workspace, owner, "Developer");
  await createRole(request, workspace, owner, "QA");
  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const row = await editRoles(page, member, ENGLISH);
  await roleBox(row, "Developer").check();
  await roleBox(row, "QA").check();
  const { id } = await readRole(request, workspace, owner, "Developer");
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/roles/${id}`;
    expect((await request.delete(url, { headers })).status()).toBe(204);
  });

  await row.getByRole("button", { name: ENGLISH.seeEffect }).click();
  await expect(row.getByRole("alert")).toHaveText(ENGLISH.roleRejected);
  await expect(roleBox(row, "Developer")).toHaveCount(0);
  await expect(roleBox(row, "QA")).toBeChecked();
  await row.getByRole("button", { name: ENGLISH.save }).click();
  await expect(row).toContainText("Roles: QA");
});
