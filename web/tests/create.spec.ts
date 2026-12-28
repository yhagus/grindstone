import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { PHONE } from "./support/navigation";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith } from "./support/workspaceRoles";
import { createUserWithPermission, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    navigation: "Staff navigation",
    menu: "Menu",
    create: "Create",
    project: "Project",
    workspace: "Workspace",
    createTitle: "Create a workspace",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Navigasi Staf",
    menu: "Menu",
    create: "Buat",
    project: "Proyek",
    workspace: "Ruang kerja",
    createTitle: "Buat ruang kerja baru",
  },
] as const;

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("creates a workspace from the top bar of another one", async ({ page, request }) => {
      const owner = await createUserWithPermission(request, "workspaces:create");
      const { slug } = await createWorkspace(request, owner);
      await page.goto(`/${slug}`);
      await submitSignInForm(page, owner, text);
      const header = page.getByRole("banner");
      const create = header.getByRole("button", { name: text.create, exact: true });
      const entries = header.getByRole("list", { name: text.create }).getByRole("link");
      const workspace = entries.filter({ hasText: text.workspace });

      await create.press("Enter");
      await expect(entries).toHaveText([text.project, text.workspace]);
      await page.keyboard.press("Tab");
      await expect(entries.first()).toBeFocused();
      await page.keyboard.press("Tab");
      await expect(workspace).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(entries).toHaveCount(0);
      await expect(create).toBeFocused();

      await create.click();
      await workspace.click();
      await expect(page).toHaveURL("/workspaces/new");
      await expect(page.getByRole("heading", { name: text.createTitle })).toBeVisible();
      await expect(entries).toHaveCount(0);
    });

    test.describe("by touch on a phone", () => {
      test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

      test("creates a workspace from the drawer", async ({ page, request }) => {
        const owner = await createUserWithPermission(request, "workspaces:create");
        const { slug } = await createWorkspace(request, owner);
        await page.goto(`/${slug}`);
        await submitSignInForm(page, owner, text);
        await page.getByRole("button", { name: text.menu }).tap();
        const drawer = page.getByRole("dialog", { name: text.navigation });

        const entries = drawer.getByRole("list", { name: text.create }).getByRole("link");
        await expect(entries).toHaveText([text.project, text.workspace]);
        await entries.filter({ hasText: text.workspace }).tap();

        await expect(page).toHaveURL("/workspaces/new");
        await expect(drawer).toBeHidden();
      });
    });
  });
}

test("offers no creation to those who may create nothing", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMemberWith(request, workspace, owner, member, ["workspace.update"]);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, member);
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Settings", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Create", exact: true })).toHaveCount(0);

  await page.setViewportSize(PHONE);
  await page.getByRole("button", { name: "Menu" }).click();
  const drawer = page.getByRole("dialog", { name: "Staff navigation" });
  await expect(drawer.getByRole("link", { name: "Settings", exact: true })).toBeVisible();
  await expect(drawer.getByRole("list", { name: "Create" })).toHaveCount(0);
});

for (const theme of ["light", "dark"] as const) {
  test(`stays readable and in the bar in the ${theme} theme`, async ({ page, request }) => {
    await page.emulateMedia({ colorScheme: theme });
    const owner = await createUserWithPermission(request, "workspaces:create");
    const { slug } = await createWorkspace(request, owner, "Atlas with a long name for its bar");
    await page.setViewportSize({ width: 768, height: 800 });
    await page.goto(`/${slug}`);
    await submitSignInForm(page, owner);
    await page.getByRole("button", { name: "Create", exact: true }).press("Enter");
    await expect(page.getByRole("banner").getByRole("link", { name: "Workspace" })).toBeVisible();
    expect(await findFaintParts(page, "header")).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(768);
    const switcher = page.getByRole("navigation", { name: "Workspace switcher" });
    expect((await switcher.boundingBox())?.width).toBeGreaterThan(120);
    // On two lines, the name of the application is 48 pixels high.
    const start = page.getByRole("banner").getByRole("link", { name: "Web application" });
    expect((await start.boundingBox())?.height).toBeLessThan(48);
  });
}
