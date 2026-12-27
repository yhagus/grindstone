import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace, inviteToWorkspace } from "./support/workspaces";

const WORKSPACES_URL = `${apiUrl}/api/v1/workspaces?page=1`;
const INVITATIONS_URL = `${apiUrl}/api/v1/workspace-invitations?page=1`;

test("shows what happened to the user's workspaces while they were away", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const user = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  await page.goto("/login");
  await submitSignInForm(page, user);
  await expect(page.getByText("You are not a member of any workspace yet.")).toBeVisible();
  await expect(page.getByText("You have no open invitations.")).toBeVisible();

  await leaveTab(page);
  await createWorkspace(request, user, "Borealis");
  await inviteToWorkspace(request, atlas, owner, user.email);
  await returnToTab(page);

  await expect(
    page.getByRole("region", { name: "Your workspaces" }).getByRole("listitem"),
  ).toHaveText(["Borealis"]);
  await expect(page.getByRole("button", { name: "Accept: Atlas" })).toBeVisible();
});

test("keeps the lists when the API gives no answer on a return", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const user = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  await createWorkspace(request, user, "Borealis");
  await inviteToWorkspace(request, atlas, owner, user.email);
  await page.goto("/login");
  await submitSignInForm(page, user);
  const workspace = page.getByRole("main").getByRole("link", { name: "Borealis" });
  const accept = page.getByRole("button", { name: "Accept: Atlas" });
  await expect(workspace).toBeVisible();
  await expect(accept).toBeVisible();
  await page.route(WORKSPACES_URL, (route) => route.abort());
  await page.route(INVITATIONS_URL, (route) => route.fulfill({ status: 502 }));

  await leaveTab(page);
  const workspacesFailure = page.waitForEvent(
    "requestfailed",
    (sent) => sent.url() === WORKSPACES_URL,
  );
  const invitationsFailure = page.waitForResponse(INVITATIONS_URL);
  await returnToTab(page);
  await workspacesFailure;
  await (await invitationsFailure).finished();
  // The page has dealt with both failures once a later request has its answer.
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));

  await expect(workspace).toBeVisible();
  await expect(accept).toBeVisible();
  await expect(page.getByRole("main").getByRole("alert")).toHaveCount(0);
});
