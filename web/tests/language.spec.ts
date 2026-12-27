import { expect, test } from "@playwright/test";

import { newAccount } from "./support/accounts";
import { waitForMailedLink } from "./support/mail";

// The dashboards in both languages are in dashboards.spec.ts.

test("changes the language at once and remembers it", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Language").selectOption("Bahasa Indonesia");

  await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
  await expect(page).toHaveTitle("Masuk - Web application");
  await expect(page.locator("html")).toHaveAttribute("lang", "id");

  await page.reload();
  await expect(page.getByRole("heading", { name: "Masuk" })).toBeVisible();
  await page.getByLabel("Bahasa").selectOption("English");
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
});

test("names the chosen language in every request to the API", async ({ page }) => {
  const languages: string[] = [];
  page.on("request", async (request) => {
    if (!request.url().includes("/api/v1/")) return;
    languages.push((await request.allHeaders())["accept-language"] ?? "none");
  });

  // The page restores the session and asks who may register, through both clients.
  await page.goto("/register");
  await expect(page.getByLabel("Name")).toBeVisible();
  await expect.poll(() => languages).toEqual(["en", "en"]);

  await page.getByLabel("Language").selectOption("Bahasa Indonesia");
  await page.getByRole("button", { name: "Buat akun" }).click();
  await expect(page.getByLabel("Nama")).toHaveAccessibleDescription("Masukkan nama Anda.");
  await expect.poll(() => languages).toEqual(["en", "en", "id"]);
});

test.describe("with a browser in a language without a translation", () => {
  test.use({ locale: "fr-FR" });

  test("starts in English", async ({ page }) => {
    await page.goto("/login");

    await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  });
});

test.describe("in Bahasa Indonesia", () => {
  test.use({ locale: "id-ID" });

  test("registers, verifies through a newly requested link and signs in", async ({
    page,
    request,
  }) => {
    const account = newAccount();
    const main = page.getByRole("main");
    const name = page.getByLabel("Nama");
    const email = page.getByLabel("Email");
    const password = page.getByLabel("Kata sandi");

    await page.goto("/register");
    await email.fill("bukan-email");
    await page.getByRole("button", { name: "Buat akun" }).click();
    await expect(name).toHaveAccessibleDescription("Masukkan nama Anda.");
    await expect(email).toHaveAccessibleDescription(
      "Masukkan alamat email yang valid, misalnya nama@example.com.",
    );
    await expect(password).toHaveAccessibleDescription(
      "Pilih kata sandi sepanjang 8 sampai 128 karakter.",
    );

    await name.fill(account.name);
    await email.fill(account.email);
    await password.fill(account.password);
    await page.getByRole("button", { name: "Buat akun" }).click();
    await expect(main.getByRole("status")).toContainText("Akun Anda sudah dibuat.");
    const firstLink = await waitForMailedLink(request, account.email, "/verify-email");

    await email.fill(account.email);
    await password.fill(account.password);
    await page.getByRole("button", { name: "Masuk" }).click();
    await expect(main.getByRole("alert")).toContainText("Verifikasi alamat email Anda dahulu.");
    await page.getByRole("button", { name: "Kirim tautan baru" }).click();
    await expect(main).toContainText(`Jika ${account.email} masih perlu diverifikasi`);

    await page.goto(await waitForMailedLink(request, account.email, "/verify-email", firstLink));
    await page.getByRole("button", { name: "Verifikasi alamat email" }).click();
    await expect(main.getByRole("status")).toContainText("Alamat email Anda sudah diverifikasi.");

    await email.fill(account.email);
    await password.fill(account.password);
    await page.getByRole("button", { name: "Masuk" }).click();
    await expect(
      page.getByRole("region", { name: "Profil Anda" }).getByRole("definition"),
    ).toHaveText(["Grace Hopper", account.email, "Ya", "user", /\d{4}$/]);
  });

  test("explains password recovery and its failures", async ({ page }) => {
    const main = page.getByRole("main");
    await page.goto("/forgot-password");
    await page.getByLabel("Email").fill("siapa-saja@example.test");

    await page.route("**/api/v1/auth/password/forgot", (route) => route.abort());
    await page.getByRole("button", { name: "Kirim tautan" }).click();
    await expect(main.getByRole("alert")).toHaveText(
      "Server tidak dapat dihubungi. Periksa koneksi Anda, lalu coba lagi.",
    );
    await page.unroute("**/api/v1/auth/password/forgot");
    await page.getByRole("button", { name: "Kirim tautan" }).click();
    await expect(page.getByRole("heading", { name: "Periksa email Anda" })).toBeFocused();

    await page.goto("/reset-password?token=not-a-real-token");
    await page.getByLabel("Kata sandi baru").fill("second-password");
    await page.getByRole("button", { name: "Simpan kata sandi baru" }).click();
    await expect(
      page.getByRole("heading", { name: "Tautan ini tidak berlaku lagi" }),
    ).toBeFocused();
  });

  test("says that a page does not exist", async ({ page }) => {
    // An address of one part could be a workspace, which only its members may learn.
    await page.goto("/no-such-page/at-all");

    await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
  });
});
