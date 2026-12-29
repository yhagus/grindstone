import { expect } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

/** What the editor of descriptions says in each language. */
export const RICH_TEXT_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    description: "Description",
    title: "Title",
    toolbar: "Formatting",
    heading1: "Heading 1",
    heading2: "Heading 2",
    bold: "Bold",
    bulletList: "Bulleted list",
    link: "Link",
    address: "Address",
    apply: "Apply",
    invalidAddress: "Enter an address that starts with http://, https:// or mailto:.",
    mention: "Mention somebody",
    people: "People to mention",
    nobody: "Nobody found",
    attach: "Refer to an attachment",
    files: "Attachments to refer to",
    someone: "someone",
    file: "file",
    download: (name: string) => `Download ${name}`,
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    description: "Deskripsi",
    title: "Judul",
    toolbar: "Pemformatan",
    heading1: "Judul 1",
    heading2: "Judul 2",
    bold: "Tebal",
    bulletList: "Daftar berpoin",
    link: "Tautan",
    address: "Alamat",
    apply: "Terapkan",
    invalidAddress: "Masukkan alamat yang diawali dengan http://, https://, atau mailto:.",
    mention: "Sebut seseorang",
    people: "Orang yang dapat disebut",
    nobody: "Tidak ada yang ditemukan",
    attach: "Rujuk lampiran",
    files: "Lampiran yang dapat dirujuk",
    someone: "seseorang",
    file: "berkas",
    download: (name: string) => `Unduh ${name}`,
  },
] as const;

export const [ENGLISH] = RICH_TEXT_LANGUAGES;
export type RichTextText = (typeof RICH_TEXT_LANGUAGES)[number];

/** The editor of the description in `place`, such as a page or a dialog, and its parts. */
export function descriptionOf(place: Page | Locator, text: RichTextText = ENGLISH) {
  const toolbar = place.getByRole("toolbar", { name: text.toolbar });
  return {
    editor: place.getByRole("textbox", { name: text.description, exact: true }),
    toolbar,
    control: (name: string) => toolbar.getByRole("button", { name, exact: true }),
  };
}

/** Replaces the whole description, one paragraph for each of `paragraphs`. */
export async function fillDescription(
  place: Page | Locator,
  paragraphs: readonly string[],
  text: RichTextText = ENGLISH,
): Promise<void> {
  const { editor } = descriptionOf(place, text);
  await editor.press("ControlOrMeta+a");
  await editor.press("Delete");
  for (const [index, paragraph] of paragraphs.entries()) {
    if (index > 0) await editor.press("Enter");
    await editor.pressSequentially(paragraph);
  }
}

/** Leaves the description, which saves it, and waits for that. */
export async function saveDescription(page: Page, text: RichTextText = ENGLISH): Promise<void> {
  const saving = page.waitForResponse(
    (answer) => answer.request().method() === "PATCH" && answer.url().includes("/work-items/"),
  );
  await page.getByRole("textbox", { name: text.title, exact: true }).focus();
  expect((await saving).status()).toBe(200);
}
