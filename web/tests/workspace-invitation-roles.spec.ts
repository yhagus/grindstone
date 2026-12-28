import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { confirmAction } from "./support/accessManagement";
import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { submitSignInForm } from "./support/signIn";
import { ACCESS_LANGUAGES, roleBox, rowOfMember } from "./support/workspaceAccess";
import type { AccessText } from "./support/workspaceAccess";
import {
  addMemberWith,
  createRole,
  deleteRole,
  readHeldRoles,
  ROLE_LANGUAGES,
  roleRow,
} from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

function invitationRow(page: Page, invitee: Account, text: AccessText): Locator {
  return page
    .getByRole("region", { name: text.invitations })
    .getByRole("listitem")
    .filter({ hasText: invitee.email });
}

/** Accepts the only invitation of the account in a browser of its own, whose page it returns. */
async function acceptElsewhere(page: Page, invitee: Account, text: AccessText): Promise<Page> {
  const browser = page.context().browser();
  if (!browser) throw new Error("The page has no browser.");
  const elsewhere = await (await browser.newContext({ locale: text.locale })).newPage();
  await elsewhere.goto("/login");
  await submitSignInForm(elsewhere, invitee, text);
  await elsewhere
    .getByRole("region", { name: text.received })
    .getByRole("button", { name: text.accept })
    .click();
  await expect(elsewhere.getByRole("heading", { name: "Atlas", level: 1 })).toBeVisible();
  return elsewhere;
}

for (const text of ACCESS_LANGUAGES) {
  const [english, indonesian] = ROLE_LANGUAGES;
  const roleText = text.locale === english.locale ? english : indonesian;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("confers exactly the selected roles on acceptance", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createRole(request, workspace, owner, "Host", ["membership.invite"]);
      await createRole(request, workspace, owner, "Developer", ["workspace.update"]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      const choice = page.getByRole("group", { name: text.rolesToConfer });
      await expect(choice.getByRole("checkbox", { checked: true })).toHaveCount(1);
      await expect(roleBox(choice, "Member")).toBeChecked();

      await roleBox(choice, "Member").uncheck();
      await roleBox(choice, "Host").check();
      await page.getByLabel(text.email).fill(invitee.email);
      await page.getByRole("button", { name: text.invite, exact: true }).click();
      await expect(invitationRow(page, invitee, text)).toContainText(text.held("Host"));
      await expect(roleBox(choice, "Member")).toBeChecked();
      await expect(roleBox(choice, "Host")).not.toBeChecked();

      const elsewhere = await acceptElsewhere(page, invitee, text);
      const navigation = elsewhere.getByRole("navigation");
      await expect(navigation.getByRole("link", { name: text.settings, exact: true })).toHaveCount(
        0,
      );
      await navigation.getByRole("link", { name: text.access }).click();
      const access = elsewhere.getByRole("region", { name: text.ownAccess });
      await expect(access.getByRole("listitem")).toHaveText([text.permissions.invite]);
      await elsewhere.context().close();
      expect(await readHeldRoles(request, workspace, owner, invitee)).toEqual(["Host"]);
      await page.reload();
      await expect(rowOfMember(page, invitee, text)).toContainText(text.held("Host"));
    });

    test("confers no role when none is selected", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);

      await roleBox(page.getByRole("group", { name: text.rolesToConfer }), "Member").uncheck();
      await page.getByLabel(text.email).fill(invitee.email);
      await page.getByRole("button", { name: text.invite, exact: true }).click();
      await expect(invitationRow(page, invitee, text)).toContainText(text.noRoles);
      await (await acceptElsewhere(page, invitee, text)).context().close();
      expect(await readHeldRoles(request, workspace, owner, invitee)).toEqual([]);
    });

    test("offers no roles to somebody who may only invite", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const inviter = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, inviter, ["membership.invite"]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, inviter, text);

      const invite = page.getByRole("button", { name: text.invite, exact: true });
      await expect(invite).toBeVisible();
      await expect(page.getByRole("checkbox")).toHaveCount(0);
      await page.getByLabel(text.email).fill(invitee.email);
      await invite.click();
      await expect(invitationRow(page, invitee, text)).toContainText(text.noRoles);
    });

    test("refuses an invitation beyond the rights of the user", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const inviter = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, inviter, [
        "membership.invite",
        "membership.assign_roles",
      ]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, inviter, text);
      const choice = page.getByRole("group", { name: text.rolesToConfer });

      await roleBox(choice, "Admin").check();
      await page.getByLabel(text.email).fill(invitee.email);
      await page.getByRole("button", { name: text.invite, exact: true }).click();
      await expect(page.getByRole("alert")).toHaveText(text.delegationExceeded);
      await expect(roleBox(choice, "Admin")).toBeChecked();
      await expect(page.getByLabel(text.email)).toHaveValue(invitee.email);
      await expect(invitationRow(page, invitee, text)).toHaveCount(0);
    });

    test("keeps a role that only an open invitation names", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createRole(request, workspace, owner, "Developer");
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await roleBox(page.getByRole("group", { name: text.rolesToConfer }), "Developer").check();
      await page.getByLabel(text.email).fill(invitee.email);
      await page.getByRole("button", { name: text.invite, exact: true }).click();
      const invitation = invitationRow(page, invitee, text);
      await expect(invitation).toContainText(text.held("Developer, Member"));

      await page.goto(`/${workspace.slug}/roles`);
      const role = roleRow(page, "Developer", roleText);
      await confirmAction(role, roleText.remove);
      await expect(role.getByRole("alert")).toHaveText(roleText.inUse);

      await page.goto(`/${workspace.slug}/members`);
      await confirmAction(invitation, text.revoke);
      await expect(invitation.getByRole("button", { name: text.revoke })).toHaveCount(0);
      await page.goto(`/${workspace.slug}/roles`);
      await confirmAction(role, roleText.remove);
      await expect(page.getByText(roleText.removed("Developer"))).toBeVisible();
      await expect(role).toHaveCount(0);

      // The deleted roles are missing from it, so it cannot say that it conferred none.
      await deleteRole(request, workspace, owner, "Member");
      await page.goto(`/${workspace.slug}/members`);
      await expect(invitation).toContainText(text.revoked);
      await expect(invitation).not.toContainText(text.noRoles);
    });
  });
}
