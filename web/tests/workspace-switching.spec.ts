import { expect, test } from "@playwright/test";
import type { Route } from "@playwright/test";

import { createUser } from "./support/accounts";
import { recordRequests } from "./support/dashboards";
import { apiUrl } from "./support/environment";
import { holdAnswer, leaveTab, PROFILE_URL, readCache, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  addMember,
  breadcrumb,
  changeWorkspace,
  createUserWithPermission,
  createWorkspace,
  createWorkspaces,
  inviteToWorkspace,
  removeMember,
  uniqueSlug,
} from "./support/workspaces";
import {
  ENGLISH,
  openSwitcher,
  recordWorkspaceIds,
  SWITCHING_LANGUAGES,
  switchTo,
} from "./support/workspaceSwitching";

for (const text of SWITCHING_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("switches between two workspaces and reloads the open one", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, "Atlas");
      const borealis = await createWorkspace(request, owner, "Borealis");
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, owner, text);
      const openWorkspace = page.getByRole("button", {
        name: text.openWorkspace("Atlas"),
        exact: true,
      });
      await expect(openWorkspace).toBeVisible();

      const switcher = await openSwitcher(page, text);
      await expect(switcher.getByRole("link")).toHaveText(["Atlas", "Borealis"]);
      await expect(switcher.getByRole("link", { name: "Atlas" })).toHaveAttribute(
        "aria-current",
        "true",
      );
      await switcher.getByRole("link", { name: "Borealis" }).click();

      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${borealis.slug}`);
      await expect(page).toHaveTitle("Borealis - Web application");
      await expect(
        page.getByRole("button", { name: text.openWorkspace("Borealis"), exact: true }),
      ).toBeVisible();
      await expect(switcher.getByRole("link")).toHaveCount(0);

      await page.getByRole("link", { name: text.members }).click();
      await expect(page.getByRole("heading", { name: text.allMembers })).toBeVisible();
      const requestedIds = recordWorkspaceIds(page);
      await page.reload();
      await expect(page.getByRole("region", { name: text.allMembers })).toContainText(owner.email);
      await expect(page).toHaveURL(`/${borealis.slug}/members`);
      await expect(
        page.getByRole("button", { name: text.openWorkspace("Borealis"), exact: true }),
      ).toBeVisible();
      expect([...requestedIds]).toEqual([borealis.id]);

      await switchTo(page, "Atlas", text);
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      await expect(page).toHaveURL(`/${atlas.slug}`);
    });

    test("explains workspaces to a user who is in none", async ({ page, request }) => {
      await page.goto("/login");
      await submitSignInForm(page, await createUser(request, ["user"]), text);

      const workspaces = page.getByRole("region", { name: text.myWorkspaces });
      await expect(workspaces.getByText(text.noWorkspaces)).toBeVisible();
      await expect(workspaces.getByText(text.whatItIs)).toBeVisible();
      await expect(workspaces.getByText(text.howToJoin)).toBeVisible();
      await expect(page.getByText(text.noInvitations)).toBeVisible();
      await expect(page.getByText(text.howToCreate)).toBeHidden();
      await expect(page.getByRole("link", { name: text.create })).toBeHidden();
      await expect(page.getByRole("button", { name: text.chooseWorkspace })).toBeVisible();
    });

    test("offers a user in no workspace their invitations and creation", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const invitee = await createUserWithPermission(request, "workspaces:create");
      const workspace = await createWorkspace(request, owner, "Atlas");
      await inviteToWorkspace(request, workspace, owner, invitee.email);
      await page.goto("/login");
      await submitSignInForm(page, invitee, text);

      const workspaces = page.getByRole("region", { name: text.myWorkspaces });
      await expect(workspaces.getByText(text.howToCreate)).toBeVisible();
      await expect(workspaces.getByRole("link", { name: text.create })).toHaveCount(1);
      const received = page.getByRole("region", { name: text.received });
      await received.getByRole("button", { name: `${text.accept}: Atlas` }).click();
      await expect(
        page.getByRole("button", { name: text.openWorkspace("Atlas"), exact: true }),
      ).toBeVisible();

      await page.goto("/");
      await expect(workspaces.getByRole("listitem")).toHaveText(["Atlas"]);
      await expect(page.getByText(text.whatItIs)).toBeHidden();
      await expect(workspaces.getByRole("link", { name: text.create })).toBeVisible();
    });

    test("takes the open page away once a former member returns to it", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      await addMember(request, workspace, owner, member);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, member, text);
      await expect(page.getByRole("region", { name: text.allMembers })).toContainText(owner.email);

      await leaveTab(page);
      await removeMember(request, workspace, owner, member);
      await returnToTab(page);

      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(page.getByText(owner.email)).toBeHidden();
      await expect(page.getByText("Atlas")).toBeHidden();
      await expect(page.getByRole("button", { name: text.chooseWorkspace })).toBeVisible();
      const cached = await readCache(page);
      expect(cached).not.toContain(owner.email);
      expect(cached).not.toContain(workspace.id);

      await page.goto(`/${workspace.slug}`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(page.getByText("Atlas")).toBeHidden();
    });

    test("follows a former address to a page below the current one", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      const currentSlug = uniqueSlug();
      await changeWorkspace(request, workspace, owner, { name: "Borealis", slug: currentSlug });
      const requestedIds = recordWorkspaceIds(page);

      await page.goto(`/${workspace.slug}/members?from=bookmark#main-content`);
      await submitSignInForm(page, owner, text);

      await expect(page).toHaveURL(`/${currentSlug}/members?from=bookmark#main-content`);
      await expect(page.getByRole("region", { name: text.allMembers })).toContainText(owner.email);
      await expect(
        page.getByRole("button", { name: text.openWorkspace("Borealis"), exact: true }),
      ).toBeVisible();
      await page.reload();
      await expect(page.getByRole("region", { name: text.allMembers })).toContainText(owner.email);
      await expect(page).toHaveURL(`/${currentSlug}/members?from=bookmark#main-content`);
      expect([...requestedIds]).toEqual([workspace.id]);

      await page.goto(`/${workspace.slug}`);
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${currentSlug}`);
    });
  });
}

test("takes the workspace away when a former member goes on to its next page", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, member);
  await expect(page.getByRole("region", { name: "All members" })).toContainText(owner.email);
  await removeMember(request, workspace, owner, member);

  // The page of the workspace itself asks the API about nothing else.
  await breadcrumb(page, "Atlas").click();

  await expect(page.getByRole("heading", { name: ENGLISH.unavailable })).toBeVisible();
  await expect(page.getByText("Atlas")).toBeHidden();
});

test("shows a rename to a member who returns to the tab", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  const currentSlug = uniqueSlug();
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();

  await leaveTab(page);
  await changeWorkspace(request, workspace, owner, { name: "Borealis", slug: currentSlug });
  await returnToTab(page);

  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Workspace: Borealis", exact: true }),
  ).toBeVisible();
  await expect(page).toHaveURL(`/${currentSlug}`);
});

for (const { failure, respond } of [
  { failure: "gets no answer", respond: (route: Route) => route.abort() },
  { failure: "gets a server error", respond: (route: Route) => route.fulfill({ status: 502 }) },
]) {
  test(`keeps the page when a check of the access ${failure}`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner, "Atlas");
    const addressUrl = `${apiUrl}/api/v1/workspace-addresses/${workspace.slug}`;
    await page.goto(`/${workspace.slug}/settings`);
    await submitSignInForm(page, owner);
    const name = page.getByRole("textbox", { name: "Name" });
    await name.fill("Unsaved name");
    await page.route(addressUrl, respond);

    await leaveTab(page);
    const check = page.waitForRequest(addressUrl);
    await returnToTab(page);
    await check;
    // The next check is sent only by the next return, so this one has been dealt with.
    await page.unroute(addressUrl);
    await leaveTab(page);
    const nextCheck = page.waitForResponse(addressUrl);
    await returnToTab(page);
    await (await nextCheck).finished();

    await expect(name).toHaveValue("Unsaved name");
    await expect(breadcrumb(page, "Atlas")).toBeVisible();
  });
}

test("checks the access once for each return and each page", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  await page.goto(`/${workspace.slug}/members`);
  await submitSignInForm(page, owner);
  await expect(page.getByRole("region", { name: "All members" })).toContainText(owner.email);
  const addressUrl = `${apiUrl}/api/v1/workspace-addresses/${workspace.slug}`;
  const checks = recordRequests(page, "GET", addressUrl);

  await leaveTab(page);
  const returnCheck = page.waitForResponse(addressUrl);
  await returnToTab(page);
  await (await returnCheck).finished();
  expect(checks).toHaveLength(1);

  const pageCheck = page.waitForResponse(addressUrl);
  await breadcrumb(page, "Atlas").click();
  await (await pageCheck).finished();
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  expect(checks).toHaveLength(2);

  // Outside the workspace there is nothing to check.
  await page.getByRole("link", { name: "Web application" }).click();
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await leaveTab(page);
  const sessionCheck = page.waitForResponse(PROFILE_URL);
  await returnToTab(page);
  await (await sessionCheck).finished();
  expect(checks).toHaveLength(2);
});

test("drops an answer about the first workspace that arrives after the switch", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, member, "Borealis");
  await addMember(request, atlas, owner, member);
  await page.goto(`/${atlas.slug}`);
  await submitSignInForm(page, member);
  const atlasMembersUrl = `${apiUrl}/api/v1/workspaces/${atlas.id}/members?page=1&limit=20`;
  const held = await holdAnswer(page, atlasMembersUrl);
  await page.getByRole("link", { name: "Members" }).click();
  await held.answered;

  await switchTo(page, "Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await page.getByRole("link", { name: "Members" }).click();
  const members = page.getByRole("region", { name: "All members" });
  await expect(members.getByRole("listitem")).toHaveCount(1);
  const lateAnswer = page.waitForResponse(atlasMembersUrl);
  held.release();
  await (await lateAnswer).finished();

  await expect(members.getByRole("listitem")).toHaveCount(1);
  await expect(members).toContainText(member.email);
  await expect(page.getByText(owner.email)).toBeHidden();
  await expect(page).toHaveURL(`/${borealis.slug}/members`);
  const cached = await readCache(page);
  expect(cached).not.toContain(owner.email);
  expect(cached).not.toContain(atlas.id);
});

test("goes back and forward between workspaces", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const other = await createUser(request, ["user"]);
  const atlas = await createWorkspace(request, owner, "Atlas");
  const borealis = await createWorkspace(request, other, "Borealis");
  await addMember(request, borealis, other, owner);
  await page.goto(`/${atlas.slug}/members`);
  await submitSignInForm(page, owner);
  const members = page.getByRole("region", { name: "All members" });
  await expect(members.getByRole("listitem")).toHaveCount(1);
  await switchTo(page, "Borealis");
  await page.getByRole("link", { name: "Members" }).click();
  await expect(members.getByRole("listitem")).toHaveCount(2);
  expect(await readCache(page)).not.toContain(atlas.id);

  await page.goBack();
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await page.goBack();
  await expect(page).toHaveURL(`/${atlas.slug}/members`);
  await expect(page.getByRole("button", { name: "Workspace: Atlas", exact: true })).toBeVisible();
  await expect(members.getByRole("listitem")).toHaveCount(1);
  await expect(page.getByText(other.email)).toBeHidden();
  const cached = await readCache(page);
  expect(cached).not.toContain(other.email);
  expect(cached).not.toContain(borealis.id);

  await page.goForward();
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await page.goForward();
  await expect(page).toHaveURL(`/${borealis.slug}/members`);
  await expect(
    page.getByRole("button", { name: "Workspace: Borealis", exact: true }),
  ).toBeVisible();
  await expect(members.getByRole("listitem")).toHaveCount(2);
});

test("lists each workspace after a creation, a join, a rename and a departure", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const creator = await createUserWithPermission(request, "workspaces:create");
  const atlas = await createWorkspace(request, owner, "Atlas");
  await page.goto("/login");
  await submitSignInForm(page, creator);
  const switcher = await openSwitcher(page);
  await expect(switcher.getByText(ENGLISH.noWorkspaces)).toBeVisible();

  await page.getByRole("main").getByRole("link", { name: "Create workspace" }).click();
  await page.getByLabel("Name", { exact: true }).fill("Borealis");
  await page.getByRole("textbox", { name: "Address" }).fill(uniqueSlug());
  await page.getByRole("button", { name: "Create workspace" }).click();
  await expect(
    page.getByRole("button", { name: "Workspace: Borealis", exact: true }),
  ).toBeVisible();
  await openSwitcher(page);
  await expect(switcher.getByRole("listitem")).toHaveText(["Borealis"]);

  await inviteToWorkspace(request, atlas, owner, creator.email);
  await page.getByRole("link", { name: "Web application" }).click();
  await page.getByRole("button", { name: "Accept: Atlas" }).click();
  await expect(page.getByRole("button", { name: "Workspace: Atlas", exact: true })).toBeVisible();
  await openSwitcher(page);
  await expect(switcher.getByRole("listitem")).toHaveText(["Atlas", "Borealis"]);

  await switcher.getByRole("link", { name: "Borealis" }).click();
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await page.getByLabel("Name", { exact: true }).fill("Aurora");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("button", { name: "Workspace: Aurora", exact: true })).toBeVisible();
  await openSwitcher(page);
  await expect(switcher.getByRole("listitem")).toHaveText(["Atlas", "Aurora"]);

  await switcher.getByRole("link", { name: "Atlas" }).click();
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  await page.getByRole("link", { name: "Members" }).click();
  await page.getByRole("button", { name: "Leave workspace" }).click();
  await page
    .getByRole("group", { name: "Leave Atlas?" })
    .getByRole("button", { name: "Leave workspace" })
    .click();
  await expect(page.getByRole("button", { name: "Choose a workspace" })).toBeVisible();
  await openSwitcher(page);
  await expect(switcher.getByRole("listitem")).toHaveText(["Aurora"]);
});

test("reaches a workspace that is not on the first page of the list", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  await createWorkspaces(request, owner, 20);
  const last = await createWorkspace(request, owner, "Zephyr");
  await page.goto("/login");
  await submitSignInForm(page, owner);
  const switcher = await openSwitcher(page);
  await expect(switcher.getByRole("listitem")).toHaveCount(20);
  await expect(switcher.getByRole("link", { name: "Zephyr" })).toBeHidden();

  await switcher.getByRole("button", { name: "Next" }).click();
  await switcher.getByRole("link", { name: "Zephyr" }).click();

  await expect(page.getByRole("heading", { name: "Zephyr" })).toBeVisible();
  await expect(page).toHaveURL(`/${last.slug}`);
});

test("gives a member of another workspace nothing for a foreign ID", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const outsider = await createUser(request, ["user"]);
  const foreign = await createWorkspace(request, owner, "Atlas");
  const own = await createWorkspace(request, outsider, "Borealis");
  await page.goto(`/${own.slug}`);
  await submitSignInForm(page, outsider);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();

  const answers = await page.evaluate(async (workspaceId) => {
    const { $api } = window.useNuxtApp();
    const params = { path: { workspaceId } };
    const results = await Promise.all([
      $api.GET("/api/v1/workspaces/{workspaceId}", { params }),
      $api.GET("/api/v1/workspaces/{workspaceId}/members", { params }),
      $api.GET("/api/v1/workspaces/{workspaceId}/invitations", { params }),
    ]);
    return results.map(({ data, error, response }) => ({
      status: response.status,
      errorCode: error?.errorCode,
      data,
    }));
  }, foreign.id);

  expect(answers).toEqual([
    { status: 404, errorCode: "NOT_FOUND" },
    { status: 404, errorCode: "NOT_FOUND" },
    { status: 404, errorCode: "NOT_FOUND" },
  ]);
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
});
