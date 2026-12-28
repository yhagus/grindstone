import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { createUser, replaceRoles } from "./support/accounts";
import { openUserMenu } from "./support/dashboards";
import { PHONE } from "./support/navigation";
import {
  navigationUrl,
  PREFERENCES_URL,
  readNavigation,
  readPreferences,
  saveNavigation,
  savePreferences,
} from "./support/preferences";
import { endPagesSilently, leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { addMember, createWorkspace, transferOwnership } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    chooseStaff: "Staff dashboard",
    administrator: "Administrator dashboard",
    switchToAdministrator: "Switch to Administrator",
    switchToStaff: "Switch to Staff",
    sidebar: "Sidebar",
    wider: "Wider sidebar",
    favorites: "Favorites",
    members: "Members",
    addMembers: "Add Members to favorites",
    unsaved: "Your latest choices are not saved yet. They still apply here.",
    changedElsewhere:
      "Your account has a different setting by now. Try again to keep your choice, or go back to the saved setting.",
    tryAgain: "Try again",
    useSaved: "Use the saved setting",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    chooseStaff: "Dasbor Staf",
    administrator: "Dasbor Administrator",
    switchToAdministrator: "Beralih ke Administrator",
    switchToStaff: "Beralih ke Staf",
    sidebar: "Bilah sisi",
    wider: "Perlebar bilah sisi",
    favorites: "Favorit",
    members: "Anggota",
    addMembers: "Tambahkan Anggota ke favorit",
    unsaved: "Pilihan terbaru Anda belum tersimpan. Pilihan itu tetap berlaku di sini.",
    changedElsewhere:
      "Akun Anda kini memiliki pengaturan lain. Coba lagi untuk mempertahankan pilihan Anda, atau kembali ke pengaturan yang tersimpan.",
    tryAgain: "Coba lagi",
    useSaved: "Pakai yang tersimpan",
  },
] as const;

/** Lets the page read settings but not save them, until the route is removed. */
async function failSaves(page: Page, url: string): Promise<void> {
  await page.route(url, (route) =>
    route.request().method() === "PATCH" ? route.abort() : route.fallback(),
  );
}

/** Lists the answers of the API to every save from now on, by their status. */
function recordSaves(page: Page): number[] {
  const statuses: number[] = [];
  page.on("response", (response) => {
    if (response.request().method() === "PATCH") statuses.push(response.status());
  });
  return statuses;
}

/** Expects that not even leaving the tab, which saves at once, sends a change. */
async function expectNoSave(page: Page, saves: number[]): Promise<void> {
  await leaveTab(page);
  await returnToTab(page);
  // An answer to a save would be here before the one to this later request.
  await page.evaluate(() => window.useNuxtApp().$api.GET("/api/v1/auth/me"));
  expect(saves).toEqual([]);
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("keeps a change to a workspace sidebar until Staff is active again", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user", "admin"]);
      const workspace = await createWorkspace(request, owner);
      const saves = recordSaves(page);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      await page.getByRole("button", { name: text.chooseStaff }).click();
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      await failSaves(page, navigationUrl(workspace.id));
      await page.getByRole("button", { name: text.wider }).click();
      const notice = page.getByRole("alert");
      await expect(notice).toContainText(text.unsaved);
      await page.unroute(navigationUrl(workspace.id));

      await openUserMenu(page);
      await page.getByRole("button", { name: text.switchToAdministrator }).click();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(notice).toHaveCount(0);
      await expectNoSave(page, saves);

      await openUserMenu(page);
      await page.getByRole("button", { name: text.switchToStaff }).click();
      await expect(page.getByRole("heading", { name: text.chooseStaff })).toBeVisible();
      await expect.poll(() => saves).toEqual([200]);
      await expect(notice).toHaveCount(0);
      // With one identity left, the account needs no choice elsewhere.
      await replaceRoles(request, owner, ["user"]);
      expect((await readNavigation(request, owner, workspace.id)).sidebarWidth).toBe(336);
    });

    test("lets the user keep a preference that changed elsewhere", async ({ page, request }) => {
      await endPagesSilently(page);
      const account = await createUser(request, ["user"]);
      await page.goto("/login");
      await submitSignInForm(page, account, text);
      await expect(page.getByRole("heading", { name: text.chooseStaff })).toBeVisible();
      await failSaves(page, PREFERENCES_URL);
      await openUserMenu(page);
      await page.getByRole("button", { name: /^(Preferences|Preferensi)$/ }).click();
      await page.getByRole("radio", { name: /^(Dark|Gelap)$/ }).click();
      await expect(page.getByRole("dialog").getByRole("alert")).toContainText(text.unsaved);
      await savePreferences(request, account, { theme: "system" });
      await page.unroute(PREFERENCES_URL);

      // The second reload finds what the first one did, so nothing was settled in between.
      const notice = page.getByRole("alert");
      for (let reload = 1; reload <= 2; reload++) {
        await page.reload();
        await expect(notice).toContainText(text.unsaved);
        await expect(notice).toContainText(text.changedElsewhere);
        await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      }
      expect((await readPreferences(request, account)).theme).toBe("system");
      await page.setViewportSize(PHONE);
      expect(await notice.evaluate((box) => box.scrollWidth - box.clientWidth)).toBe(0);

      await notice.getByRole("button", { name: text.tryAgain }).click();
      await expect(notice).toHaveCount(0);
      await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
      expect((await readPreferences(request, account)).theme).toBe("dark");
    });

    test("lets the user go back to the sidebar that is saved", async ({ page, request }) => {
      await endPagesSilently(page);
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
      const edge = page.getByRole("separator");
      await expect(edge).toHaveAttribute("aria-valuenow", "316");
      await failSaves(page, navigationUrl(workspace.id));
      await edge.press("End");
      await page.getByRole("button", { name: text.addMembers }).click();
      const notice = page.getByRole("alert");
      await expect(notice).toContainText(text.unsaved);
      await saveNavigation(request, owner, workspace.id, {
        sidebarWidth: 300,
        favorites: [{ type: "destination", id: "home" }],
      });
      await page.unroute(navigationUrl(workspace.id));

      await page.reload();
      await expect(notice).toContainText(text.changedElsewhere);
      await expect(edge).toHaveAttribute("aria-valuenow", "480");
      const favorites = page.getByRole("list", { name: text.favorites }).getByRole("link");
      await expect(favorites).toHaveText([text.members]);

      await notice.getByRole("button", { name: text.useSaved }).click();
      await expect(notice).toHaveCount(0);
      await expect(edge).toHaveAttribute("aria-valuenow", "300");
      await expect(favorites).not.toHaveText([text.members]);
      await page.reload();
      await expect(edge).toHaveAttribute("aria-valuenow", "300");
      await expect(notice).toHaveCount(0);
      expect(await readNavigation(request, owner, workspace.id)).toMatchObject({
        sidebarWidth: 300,
        favorites: [{ type: "destination", id: "home" }],
      });
    });
  });
}

test("sends a change that the user makes just before the switch only as Staff", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user", "admin"]);
  const workspace = await createWorkspace(request, owner);
  const saves = recordSaves(page);
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  await page.getByRole("button", { name: "Staff dashboard" }).click();
  await expect(page.getByRole("heading", { name: "Atlas" })).toBeVisible();
  // Nothing is sent before the switch, however slow this test is.
  await failSaves(page, navigationUrl(workspace.id));
  await openUserMenu(page);
  await page.keyboard.press("ControlOrMeta+B");
  await page.getByRole("button", { name: "Switch to Administrator" }).click();
  await expect(page.getByRole("heading", { name: "Administrator dashboard" })).toBeVisible();
  await page.unroute(navigationUrl(workspace.id));
  await expectNoSave(page, saves);
  await page.reload();
  await expect(page.getByRole("heading", { name: "Administrator dashboard" })).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);

  await openUserMenu(page);
  await page.getByRole("button", { name: "Switch to Staff" }).click();
  await page.getByRole("main").getByRole("link", { name: "Atlas" }).click();
  await expect.poll(() => saves).toEqual([200]);
  await replaceRoles(request, owner, ["user"]);
  expect((await readNavigation(request, owner, workspace.id)).collapsed).toBe(true);
});

test("keeps the rest of the favorites when the user may no longer open one", async ({
  page,
  request,
}) => {
  await endPagesSilently(page);
  const owner = await createUser(request, ["user"]);
  const successor = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, successor);
  await saveNavigation(request, owner, workspace.id, {
    favorites: [{ type: "destination", id: "settings" }],
  });
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const favorites = page.getByRole("list", { name: "Favorites" }).getByRole("link");
  await expect(favorites).toHaveText(["Settings"]);
  await failSaves(page, navigationUrl(workspace.id));
  await page.getByRole("button", { name: "Add Members to favorites" }).click();
  const notice = page.getByRole("alert");
  await expect(notice).toBeVisible();
  await transferOwnership(request, workspace, owner, successor);
  await page.unroute(navigationUrl(workspace.id));

  await page.reload();
  await expect(notice).toContainText("Your account has a different setting by now.");
  await expect(favorites).toHaveText(["Members"]);
  await notice.getByRole("button", { name: "Try again" }).click();

  await expect(notice).toHaveCount(0);
  await expect(favorites).toHaveText(["Members"]);
  expect((await readNavigation(request, owner, workspace.id)).favorites).toEqual([
    { type: "destination", id: "members" },
  ]);
});
