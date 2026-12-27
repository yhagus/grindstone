import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openUserMenu } from "./support/dashboards";
import { apiUrl } from "./support/environment";
import { holdAnswer } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  breadcrumb,
  createUserWithPermission,
  createWorkspace,
  ENGLISH,
  LANGUAGES,
  uniqueSlug,
} from "./support/workspaces";

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("creates a workspace that its Administrator cannot open", async ({
      page,
      request,
      browser,
    }) => {
      const creator = await createUser(request, ["admin", "user"]);
      const owner = await createUser(request, ["user"]);
      const slug = uniqueSlug();
      // The list is by name, so this one is on its first page.
      const name = `0 Atlas ${slug}`;
      await page.goto("/login");
      await submitSignInForm(page, creator, text);
      await page.getByRole("button", { name: text.administrator }).click();
      await page
        .getByRole("navigation", { name: text.navigation })
        .getByRole("list", { name: text.organization })
        .getByRole("link", { name: text.workspaces })
        .click();
      await expect(page).toHaveURL("/admin/workspaces");

      await page.getByLabel(text.name, { exact: true }).fill(name);
      await page.getByRole("textbox", { name: text.address }).fill(slug);
      await page.getByLabel(text.searchLabel).fill(owner.email);
      await page.getByRole("button", { name: text.search }).click();
      await page.getByRole("button", { name: `${text.choose}: ${owner.email}` }).click();
      await page.getByRole("button", { name: text.create }).click();

      await expect(page.getByText(text.createdFor(name, owner.email))).toBeVisible();
      const row = page
        .getByRole("region", { name: text.allWorkspaces })
        .getByRole("listitem")
        .filter({ hasText: name });
      await expect(row).toContainText(`/${slug}`);
      await expect(row).toContainText(owner.email);

      await openUserMenu(page);
      await page.getByRole("button", { name: text.switchToStaff }).click();
      await expect(page.getByText(text.noWorkspaces)).toBeVisible();
      await page.goto(`/${slug}`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
      await expect(page.getByText(text.unavailableDetail)).toBeVisible();
      await expect(page.getByRole("main")).not.toContainText(name);

      const elsewhere = await (await browser.newContext()).newPage();
      await elsewhere.goto(`/${slug}`);
      await submitSignInForm(elsewhere, owner, text);
      await expect(elsewhere.getByRole("heading", { name })).toBeVisible();
      await expect(elsewhere).toHaveURL(`/${slug}`);
      await elsewhere.context().close();
    });

    test("lets Staff with the grant create a workspace of their own", async ({ page, request }) => {
      const slug = uniqueSlug();
      await page.goto("/login");
      await submitSignInForm(
        page,
        await createUserWithPermission(request, "workspaces:create"),
        text,
      );
      await page.getByRole("main").getByRole("link", { name: text.create }).click();
      await expect(page).toHaveURL("/workspaces/new");

      await page.getByLabel(text.name, { exact: true }).fill("Borealis");
      await page.getByRole("textbox", { name: text.address }).fill(slug);
      await page.getByRole("button", { name: text.create }).click();

      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${slug}`);
      await page.goto("/");
      await page
        .getByRole("region", { name: text.myWorkspaces })
        .getByRole("link", { name: "Borealis" })
        .click();
      await expect(page).toHaveURL(`/${slug}`);
    });

    test("lets Staff with the grant create a workspace for somebody else", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const slug = uniqueSlug();
      await page.goto("/login?redirect=/workspaces/new");
      await submitSignInForm(
        page,
        await createUserWithPermission(request, "workspaces:create"),
        text,
      );

      await page.getByLabel(text.name, { exact: true }).fill("Borealis");
      await page.getByRole("textbox", { name: text.address }).fill(slug);
      await page.getByLabel(text.ownerEmail).fill(owner.email);
      await page.getByRole("button", { name: text.create }).click();

      await expect(page.getByText(text.createdFor("Borealis", owner.email))).toBeVisible();
      await expect(page).toHaveURL("/workspaces/new");
      await page.goto(`/${slug}`);
      await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
    });

    test("refuses Staff without the grant", async ({ page, request }) => {
      await page.goto("/login");
      await submitSignInForm(page, await createUser(request, ["user"]), text);
      await expect(page.getByText(text.noWorkspaces)).toBeVisible();
      await expect(page.getByRole("link", { name: text.create })).toBeHidden();

      await page.goto("/workspaces/new");
      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.notPermitted);
      await expect(page.getByRole("textbox", { name: text.address })).toBeHidden();

      const refusal = await page.evaluate(async (slug) => {
        const { error, response } = await window
          .useNuxtApp()
          .$api.POST("/api/v1/workspaces", { body: { name: "Refused", slug } });
        return [response.status, error?.errorCode];
      }, uniqueSlug());
      expect(refusal).toEqual([403, "AUTH_FORBIDDEN"]);
    });

    test("keeps the former address after a rename", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const renamed = uniqueSlug();
      await page.goto(`/${workspace.slug}/settings`);
      await submitSignInForm(page, owner, text);

      await page.getByLabel(text.name, { exact: true }).fill("Borealis");
      await page.getByRole("textbox", { name: text.address }).fill(renamed);
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.saved)).toBeVisible();
      await expect(page).toHaveURL(`/${renamed}/settings`);
      await expect(breadcrumb(page, "Borealis")).toBeVisible();

      await page.goto(`/${workspace.slug}?from=bookmark#main-content`);
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${renamed}?from=bookmark#main-content`);
      const id = await page.evaluate(async (slug) => {
        const { data } = await window
          .useNuxtApp()
          .$api.GET("/api/v1/workspace-addresses/{slug}", { params: { path: { slug } } });
        return data?.id;
      }, workspace.slug);
      expect(id).toBe(workspace.id);
    });

    test("explains a refused field beside it", async ({ page, request }) => {
      const taken = await createWorkspace(request, await createUser(request, ["user"]));
      const ineligible = await createUser(request, ["admin"]);
      await page.goto("/login?redirect=/workspaces/new");
      await submitSignInForm(
        page,
        await createUserWithPermission(request, "workspaces:create"),
        text,
      );
      const address = page.getByRole("textbox", { name: text.address });
      const create = page.getByRole("button", { name: text.create });

      await address.fill("Atlas Team");
      await create.click();
      await expect(page.getByLabel(text.name, { exact: true })).toHaveAccessibleDescription(
        text.nameInvalid,
      );
      await expect(address).toHaveAccessibleDescription(text.addressInvalid);

      await page.getByLabel(text.name, { exact: true }).fill("Atlas");
      await address.fill("admin");
      await create.click();
      await expect(address).toHaveAccessibleDescription(text.addressReserved);
      await expect(address).toBeFocused();

      await address.fill(taken.slug);
      await create.click();
      await expect(address).toHaveAccessibleDescription(text.addressTaken);

      await address.fill(uniqueSlug());
      await page.getByLabel(text.ownerEmail).fill(ineligible.email);
      await create.click();
      await expect(page.getByLabel(text.ownerEmail)).toHaveAccessibleDescription(
        text.ownerIneligible,
      );
    });

    test("asks an Administrator for the owner", async ({ page, request }) => {
      await page.goto("/login?redirect=/admin/workspaces");
      await submitSignInForm(page, await createUser(request, ["admin"]), text);
      await page.getByLabel(text.name, { exact: true }).fill("Atlas");
      await page.getByRole("textbox", { name: text.address }).fill(uniqueSlug());
      await page.getByRole("button", { name: text.create }).click();

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.ownerRequired);
    });

    test("takes the owner's address from an Administrator who cannot search for users", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const slug = uniqueSlug();
      // The list is by name, so this one is on its first page.
      const name = `0 Atlas ${slug}`;
      await page.goto("/login?redirect=/admin/workspaces");
      await submitSignInForm(
        page,
        await createUserWithPermission(request, "workspaces:create", "workspaces:read"),
        text,
      );
      await page.getByLabel(text.name, { exact: true }).fill(name);
      await page.getByRole("textbox", { name: text.address }).fill(slug);
      await page.getByLabel(text.searchLabel).fill(owner.name);
      await page.getByRole("button", { name: text.search }).click();

      const ownerEmail = page.getByLabel(text.requiredOwnerEmail);
      await expect(ownerEmail).toBeFocused();
      await expect(ownerEmail).toHaveAccessibleDescription(text.searchForbidden);
      await expect(page.getByLabel(text.searchLabel)).toBeHidden();
      await expect(page.getByLabel(text.name, { exact: true })).toHaveValue(name);

      await page.getByRole("button", { name: text.create }).click();
      await expect(ownerEmail).toHaveAccessibleDescription(text.emailInvalid);
      await ownerEmail.fill(owner.email);
      await page.getByRole("button", { name: text.create }).click();

      await expect(page.getByText(text.createdFor(name, owner.email))).toBeVisible();
      await expect(ownerEmail).toHaveValue("");
      await expect(
        page.getByRole("region", { name: text.allWorkspaces }).getByRole("listitem").filter({
          hasText: name,
        }),
      ).toContainText(owner.email);
    });

    test("refuses an Administrator without the permission", async ({ page, request }) => {
      await page.goto("/login?redirect=/admin/workspaces");
      await submitSignInForm(page, await createUserWithPermission(request, "settings:read"), text);
      const list = page.getByRole("region", { name: text.allWorkspaces });
      await expect(list.getByRole("alert")).toHaveText(text.forbidden);

      await page.getByLabel(text.name, { exact: true }).fill("Atlas");
      await page.getByRole("textbox", { name: text.address }).fill(uniqueSlug());
      await page.getByRole("button", { name: text.create }).click();
      const form = page.getByRole("region", { name: text.createTitle });
      await expect(form.getByRole("alert")).toHaveText(text.forbidden);
    });
  });
}

test("tells a visitor nothing about an address without a workspace", async ({ page, request }) => {
  await page.goto("/no-such-workspace");
  await submitSignInForm(page, await createUser(request, ["user"]));
  const unavailable = page.getByRole("heading", { name: ENGLISH.unavailable });
  await expect(unavailable).toBeVisible();
  await expect(page).toHaveURL("/no-such-workspace");

  // The API refuses an address that no workspace can have.
  await page.goto("/no--workspace");
  await expect(unavailable).toBeVisible();
});

test("shows nothing of the previous workspace in the next one", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const first = await createWorkspace(request, owner);
  const second = await createWorkspace(request, owner);
  await page.goto(`/${first.slug}/settings`);
  await submitSignInForm(page, owner);
  const address = page.getByRole("textbox", { name: ENGLISH.address });
  await expect(address).toHaveValue(first.slug);
  const answer = await holdAnswer(page, `${apiUrl}/api/v1/workspace-addresses/${second.slug}`);

  await page.evaluate(async (path) => {
    await window.useNuxtApp().$router.push(path);
  }, `/${second.slug}/settings`);
  await answer.answered;
  await expect(page.getByText("Loading the workspace")).toBeVisible();
  await expect(address).toBeHidden();

  answer.release();
  await expect(address).toHaveValue(second.slug);
});

test("fits a narrow screen", async ({ page, request }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  const creator = await createUserWithPermission(request, "workspaces:create");
  const workspace = await createWorkspace(request, creator);
  await page.goto("/login");
  await submitSignInForm(page, creator);
  await expect(page.getByRole("heading", { name: ENGLISH.staff })).toBeVisible();

  for (const path of [
    "/",
    "/workspaces/new",
    `/${workspace.slug}/members`,
    `/${workspace.slug}/settings`,
  ]) {
    await page.goto(path);
    await expect(
      page
        .getByRole("link", { name: "Atlas" })
        .or(page.getByRole("textbox", { name: ENGLISH.address }))
        .first(),
    ).toBeVisible();
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow, path).toBe(0);
  }
});
