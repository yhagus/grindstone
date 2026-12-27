import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { submitSignInForm } from "./support/signIn";
import { acceptOnPage, inviteOnPage, MEMBER_LANGUAGES } from "./support/workspaceMembers";
import { addMember, createWorkspace, inviteToWorkspace } from "./support/workspaces";

/** Everything that the pages loaded and Nuxt still holds. */
async function readCache(page: Page): Promise<string> {
  return page.evaluate(() => JSON.stringify(window.useNuxtApp().payload.data));
}

for (const text of MEMBER_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("admits an existing Staff user under their own sign-in", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}`);
      await submitSignInForm(page, owner, text);
      await page.getByRole("link", { name: text.members }).click();
      await expect(page).toHaveURL(`/${slug}/members`);
      const members = page.getByRole("region", { name: text.allMembers });
      await expect(members.getByText(text.oneMember, { exact: true })).toBeVisible();

      await inviteOnPage(page, invitee.email, text);
      const invitation = page
        .getByRole("region", { name: text.invitations })
        .getByRole("listitem")
        .filter({ hasText: invitee.email });
      await expect(invitation).toContainText(text.open);

      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto("/login");
      await submitSignInForm(elsewhere, invitee, text);
      await expect(elsewhere.getByText(text.noWorkspaces)).toBeVisible();
      await acceptOnPage(elsewhere, "Atlas", text);
      await expect(elsewhere).toHaveURL(`/${slug}`);
      await elsewhere.context().close();

      await page.reload();
      await expect(members.getByText(text.twoMembers, { exact: true })).toBeVisible();
      await expect(members.getByRole("listitem").filter({ hasText: invitee.email })).toBeVisible();
      await expect(invitation).toContainText(text.accepted);
      await expect(page.getByText(text.ownerCannotLeave)).toBeVisible();
      await expect(page.getByRole("button", { name: text.leave })).toBeHidden();
    });

    test("shows a plain member the members and nothing to manage", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const managerRequests: string[] = [];
      page.on("request", (sent) => {
        if (sent.url().endsWith(`/workspaces/${workspace.id}/invitations`)) {
          managerRequests.push(sent.url());
        }
      });
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, member, text);

      const rows = page.getByRole("region", { name: text.allMembers }).getByRole("listitem");
      await expect(rows).toHaveCount(2);
      await expect(rows.filter({ hasText: owner.email })).toContainText(text.owner);
      await expect(rows.filter({ hasText: member.email })).not.toContainText(text.owner);
      // Once this shows, the page knows that the user is not the owner.
      await expect(page.getByRole("button", { name: text.leave })).toBeVisible();
      await expect(page.getByRole("button", { name: text.remove })).toHaveCount(0);
      await expect(page.getByLabel(text.email)).toHaveCount(0);
      await expect(page.getByRole("region", { name: text.invitations })).toHaveCount(0);
      expect(managerRequests).toEqual([]);

      await page.getByRole("link", { name: "Atlas" }).click();
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      await expect(page.getByRole("textbox", { name: text.address })).toHaveCount(0);
    });

    test("takes one workspace from a member and leaves them the other", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const borealis = await createWorkspace(request, owner, "Borealis");
      await addMember(request, atlas, owner, member);
      await addMember(request, borealis, owner, member);
      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto(`/${atlas.slug}/members`);
      await submitSignInForm(elsewhere, member, text);
      await expect(elsewhere.getByRole("main")).toContainText(owner.email);
      const cachedBefore = await readCache(elsewhere);
      expect(cachedBefore).toContain(owner.email);
      expect(cachedBefore).toContain(atlas.id);

      await page.goto(`/${atlas.slug}/members`);
      await submitSignInForm(page, owner, text);
      const members = page.getByRole("region", { name: text.allMembers });
      await expect(members.getByText(text.twoMembers, { exact: true })).toBeVisible();
      await page.getByRole("button", { name: `${text.remove}: ${member.email}` }).click();
      const confirmation = page.getByRole("group", { name: text.removeQuestion(member.email) });
      await confirmation.getByRole("button", { name: text.remove }).click();
      await expect(page.getByText(text.removed(member.email))).toBeFocused();
      await expect(members.getByText(text.oneMember, { exact: true })).toBeVisible();
      await expect(members.getByRole("listitem")).toHaveCount(1);

      // The screen of the member is still open. Any request for the workspace takes it away.
      await elsewhere.getByRole("button", { name: text.leave }).click();
      await elsewhere
        .getByRole("group", { name: text.leaveQuestion })
        .getByRole("button", { name: text.leave })
        .click();
      await expect(elsewhere.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(elsewhere.getByRole("main")).not.toContainText("Atlas");
      await expect(elsewhere.getByRole("main")).not.toContainText(owner.email);
      await expect(elsewhere).toHaveURL(`/${atlas.slug}/members`);
      const cached = await readCache(elsewhere);
      expect(cached).not.toContain(owner.email);
      expect(cached).not.toContain(atlas.id);

      await elsewhere.getByRole("link", { name: text.goToStart }).click();
      const workspaces = elsewhere.getByRole("region", { name: text.myWorkspaces });
      await expect(workspaces.getByRole("listitem")).toHaveText(["Borealis"]);
      await expect(elsewhere.getByText(text.noInvitations)).toBeVisible();
      await elsewhere.goBack();
      await expect(elsewhere.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await elsewhere.goto(`/${borealis.slug}/members`);
      await expect(elsewhere.getByText(text.twoMembers, { exact: true })).toBeVisible();
      await elsewhere.context().close();
    });

    test("revokes an invitation that is still on the invitee's screen", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await inviteToWorkspace(request, workspace, owner, invitee.email);
      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto("/login");
      await submitSignInForm(elsewhere, invitee, text);
      const accept = elsewhere.getByRole("button", { name: `${text.accept}: Atlas` });
      await expect(accept).toBeVisible();

      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await page.getByRole("button", { name: `${text.revoke}: ${invitee.email}` }).click();
      const confirmation = page.getByRole("group", { name: text.revokeQuestion(invitee.email) });
      await confirmation.getByRole("button", { name: text.revoke }).click();
      const invitations = page.getByRole("region", { name: text.invitations });
      await expect(invitations.getByRole("listitem")).toContainText(text.revoked);

      await accept.click();
      const received = elsewhere.getByRole("region", { name: text.received });
      await expect(received.getByRole("alert")).toHaveText(text.closed);
      await elsewhere.reload();
      await expect(elsewhere.getByText(text.noInvitations)).toBeVisible();
      await expect(elsewhere.getByText(text.noWorkspaces)).toBeVisible();
      await elsewhere.context().close();
    });

    test("lets a member leave after a confirmation", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, member, text);
      const leave = page.getByRole("button", { name: text.leave });
      const confirmation = page.getByRole("group", { name: text.leaveQuestion });

      await leave.click();
      await confirmation.getByRole("button", { name: text.cancel }).click();
      await expect(confirmation).toBeHidden();
      await expect(leave).toBeFocused();

      await leave.click();
      await confirmation.getByRole("button", { name: text.leave }).click();
      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByText(text.noWorkspaces)).toBeVisible();
      await page.goto(`/${workspace.slug}`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
    });

    test("explains a refused invitation beside the address", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}/members`);
      await submitSignInForm(page, owner, text);
      const email = page.getByLabel(text.email);
      const invite = page.getByRole("button", { name: text.invite, exact: true });

      // The sign-in page has a field of the same name.
      await expect(invite).toBeVisible();
      await email.fill("nobody");
      await invite.click();
      await expect(email).toHaveAccessibleDescription(text.invalidEmail);
      await email.fill(owner.email);
      await invite.click();
      await expect(email).toHaveAccessibleDescription(text.alreadyMember);
      await expect(email).toBeFocused();
    });
  });
}

test("keeps the page when only the invitation is gone", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const invitee = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await inviteToWorkspace(request, workspace, owner, invitee.email);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const revoke = page.getByRole("button", { name: `Revoke: ${invitee.email}` });
  await expect(revoke).toBeVisible();
  // A second invitation replaces the one on the screen.
  await inviteToWorkspace(request, workspace, owner, invitee.email);

  await revoke.click();
  const answer = page.waitForResponse(`**/api/v1/workspace-addresses/${workspace.slug}`);
  await page
    .getByRole("group", { name: `Revoke the invitation for ${invitee.email}?` })
    .getByRole("button", { name: "Revoke" })
    .click();

  expect((await answer).status()).toBe(200);
  await expect(page.getByText("This invitation was no longer open.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Members", exact: true })).toBeVisible();
});
