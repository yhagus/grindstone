import { expect, test } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import { COMMAND_LANGUAGES, openCommands, runCommand } from "./support/commands";
import { apiUrl } from "./support/environment";
import { planWork } from "./support/projects";
import { closePage, createPublishingPlace, pathOf } from "./support/publications";
import { changeWorkItem } from "./support/workItems";
import { addMemberWith, assignRoles } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

for (const text of COMMAND_LANGUAGES) {
  test.describe(`Workspace search in ${text.locale}`, () => {
    test("brings the selected member into view", async ({ browser, request }) => {
      const owner = await createUser(request, ["user"]);
      const nadya = await createUser(request, ["user"], "Nadya Rahma");
      const workspace = await createWorkspace(request, owner);
      await addMemberWith(request, workspace, owner, nadya, ["work_item.view"]);
      const { page } = await openLive(browser, owner, `/${workspace.slug}`, text);
      const palette = await openCommands(page, text);
      await palette.getByRole("combobox").fill("Nadya Rah");
      await expect(palette.getByRole("option", { name: /Nadya Rahma/ })).toBeVisible();
      await page.keyboard.press("Enter");
      await expect(page).toHaveURL(/\/members\?.*position=2/);
      const current = page.getByRole("main").locator('[aria-current="true"]');
      await expect(current).toContainText("Nadya Rahma");
      await expect(current).toBeInViewport();
      await page.context().close();
    });

    test("opens moved work by its old key, checks recent entries and switches the search boundary", async ({
      browser,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const reader = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      const other = await createWorkspace(request, reader, "Borealis");
      await addMemberWith(request, workspace, owner, reader, ["folder.view", "work_item.view"]);
      await planWork(request, workspace, owner, async (work) => {
        const old = await work.createProject("Original", "OLD");
        const current = await work.createProject("Next", "NEW");
        await work.createItem(old, "Rencana peluncuran");
        await work.moveItem("OLD-1", current);
      });

      const { page } = await openLive(browser, reader, `/${workspace.slug}`, text);
      const palette = await openCommands(page, text);
      const input = palette.getByRole("combobox");
      await input.fill("OLD-1");
      const option = palette.getByRole("option", { name: /NEW-1.*Rencana peluncuran/ });
      await expect(option).toHaveAttribute("data-highlighted", /.*/);
      await input.press("Enter");
      await expect(page).toHaveURL(`/${workspace.slug}/work-items/NEW-1`);
      await changeWorkItem(request, workspace, owner, "NEW-1", { title: "Updated release" });

      await openCommands(page, text);
      const updated = palette.getByRole("option", { name: /NEW-1.*Updated release/ });
      await expect(updated).toBeVisible();
      await expect(option).toHaveCount(0);
      await input.press("Home");
      await expect(updated).toHaveAttribute("data-highlighted", /.*/);
      await input.press("ArrowDown");
      await expect(updated).not.toHaveAttribute("data-highlighted", /.*/);
      await input.press("ArrowUp");
      await expect(updated).toHaveAttribute("data-highlighted", /.*/);
      await input.press("Escape");
      await runCommand(page, text.switchToBorealis, text);
      await expect(page).toHaveURL(`/${other.slug}`);
      await openCommands(page, text);
      await expect(updated).toHaveCount(0);
      await input.fill("OLD-1");
      await expect(palette.getByText(/No command matches|Tidak ada perintah/)).toBeVisible();
      await expect(palette.getByRole("option")).toHaveCount(0);
      await input.press("Escape");

      await page.goto(`/${workspace.slug}`);
      await openCommands(page, text);
      await input.fill("Updated rel");
      await expect(updated).toBeVisible();
      await assignRoles(request, workspace, owner, reader, []);
      await expect(updated).toHaveCount(0);
      await input.fill("OLD-1");
      await expect(palette.getByText(/No command matches|Tidak ada perintah/)).toBeVisible();
      await expect(palette.getByRole("option")).toHaveCount(0);
      await page.context().close();
    });

    test("removes a page title and its Indonesian excerpt as soon as its audience changes", async ({
      browser,
      request,
    }) => {
      const place = await createPublishingPlace(request);
      const { page: writer } = await openLive(
        browser,
        place.owner,
        pathOf(place, place.page),
        text,
      );
      const field = writer.getByRole("textbox", { name: /^(Text of the page|Teks halaman)$/ });
      await field.click();
      await writer.keyboard.insertText("Keputusan rapat hari ini");
      await expect(field).toContainText("Keputusan rapat hari ini");
      await expect(writer.getByText(/^\s*(Saved|Tersimpan)\s*$/)).toBeVisible();
      await writer.context().close();

      const { page } = await openLive(browser, place.member, `/${place.workspace.slug}`, text);
      // Saving confirms the edit. The worker extracts the text for both searches afterwards.
      await asUser(request, place.member, async (headers) => {
        const pages = `${apiUrl}/api/v1/workspaces/${place.workspace.id}/pages`;
        await expect
          .poll(
            async () => {
              const response = await request.get(pages, {
                headers,
                params: { query: "Keputusan" },
              });
              expect(response.status()).toBe(200);
              return response.json();
            },
            { timeout: 15_000 },
          )
          .toMatchObject({ total: 1, items: [{ title: "Release notes" }] });
      });

      const palette = await openCommands(page, text);
      const input = palette.getByRole("combobox");
      await input.fill("rapat hari");
      const result = palette.getByRole("option", { name: /Release notes/ });
      await expect(result).toContainText("Keputusan rapat hari ini");
      await input.press("Enter");
      await expect(page).toHaveURL(pathOf(place, place.page));
      await openCommands(page, text);
      await expect(result).toBeVisible();
      await expect(palette).not.toContainText("Keputusan");
      await input.fill("rapat hari");
      await expect(result).toContainText("Keputusan rapat hari ini");
      await closePage(request, place, place.page);
      await expect(result).toHaveCount(0);
      await expect(palette.getByText(/No command matches|Tidak ada perintah/)).toBeVisible();
      await expect(palette).not.toContainText("Keputusan");
      const recent = page.waitForResponse(
        (response) =>
          response.url().endsWith(`/workspaces/${place.workspace.id}/search`) &&
          response.request().method() === "POST",
      );
      await input.clear();
      expect(await (await recent).json()).toEqual({ total: 0, results: [] });
      await expect(result).toHaveCount(0);
      await input.fill("Release not");
      await expect(palette.getByText(/No command matches|Tidak ada perintah/)).toBeVisible();
      await expect(palette.getByText("Release notes")).toHaveCount(0);
      await input.fill("rapat hari");
      await expect(palette.getByText(/No command matches|Tidak ada perintah/)).toBeVisible();
      await expect(palette).not.toContainText("Keputusan");
      await page.context().close();
    });
  });
}
