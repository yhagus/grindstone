import { expect, test } from "@playwright/test";

import { confirmAction } from "./support/accessManagement";
import { createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { NAVIGATION_LANGUAGES } from "./support/navigation";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { inviteOnPage, MEMBER_LANGUAGES, memberRow } from "./support/workspaceMembers";
import { addMemberWith, assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace, readWorkspace } from "./support/workspaces";
import { switchTo } from "./support/workspaceSwitching";

const PERMISSION_LOST = {
  "en-US": "Nothing was changed. You no longer have the permission for this.",
  "id-ID": "Tidak ada yang diubah. Anda tidak lagi memiliki izin untuk ini.",
};

for (const text of MEMBER_LANGUAGES) {
  const [english, indonesian] = NAVIGATION_LANGUAGES;
  const navigationText = text.locale === english.locale ? english : indonesian;

  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("lets a member rename and remove, and offers nothing else", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      await addMemberWith(request, workspace, owner, manager, [
        "workspace.update",
        "membership.remove",
      ]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, manager, text);

      const removals = page.getByRole("button", { name: text.remove });
      await expect(removals).toHaveCount(1);
      await expect(page.getByRole("button", { name: text.transfer })).toHaveCount(0);
      await expect(page.getByLabel(text.email)).toHaveCount(0);
      await expect(page.getByRole("region", { name: text.invitations })).toHaveCount(0);
      await expect(
        page.getByRole("navigation", { name: navigationText.staffNavigation }).getByRole("link"),
      ).toHaveText([
        navigationText.home,
        navigationText.inbox,
        navigationText.myWork,
        navigationText.work,
        navigationText.projects,
        navigationText.timesheets,
        navigationText.analytics,
        navigationText.members,
        navigationText.access,
        navigationText.settings,
        navigationText.trash,
      ]);
      await confirmAction(memberRow(page, member.email, text), text.remove);
      await expect(page.getByText(text.removed(member.email))).toBeVisible();

      await page.getByRole("link", { name: navigationText.settings, exact: true }).click();
      await page.getByLabel(text.name, { exact: true }).fill("Borealis");
      await page.getByRole("main").getByRole("button").click();
      await expect(page.getByRole("link", { name: "Borealis" })).toBeVisible();
      expect(await readWorkspace(request, workspace, owner)).toEqual({
        name: "Borealis",
        slug: workspace.slug,
      });
    });

    test("lets a member invite, and offers nothing else", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const inviter = await createUser(request, ["user"]);
      const newcomer = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, inviter, ["membership.invite"]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, inviter, text);

      await inviteOnPage(page, newcomer.email, text);
      await expect(page.getByRole("region", { name: text.invitations })).toContainText(
        newcomer.email,
      );
      await expect(page.getByRole("button", { name: text.remove })).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.transfer })).toHaveCount(0);
      await expect(
        page.getByRole("navigation", { name: navigationText.staffNavigation }).getByRole("link"),
      ).toHaveText([
        navigationText.home,
        navigationText.inbox,
        navigationText.myWork,
        navigationText.work,
        navigationText.projects,
        navigationText.timesheets,
        navigationText.analytics,
        navigationText.members,
        navigationText.roles,
        navigationText.workflows,
        navigationText.access,
        navigationText.trash,
      ]);

      await page.goto(`/${workspace.slug}/settings`);
      await expect(page.getByText(text.settingsNotPermitted)).toBeVisible();
    });

    test("takes the control for a permission that was lost meanwhile", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const manager = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await addMemberWith(request, workspace, owner, manager, ["membership.remove"]);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, manager, text);
      const row = memberRow(page, member.email, text);
      await expect(row.getByRole("button", { name: text.remove })).toBeVisible();
      await assignRoles(request, workspace, owner, manager, []);

      await confirmAction(row, text.remove);
      const refusal = page.getByRole("alert");
      await expect(refusal).toHaveText(PERMISSION_LOST[text.locale]);
      await expect(refusal).toBeFocused();
      await expect(row).toBeVisible();
      await expect(page.getByRole("button", { name: text.remove })).toHaveCount(0);

      await leaveTab(page);
      await assignRoles(request, workspace, owner, manager, [role]);
      await returnToTab(page);
      await expect(row.getByRole("button", { name: text.remove })).toBeVisible();
      await expect(refusal).toHaveCount(0);
    });

    test("leaves an owner without roles only what the ownership gives", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      await assignRoles(request, workspace, owner, owner, []);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);

      await expect(
        memberRow(page, member.email, text).getByRole("button", { name: text.transfer }),
      ).toBeVisible();
      await expect(page.getByText(text.ownerCannotLeave)).toBeVisible();
      await expect(page.getByRole("button", { name: text.remove })).toHaveCount(0);
      await expect(page.getByLabel(text.email)).toHaveCount(0);
      await expect(
        page.getByRole("navigation", { name: navigationText.staffNavigation }).getByRole("link"),
      ).toHaveText([
        navigationText.home,
        navigationText.inbox,
        navigationText.myWork,
        navigationText.work,
        navigationText.projects,
        navigationText.timesheets,
        navigationText.analytics,
        navigationText.members,
        navigationText.roles,
        navigationText.workflows,
        navigationText.access,
        navigationText.trash,
      ]);
    });
  });
}

const [ENGLISH] = MEMBER_LANGUAGES;

test("asks for the permissions once for each workspace and each return", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const manager = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, owner, "Borealis");
  await addMemberWith(request, atlas, owner, manager, ["workspace.update"]);
  await addMember(request, borealis, owner, manager);
  const asked: string[] = [];
  page.on("request", (sent) => {
    if (!sent.url().includes("/effective-permissions") || sent.method() !== "GET") return;
    asked.push(sent.url().includes(atlas.id) ? "Atlas" : "Borealis");
  });
  await page.goto(`/${atlas.slug}`);
  await submitSignInForm(page, manager);
  const settings = page.getByRole("link", { name: "Settings", exact: true });
  await settings.click();
  await expect(page.getByRole("textbox", { name: "Address" })).toBeVisible();
  await page.getByRole("link", { name: "Members" }).click();
  await expect(memberRow(page, manager.email, ENGLISH)).toBeVisible();
  expect(asked).toEqual(["Atlas"]);

  await leaveTab(page);
  await returnToTab(page);
  await expect.poll(() => asked).toEqual(["Atlas", "Atlas"]);

  // The other workspace gives the same user nothing, also while its answer is on the way.
  await page.route(
    `${apiUrl}/api/v1/workspaces/${borealis.id}/members/*/effective-permissions*`,
    async (route) => {
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(settings).toHaveCount(0);
      await route.continue();
    },
  );
  await switchTo(page, "Borealis");
  await page.getByRole("link", { name: "Members" }).click();
  await expect(page.getByRole("button", { name: "Leave workspace" })).toBeVisible();
  await expect(settings).toHaveCount(0);
  expect(asked).toEqual(["Atlas", "Atlas", "Borealis"]);
});

test("offers to try again when the permissions do not load", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await createRole(request, workspace, owner, "Developer");
  const permissionsUrl = "**/members/*/effective-permissions*";
  await page.route(permissionsUrl, (route) => route.abort());
  for (const path of ["members", "settings", "roles", `roles/${role.id}`]) {
    await page.goto(`/${workspace.slug}/${path}`);
    if (path === "members") await submitSignInForm(page, owner);
    await expect(page.getByRole("main").getByRole("alert"), path).toHaveText(
      "The server could not be reached. Check your connection and try again.",
    );
  }

  await page.unroute(permissionsUrl);
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("button", { name: "Save changes" })).toBeVisible();
});
