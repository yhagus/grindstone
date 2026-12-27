import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { holdAnswer, leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  changeWorkspace,
  createWorkspace,
  ENGLISH,
  LANGUAGES,
  readWorkspace,
  uniqueSlug,
} from "./support/workspaces";

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("keeps a rename from elsewhere when the owner returns and saves", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      const newSlug = uniqueSlug();
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      const name = page.getByLabel(text.name, { exact: true });
      await expect(name).toHaveValue("Atlas");

      await leaveTab(page);
      await changeWorkspace(request, workspace, owner, { name: "Borealis" });
      await returnToTab(page);
      await expect(name).toHaveValue("Borealis");
      await page.getByRole("textbox", { name: text.address }).fill(newSlug);
      await page.getByRole("button", { name: text.save }).click();

      await expect(page.getByText(text.saved)).toBeVisible();
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      expect(await readWorkspace(request, workspace, owner)).toEqual({
        name: "Borealis",
        slug: newSlug,
      });
    });

    test("refuses an edit that a change from elsewhere overtook", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner, "Atlas");
      const currentSlug = uniqueSlug();
      await page.goto(`/${workspace.slug}`);
      await submitSignInForm(page, owner, text);
      const name = page.getByLabel(text.name, { exact: true });
      const address = page.getByRole("textbox", { name: text.address });
      const save = page.getByRole("button", { name: text.save });
      await name.fill("Aurora");

      await leaveTab(page);
      await changeWorkspace(request, workspace, owner, { name: "Borealis", slug: currentSlug });
      await returnToTab(page);
      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(name).toHaveValue("Aurora");
      await expect(address).toHaveValue(workspace.slug);

      await save.click();
      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.changedMeanwhile);
      await expect(name).toHaveValue("Borealis");
      await expect(address).toHaveValue(currentSlug);
      expect(await readWorkspace(request, workspace, owner)).toEqual({
        name: "Borealis",
        slug: currentSlug,
      });

      await name.fill("Aurora");
      await save.click();
      await expect(page.getByText(text.saved)).toBeVisible();
      await expect(page.getByRole("heading", { name: "Aurora" })).toBeVisible();
    });
  });
}

test("shows a change that the page had not noticed before the save", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  const currentSlug = uniqueSlug();
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const name = page.getByLabel("Name", { exact: true });
  await name.fill("Aurora");
  await changeWorkspace(request, workspace, owner, { name: "Borealis", slug: currentSlug });

  await page.getByRole("button", { name: "Save changes" }).click();

  await expect(page.getByRole("main").getByRole("alert")).toHaveText(ENGLISH.changedMeanwhile);
  await expect(name).toHaveValue("Borealis");
  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expect(page).toHaveURL(`/${currentSlug}`);
});

test("keeps the edit when the current values cannot be loaded", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  const workspaceUrl = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const name = page.getByLabel("Name", { exact: true });
  const save = page.getByRole("button", { name: "Save changes" });
  await name.fill("Aurora");
  await changeWorkspace(request, workspace, owner, { name: "Borealis" });
  await page.route(workspaceUrl, (route) =>
    route.request().method() === "GET" ? route.abort() : route.continue(),
  );

  await save.click();
  const alert = page.getByRole("main").getByRole("alert");
  await expect(alert).toHaveText(
    "The server could not be reached. Check your connection and try again.",
  );
  await expect(name).toHaveValue("Aurora");

  await page.unroute(workspaceUrl);
  await save.click();
  await expect(alert).toHaveText(ENGLISH.changedMeanwhile);
  await expect(name).toHaveValue("Borealis");
});

test("keeps what the owner types while a save is on its way", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner, "Atlas");
  await page.goto(`/${workspace.slug}`);
  await submitSignInForm(page, owner);
  const name = page.getByLabel("Name", { exact: true });
  const save = page.getByRole("button", { name: "Save changes" });
  await name.fill("Borealis");
  const answer = await holdAnswer(page, `${apiUrl}/api/v1/workspaces/${workspace.id}`);
  await save.click();
  await answer.answered;

  await name.fill("Aurora");
  answer.release();

  await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
  await expect(name).toHaveValue("Aurora");
  await save.click();
  await expect(page.getByRole("heading", { name: "Aurora" })).toBeVisible();
});
