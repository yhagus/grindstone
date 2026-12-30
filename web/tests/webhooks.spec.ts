import { expect, test } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMember, createWorkspace } from "./support/workspaces";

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
    blocked: "Destination blocked",
    refresh: "Refresh",
    redeliver: "Redeliver",
    manual: "Manual",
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
    blocked: "Tujuan diblokir",
    refresh: "Muat ulang",
    redeliver: "Kirim ulang",
    manual: "Manual",
    rotate: "Ganti kunci",
    disable: "Nonaktifkan penerima",
    disabled: "Nonaktif",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("reviews blocked attempts and redelivers one event", async ({ page, request }) => {
      const owner = await createUser(request, ["user"], "Ari Wijaya");
      const workspace = await createWorkspace(request, owner);
      const member = await createUser(request, ["user"], "Ayu Putri");
      await addMember(request, workspace, owner, member);
      await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Atlas", "ATL");
        const item = await planner.createItem(project, "Do not include this title");
        await page.goto(`/${workspace.slug}/members`);
        await submitSignInForm(page, owner, text);
        await page.getByRole("link", { name: text.title }).click();
        await page.getByLabel(text.url).fill("https://127.0.0.1/receive");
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
        const attempts = page.getByText(text.blocked, { exact: true });
        await expect
          .poll(
            async () => {
              await button(text.refresh).click();
              return attempts.count();
            },
            { timeout: 15000 },
          )
          .toBe(1);
        const retry = page.getByRole("button", { name: new RegExp("^" + text.redeliver + ":") });
        await retry.click();
        const delivery = page.waitForRequest("**/redeliver");
        await button(text.redeliver).click();
        const deliveryPath = new URL((await delivery).url()).pathname;
        await asUser(request, member, async (headers) => {
          const denied = await request.post(apiUrl + deliveryPath, { headers });
          expect(denied.status()).toBe(403);
        });
        await expect
          .poll(
            async () => {
              await button(text.refresh).click();
              return attempts.count();
            },
            { timeout: 15000 },
          )
          .toBe(2);
        await expect(page.getByText(text.manual, { exact: true })).toBeVisible();
        await expect(page.getByText("/receive", { exact: false })).toHaveCount(0);
        await expect(page.getByText("Do not include this title")).toHaveCount(0);
        for (const label of [text.rotate, text.disable]) {
          await button(label + ": https://127.0.0.1").click();
          await button(label).click();
          if (label === text.rotate) await button(text.save).click();
        }
        await expect(page.getByText(text.disabled, { exact: true }).first()).toBeVisible();
        await expect(retry).toHaveCount(0);
        await expect(attempts).toHaveCount(2);
      });
    });
  });
}
