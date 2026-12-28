import { readFile } from "node:fs/promises";

import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import { apiUrl, storageUrl } from "./environment";
import type { WorkItem, WorkPlace } from "./itemLifecycle";

type Attachments = components["schemas"]["v1Attachments"];

/** A file as Playwright gives it to the page. */
export interface ChosenFile {
  name: string;
  mimeType: string;
  buffer: Buffer;
}

/** Every request that sends the bytes of a file to the object storage. */
export const TRANSFERS = `${storageUrl}/**`;

export function textFile(name: string, content = "Known bytes"): ChosenFile {
  return { name, mimeType: "text/plain", buffer: Buffer.from(content) };
}

/** What the section of the attachments says in each language. */
export const ATTACHMENT_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "Attachments",
    history: "History",
    none: "No files yet.",
    choose: "Choose files",
    uploads: "Uploads",
    by: "Attached by Grace Hopper",
    attached: (name: string) => `Attached: ${name}`,
    cancelled: (name: string) => `Not attached: ${name}`,
    entry: "attached a file",
    largest: "Up to 100 MB per file",
    typeRefused: "Files of this type cannot be attached here.",
    tooLarge: "This file is larger than 100 MB.",
    noRoom: "This file does not fit into the 8 bytes that are left in the workspace.",
    interrupted: "The transfer was interrupted. Check your connection and try again.",
    unknown:
      "No answer arrived, so it is not known whether the file is attached. Trying again never attaches it twice.",
    quotaExceeded: "The workspace does not have enough room left for this file.",
    expired: "The upload took too long and has ended. Try again to start it anew.",
    outage: "The storage for files does not answer. Try again later.",
    saving: (name: string) => `The browser is saving ${name}.`,
    allowedTypes: "Allowed types",
    itemGone: "This work item is not available",
    leaveQuestion: "Leave without saving?",
    stay: "Keep editing",
    leave: "Leave work item",
    cancel: "Cancel",
    retry: "Try again",
    dismiss: "Dismiss",
    download: "Download",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Lampiran",
    history: "Riwayat",
    none: "Belum ada berkas.",
    choose: "Pilih berkas",
    uploads: "Unggahan",
    by: "Dilampirkan oleh Grace Hopper",
    attached: (name: string) => `Dilampirkan: ${name}`,
    cancelled: (name: string) => `Tidak dilampirkan: ${name}`,
    entry: "melampirkan berkas",
    largest: "Maksimal 100 MB per berkas",
    typeRefused: "Berkas dengan jenis ini tidak dapat dilampirkan di sini.",
    tooLarge: "Berkas ini lebih besar dari 100 MB.",
    noRoom: "Berkas ini tidak muat dalam sisa 8 byte di ruang kerja.",
    interrupted: "Pengiriman terputus. Periksa koneksi Anda, lalu coba lagi.",
    unknown:
      "Tidak ada jawaban, jadi belum diketahui apakah berkas ini sudah dilampirkan. Mencoba lagi tidak akan melampirkannya dua kali.",
    quotaExceeded: "Ruang kerja tidak lagi memiliki cukup ruang untuk berkas ini.",
    expired: "Unggahan terlalu lama dan sudah berakhir. Coba lagi untuk memulainya dari awal.",
    outage: "Penyimpanan berkas tidak menjawab. Coba lagi nanti.",
    saving: (name: string) => `Peramban sedang menyimpan ${name}.`,
    allowedTypes: "Jenis yang diizinkan",
    itemGone: "Item kerja ini tidak tersedia",
    leaveQuestion: "Tinggalkan halaman tanpa menyimpan?",
    stay: "Lanjutkan mengedit",
    leave: "Tinggalkan item kerja",
    cancel: "Batalkan",
    retry: "Coba lagi",
    dismiss: "Tutup",
    download: "Unduh",
  },
] as const;

export const [ENGLISH] = ATTACHMENT_LANGUAGES;
type Text = (typeof ATTACHMENT_LANGUAGES)[number];

/** The section of the open work item, and its parts. */
export function attachmentsOf(page: Page, text: Text = ENGLISH) {
  const section = page.getByRole("region", { name: text.title });
  return {
    section,
    files: section.getByRole("list", { name: text.title }).getByRole("listitem"),
    uploads: section.getByRole("list", { name: text.uploads }).getByRole("listitem"),
    choose: section.getByRole("button", { name: text.choose }),
    downloadOf: (name: string) =>
      section.getByRole("button", { name: `${text.download}: ${name}`, exact: true }),
    /** The entries in the history that say that somebody attached a file. */
    entries: page
      .getByRole("region", { name: text.history })
      .getByRole("listitem")
      .filter({ hasText: text.entry }),
  };
}

/** Chooses the files with the dialog of the browser. */
export async function chooseFiles(
  page: Page,
  choose: Locator,
  files: ChosenFile[] | string[],
): Promise<void> {
  const chooser = page.waitForEvent("filechooser");
  await choose.click();
  await (await chooser).setFiles(files);
}

/** Drops the files on `target`, as from a window of the operating system. */
export async function dropFiles(page: Page, target: Locator, files: ChosenFile[]): Promise<void> {
  const contents = files.map(({ name, mimeType, buffer }) => ({
    name,
    mimeType,
    text: buffer.toString("utf8"),
  }));
  const dataTransfer = await page.evaluateHandle((dropped) => {
    const transfer = new DataTransfer();
    for (const { name, mimeType, text } of dropped) {
      transfer.items.add(new File([text], name, { type: mimeType }));
    }
    return transfer;
  }, contents);
  await target.dispatchEvent("dragenter", { dataTransfer });
  await target.dispatchEvent("dragover", { dataTransfer });
  await target.dispatchEvent("drop", { dataTransfer });
}

/** Clicks the button and returns the name and the bytes that the browser saved. */
export async function saveFile(
  page: Page,
  button: Locator,
): Promise<{ name: string; bytes: Buffer }> {
  const saving = page.waitForEvent("download");
  await button.click();
  const download = await saving;
  return { name: download.suggestedFilename(), bytes: await readFile(await download.path()) };
}

function attachmentsUrl({ workspace }: WorkPlace, item: WorkItem): string {
  return `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${item.id}/attachments`;
}

/** What the API reports to the owner of the workspace about the files of the work item. */
export async function readAttachments(
  request: APIRequestContext,
  place: WorkPlace,
  item: WorkItem,
): Promise<Attachments> {
  return asUser(request, place.owner, async (headers) => {
    const list = await request.get(attachmentsUrl(place, item), { headers });
    expect(list.status()).toBe(200);
    return list.json();
  });
}

/** Attaches a text file through the API, as the owner of the workspace. */
export async function attachFile(
  request: APIRequestContext,
  place: WorkPlace,
  item: WorkItem,
  { name, mimeType, buffer }: ChosenFile,
): Promise<void> {
  await asUser(request, place.owner, async (headers) => {
    const url = attachmentsUrl(place, item);
    const data = { name, contentType: mimeType, sizeBytes: buffer.length };
    const reservation = await request.post(url, { headers, data });
    expect(reservation.status()).toBe(201);
    const link: components["schemas"]["v1AttachmentUpload"] = await reservation.json();
    const transfer = await request.put(link.url, { headers: link.headers, data: buffer });
    expect(transfer.status()).toBe(200);
    const confirmation = await request.post(`${url}/${link.id}/confirmation`, { headers });
    expect(confirmation.status()).toBe(200);
  });
}

/** Cancels an upload of the owner of the workspace, as from another tab. */
export async function cancelElsewhere(
  request: APIRequestContext,
  place: WorkPlace,
  item: WorkItem,
  attachmentId: string,
): Promise<void> {
  await asUser(request, place.owner, async (headers) => {
    const url = `${attachmentsUrl(place, item)}/${attachmentId}`;
    expect((await request.delete(url, { headers })).status()).toBe(204);
  });
}

/** Changes what the API says about the limits. Without `limits`, the installation has no object storage. */
export async function replaceLimits(
  page: Page,
  limits?: Partial<Attachments["limits"]>,
): Promise<void> {
  await page.route(/\/attachments$/, async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const response = await route.fetch();
    const answer: Attachments = await response.json();
    const json = { ...answer, limits: limits && { ...answer.limits, ...limits } };
    return route.fulfill({ response, json });
  });
}

/** Keeps the bytes of files from the storage until `release` is called. */
export async function holdTransfers(page: Page): Promise<{ count(): number; release(): void }> {
  const released = Promise.withResolvers<void>();
  let count = 0;
  await page.route(TRANSFERS, async (route) => {
    count += 1;
    await released.promise;
    // The page may have cancelled the request meanwhile.
    await route.continue().catch(() => undefined);
  });
  return { count: () => count, release: released.resolve };
}

/** Notes each request of the page that reserves room, sends bytes or completes a file, in their order. */
export function watchUploads(page: Page): string[] {
  const seen: string[] = [];
  page.on("request", (sent) => {
    const { pathname } = new URL(sent.url());
    if (sent.method() === "PUT" && sent.url().startsWith(storageUrl)) seen.push("transfer");
    if (sent.method() !== "POST") return;
    if (pathname.endsWith("/attachments")) seen.push("reservation");
    if (pathname.endsWith("/upload-link")) seen.push("link");
    if (pathname.endsWith("/confirmation")) seen.push("confirmation");
  });
  return seen;
}
