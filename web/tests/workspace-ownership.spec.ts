import { expect, test } from "@playwright/test";

import {
  confirmAction,
  findUser,
  LANGUAGES as ADMINISTRATION_LANGUAGES,
  openPage,
  signInAsAdministrator,
} from "./support/accessManagement";
import { asAdministrator, createUser, newAccount, setIdentity } from "./support/accounts";
import type { Account } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { holdAnswer } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  inviteOnPage,
  MEMBER_LANGUAGES,
  memberRow,
  transferOnPage,
} from "./support/workspaceMembers";
import {
  addMember,
  breadcrumb,
  createWorkspace,
  removeMember,
  transferOwnership,
} from "./support/workspaces";

for (const text of MEMBER_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("tells an owner without other members that somebody has to join first", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}/members`);
      await submitSignInForm(page, owner, text);

      await expect(page.getByText(text.onlyMember)).toBeVisible();
      await expect(page.getByText(text.ownerCannotLeave)).toBeVisible();
      await expect(page.getByRole("button", { name: text.leave })).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.transfer })).toHaveCount(0);
    });

    test("hands the workspace over, after which the former owner leaves", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const successor = await createUser(request, ["user"]);
      const newcomer = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, successor);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await expect(page.getByText(text.ownerCannotLeave)).toBeVisible();
      await expect(page.getByText(text.onlyMember)).toHaveCount(0);

      const refused: string[] = [];
      page.on("response", (answer) => {
        if (answer.status() === 403) refused.push(answer.url());
      });
      await transferOnPage(page, successor, text);
      await expect(page.getByText(text.transferred(successor.email))).toBeFocused();
      await expect(memberRow(page, successor.email, text)).toContainText(text.owner);
      await expect(memberRow(page, owner.email, text)).not.toContainText(text.owner);
      await expect(page.getByRole("button", { name: text.transfer })).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.remove })).toHaveCount(0);
      await expect(page.getByRole("button", { name: text.invite, exact: true })).toHaveCount(0);
      await expect(page.getByRole("region", { name: text.invitations })).toHaveCount(0);
      await expect(page.getByRole("alert")).toHaveCount(0);
      expect(refused).toEqual([]);

      const elsewhere = await (await browser.newContext({ locale: text.locale })).newPage();
      await elsewhere.goto(`/${workspace.slug}/members`);
      await submitSignInForm(elsewhere, successor, text);
      await inviteOnPage(elsewhere, newcomer.email, text);
      await expect(memberRow(elsewhere, successor.email, text)).toContainText(text.held("Owner"));
      await expect(memberRow(elsewhere, owner.email, text)).toContainText(text.held("Member"));
      const removeFormerOwner = `${text.remove}: ${owner.email}`;
      await expect(elsewhere.getByRole("button", { name: removeFormerOwner })).toBeVisible();

      await page.getByRole("button", { name: text.leave }).click();
      await page
        .getByRole("group", { name: text.leaveQuestion })
        .getByRole("button", { name: text.leave })
        .click();
      await expect(page).toHaveURL("/");
      await expect(page.getByText(text.noWorkspaces)).toBeVisible();
      await elsewhere.reload();
      await expect(elsewhere.getByText(text.oneMember, { exact: true })).toBeVisible();
      await elsewhere.context().close();
    });

    test("refuses a successor who was removed while the page was open", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const successor = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, successor);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await expect(memberRow(page, successor.email, text)).toBeVisible();
      await removeMember(request, workspace, owner, successor);

      await transferOnPage(page, successor, text);
      const refusal = page.getByRole("alert");
      await expect(refusal).toHaveText(text.successorIneligible(successor.email));
      await expect(refusal).toBeFocused();
      await expect(memberRow(page, successor.email, text)).toHaveCount(0);
      await expect(memberRow(page, owner.email, text)).toContainText(text.owner);
      await expect(page.getByText(text.onlyMember)).toBeVisible();
    });

    test("refuses a successor who lost Staff while the page was open", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const successor = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, successor);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await expect(memberRow(page, successor.email, text)).toBeVisible();
      await setIdentity(request, successor, "staff", false);

      await transferOnPage(page, successor, text);
      const refusal = page.getByRole("alert");
      await expect(refusal).toHaveText(text.successorIneligible(successor.email));
      await expect(memberRow(page, owner.email, text)).toContainText(text.owner);

      await setIdentity(request, successor, "staff", true);
      await transferOnPage(page, successor, text);
      await expect(page.getByText(text.transferred(successor.email))).toBeVisible();
      await expect(refusal).toHaveCount(0);
    });

    test("lets one of two tabs win and refreshes the other", async ({ page, request, context }) => {
      const owner = await createUser(request, ["user"]);
      const winner = await createUser(request, ["user"]);
      const loser = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, winner);
      await addMember(request, workspace, owner, loser);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, owner, text);
      await expect(memberRow(page, winner.email, text)).toBeVisible();
      const otherTab = await context.newPage();
      await otherTab.goto(`/${workspace.slug}/members`);
      await expect(memberRow(otherTab, loser.email, text)).toBeVisible();

      await transferOnPage(page, winner, text);
      await expect(page.getByText(text.transferred(winner.email))).toBeVisible();
      await transferOnPage(otherTab, loser, text);

      const refusal = otherTab.getByRole("alert");
      await expect(refusal).toHaveText(text.ownershipLost);
      await expect(refusal).toBeFocused();
      await expect(memberRow(otherTab, winner.email, text)).toContainText(text.owner);
      await expect(memberRow(otherTab, loser.email, text)).not.toContainText(text.owner);
      await expect(otherTab.getByRole("button", { name: text.transfer })).toHaveCount(0);
      await expect(otherTab.getByRole("button", { name: text.leave })).toBeVisible();
    });
  });
}

for (const text of ADMINISTRATION_LANGUAGES) {
  test.describe(`with an administrator's browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("keeps Staff enabled for an owner until the transfer", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const successor = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, successor);
      await signInAsAdministrator(page, await createUser(request, ["admin"]), text);
      await openPage(page, text.identities, text);
      const row = await findUser(page, owner.email, text);

      await confirmAction(row, text.disableStaff);
      await expect(row.getByRole("alert")).toHaveText(text.workspaceOwnerProtected);
      await expect(row).toContainText(text.staffEnabled);

      await transferOwnership(request, workspace, owner, successor);
      await confirmAction(row, text.disableStaff);
      await expect(row).toContainText(text.staffDisabled);
      await expect(row.getByRole("alert")).toHaveCount(0);
    });
  });
}

const [ENGLISH] = MEMBER_LANGUAGES;

test("takes the controls from a former owner who removes a member", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const row = memberRow(page, member.email, ENGLISH);
  await expect(row).toBeVisible();
  await transferOwnership(request, workspace, owner, successor);

  await confirmAction(row, "Remove");
  await expect(page.getByRole("alert")).toHaveText(
    "Nothing was changed. You no longer own this workspace.",
  );
  await expect(memberRow(page, successor.email, ENGLISH)).toContainText("Owner");
  await expect(row).toBeVisible();
  await expect(page.getByRole("button", { name: "Remove" })).toHaveCount(0);
});

test("takes the controls from a former owner who invites somebody", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const invite = page.getByRole("button", { name: "Invite", exact: true });
  await expect(invite).toBeVisible();
  await transferOwnership(request, workspace, owner, successor);

  await page.getByLabel("Email").fill(newAccount().email);
  await invite.click();
  await expect(page.getByRole("alert")).toHaveText(
    "Nothing was changed. You no longer own this workspace.",
  );
  await expect(invite).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Leave workspace" })).toBeVisible();
});

test("keeps telling a former owner of the ownership when a second refusal comes late", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  await expect(memberRow(page, member.email, ENGLISH)).toBeVisible();
  await page.getByLabel("Email").fill(newAccount().email);
  await transferOwnership(request, workspace, owner, successor);
  const invitation = await holdAnswer(page, `**/workspaces/${workspace.id}/invitations`);
  await page.getByRole("button", { name: "Invite", exact: true }).click();
  await invitation.answered;

  await confirmAction(memberRow(page, member.email, ENGLISH), "Remove");
  const refusal = page.getByRole("alert");
  await expect(refusal).toHaveText("Nothing was changed. You no longer own this workspace.");
  const checked = page.waitForResponse("**/effective-permissions?*");
  invitation.release();
  await (await checked).finished();

  await expect(page.getByRole("button", { name: "Remove" })).toHaveCount(0);
  await expect(refusal).toHaveText("Nothing was changed. You no longer own this workspace.");
  await expect(refusal).toBeFocused();
});

test("takes the form from a former owner who renames the workspace", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await page.goto(`/${workspace.slug}/settings`);
  await submitSignInForm(page, owner);
  const save = page.getByRole("button", { name: "Save changes" });
  await page.getByLabel("Name", { exact: true }).fill("Borealis");
  await transferOwnership(request, workspace, owner, successor);

  await save.click();
  const refusal = page.getByRole("alert");
  await expect(refusal).toHaveText("Nothing was changed. You no longer own this workspace.");
  await expect(refusal).toBeFocused();
  await expect(save).toHaveCount(0);
  await expect(breadcrumb(page, "Atlas")).toBeVisible();
  await expect(page.getByRole("link", { name: "Settings", exact: true })).toHaveCount(0);
});

test("transfers to a member on the second page", async ({ page, request }) => {
  test.slow();
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  // Members are listed by name, and a page holds 20 of them.
  const successor: Account = { ...newAccount(), name: "Zoe Zuse" };
  const others = Array.from({ length: 19 }, newAccount);
  await asAdministrator(request, async (headers) => {
    for (const account of [successor, ...others]) {
      const data = { ...account, emailVerified: true };
      const creation = await request.post(`${apiUrl}/api/v1/users`, { headers, data });
      expect(creation.status()).toBe(201);
    }
  });
  for (const member of [successor, ...others]) {
    await addMember(request, workspace, owner, member);
  }
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  const pages = page.getByRole("navigation", { name: "Pages" });
  await expect(pages).toContainText("Page 1 of 2");

  await pages.getByRole("button", { name: "Next" }).click();
  await transferOnPage(page, successor, ENGLISH);
  await expect(page.getByText(ENGLISH.transferred(successor.email))).toBeVisible();
  await expect(pages).toContainText("Page 2 of 2");
  await expect(memberRow(page, successor.email, ENGLISH)).toContainText("Owner");
});
