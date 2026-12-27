import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { holdAnswer } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  addMember,
  createUserWithPermission,
  createWorkspace,
  inviteToWorkspace,
  uniqueSlug,
} from "./support/workspaces";
import { switchTo } from "./support/workspaceSwitching";

// Somebody starts something that ends on another page, and goes elsewhere before the API answers.

/**
 * Lets the held answer arrive and returns the paths that the page tries to open because of it. An
 * attempt counts before its page has loaded, which the address bar shows only later.
 */
async function deliver(page: Page, url: string, answer: { release: () => void }) {
  const attempts = await page.evaluateHandle(() => {
    const paths: string[] = [];
    window.useNuxtApp().$router.beforeEach(({ path }) => {
      paths.push(path);
    });
    return paths;
  });
  const arrival = page.waitForResponse(url);
  answer.release();
  await (await arrival).finished();
  // The page has dealt with the answer once a later request has its own.
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));
  return attempts.jsonValue();
}

test("stays where the user went before an invitation was accepted", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const invitee = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, invitee, "Borealis");
  const invitationId = await inviteToWorkspace(request, atlas, owner, invitee.email);
  await page.goto("/login");
  await submitSignInForm(page, invitee);
  const acceptUrl = `${apiUrl}/api/v1/workspace-invitations/${invitationId}/accept`;
  const answer = await holdAnswer(page, acceptUrl);
  await page.getByRole("button", { name: "Accept: Atlas" }).click();
  await answer.answered;

  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  expect(await deliver(page, acceptUrl, answer)).toEqual([]);

  await expect(page).toHaveURL(`/${borealis.slug}`);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
});

test("stays where the user went before they had left a workspace", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, member, "Borealis");
  await addMember(request, atlas, owner, member);
  await page.goto(`/${atlas.slug}/members`);
  await submitSignInForm(page, member);
  const leaveUrl = `${apiUrl}/api/v1/workspaces/${atlas.id}/leave`;
  const answer = await holdAnswer(page, leaveUrl);
  await page.getByRole("button", { name: "Leave workspace" }).click();
  await page
    .getByRole("group", { name: "Leave Atlas?" })
    .getByRole("button", { name: "Leave workspace" })
    .click();
  await answer.answered;

  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  expect(await deliver(page, leaveUrl, answer)).toEqual([]);

  await expect(page).toHaveURL(`/${borealis.slug}`);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
});

test("stays where the user went before their workspace was created", async ({ page, request }) => {
  const creator = await createUserWithPermission(request, "workspaces:create");
  const borealis = await createWorkspace(request, creator, "Borealis");
  await page.goto("/login?redirect=/workspaces/new");
  await submitSignInForm(page, creator);
  await page.getByLabel("Name", { exact: true }).fill("Atlas");
  await page.getByRole("textbox", { name: "Address" }).fill(uniqueSlug());
  const creationUrl = `${apiUrl}/api/v1/workspaces`;
  const answer = await holdAnswer(page, creationUrl);
  await page.getByRole("button", { name: "Create workspace" }).click();
  await answer.answered;

  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  expect(await deliver(page, creationUrl, answer)).toEqual([]);

  await expect(page).toHaveURL(`/${borealis.slug}`);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
});
