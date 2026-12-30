import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "Outgoing webhooks",
    url: "Receiver URL",
    group: "Status changes",
    project: "Project",
    status: "Destination status",
    add: "Add receiver",
    save: "I saved the key",
    history: "Event history",
    pending: "Pending",
    rotate: "Rotate key",
    disable: "Disable receiver",
    disabled: "Disabled",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Webhook keluar",
    url: "URL penerima",
    group: "Perubahan status",
    project: "Proyek",
    status: "Status tujuan",
    add: "Tambah penerima",
    save: "Saya sudah menyimpan kunci",
    history: "Riwayat peristiwa",
    pending: "Menunggu",
    rotate: "Ganti kunci",
    disable: "Nonaktifkan penerima",
    disabled: "Nonaktif",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("filters a receiver and cancels pending events", async ({ page, request }) => {
      const owner = await createUser(request, ["user"], "Ari Wijaya");
      const workspace = await createWorkspace(request, owner);
      await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Atlas", "ATL");
        const item = await planner.createItem(project, "Do not include this title");
        await page.goto(`/${workspace.slug}/members`);
        await submitSignInForm(page, owner, text);
        await page.getByRole("link", { name: text.title }).click();
        await page.getByLabel(text.url).fill("http://127.0.0.1:9512/receive");
        await page.getByRole("checkbox", { name: text.group }).check();
        await page
          .getByRole("combobox", { name: text.project, exact: true })
          .selectOption({ label: "Atlas" });
        await page.getByRole("combobox", { name: text.status }).selectOption({ label: "Done" });
        const button = (name: string) => page.getByRole("button", { name, exact: true });
        await button(text.add).click();
        await button(text.save).click();
        await planner.finishItem(item.key);
        await button(text.history).click();
        await expect(page.getByText(text.pending, { exact: true })).toBeVisible();
        await expect(page.getByText("Do not include this title")).toHaveCount(0);
        for (const label of [text.rotate, text.disable]) {
          await button(label + ": http://127.0.0.1:9512").click();
          await button(label).click();
          if (label === text.rotate) await button(text.save).click();
        }
        await expect(page.getByText(text.disabled, { exact: true }).first()).toBeVisible();
        await expect(page.getByText(text.pending, { exact: true })).toHaveCount(0);
      });
    });
  });
}
