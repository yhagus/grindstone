import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "Service accounts",
    name: "Account name",
    action: "Read projects",
    issue: "Create service account",
    secret: "Token secret",
    hide: "I saved the token",
    never: "Never used",
    revoke: "Revoke token: Release tracker",
    confirm: "Revoke token",
    revoked: "Revoked",
    success: "Succeeded",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Akun layanan",
    name: "Nama akun",
    action: "Baca proyek",
    issue: "Buat akun layanan",
    secret: "Rahasia token",
    hide: "Saya sudah menyimpan token",
    never: "Belum pernah digunakan",
    revoke: "Cabut token: Release tracker",
    confirm: "Cabut token",
    revoked: "Dicabut",
    success: "Berhasil",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("issues a service account, checks activity and revokes it", async ({ page, request }) => {
      const user = await createUser(request, ["user"], "Ari Wijaya");
      const workspace = await createWorkspace(request, user);
      await page.goto(`/${workspace.slug}/members`);
      await submitSignInForm(page, user, text);
      await page.getByRole("link", { name: text.title }).click();
      await page.getByLabel(text.name).fill("Release tracker");
      await page.getByLabel(text.action).check();
      await page.getByRole("checkbox", { name: "Member", exact: true }).click();
      await page.getByRole("button", { name: text.issue }).click();
      const secret = await page.getByLabel(text.secret).inputValue();
      await page.getByRole("button", { name: text.hide }).click();
      await expect(page.getByLabel(text.secret)).toHaveCount(0);
      await expect(page.getByText(text.never)).toBeVisible();
      const identifier = page.getByRole("listitem").getByText(/^[0-9a-f]{8}-[0-9a-f-]{27}$/);
      await expect(identifier).toBeVisible();
      const id = await identifier.innerText();
      const read = () =>
        request.get(`${apiUrl}/api/v1/workspaces/${workspace.id}/projects`, {
          headers: { Authorization: `Bearer ${secret}` },
        });
      expect((await read()).status()).toBe(200);
      await page.reload();
      await expect(page.getByText(id)).toBeVisible();
      await expect(page.getByText(text.success)).toBeVisible();
      await expect(page.getByText("ListProjects")).toBeVisible();
      await expect(page.getByText(text.never)).toHaveCount(0);
      await expect(page.getByLabel(text.secret)).toHaveCount(0);
      await page.getByRole("button", { name: text.revoke, exact: true }).click();
      await page.getByRole("button", { name: text.confirm, exact: true }).click();
      await expect(page.getByText(text.revoked, { exact: true })).toBeVisible();
      expect((await read()).status()).toBe(401);
    });
  });
}
