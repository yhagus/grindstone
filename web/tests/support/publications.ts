import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asAdministrator, asUser, createUser, findUserId } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl, webUrl } from "./environment";
import { createWorkplace } from "./workItems";
import { assignRoles, readRole } from "./workspaceRoles";
import { addMember, createWorkspace } from "./workspaces";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
type PageView = Schemas["v1PageView"];

/** A PNG image of one pixel. */
const IMAGE = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

const SETTINGS_URL = `${apiUrl}/api/v1/settings/public-sharing`;

/** Turns public sharing on or off as the administrator. Only specs in `tests/public-sharing` may do this. */
export async function setPublicSharing(
  request: APIRequestContext,
  enabled: boolean,
): Promise<void> {
  await asAdministrator(request, async (headers) => {
    const change = await request.put(SETTINGS_URL, { headers, data: { enabled } });
    expect(change.status()).toBe(200);
  });
}

/** How many publications the installation has. Other specs leave theirs behind. */
export async function countPublications(request: APIRequestContext): Promise<number> {
  return asAdministrator(request, async (headers) => {
    const settings = await request.get(SETTINGS_URL, { headers });
    expect(settings.status()).toBe(200);
    const { publicationCount }: Schemas["v1PublicSharing"] = await settings.json();
    return publicationCount;
  });
}

/** The least distance in pixels between what a dialog says about itself and what follows. */
const LEAST_DIALOG_GAP = 16;

/** Expects that the first heading in `dialog` keeps its distance from the description above it. */
export async function expectSpaceBelowDescription(dialog: Locator): Promise<void> {
  const description = await dialog.locator("[data-slot=dialog-description]").boundingBox();
  const heading = await dialog.getByRole("heading", { level: 3 }).first().boundingBox();
  if (!description || !heading) throw new Error("The dialog has no description or no heading.");
  const gap = heading.y - (description.y + description.height);
  expect(gap).toBeGreaterThanOrEqual(LEAST_DIALOG_GAP);
}

/** A page that names what its readers must not learn, in the project of a workspace with a member. */
export interface PublishingPlace {
  workspace: Workspace;
  owner: Account;
  /** Somebody with the role Member, which does not let them publish. */
  member: Account;
  projectId: string;
  /** "Release notes", which shows notes.txt and the image plan.png. It also has salaries.txt, which is not in its text. */
  page: PageView;
  /** "Launch budget", below that page. */
  subpage: PageView;
  /** What the owner pastes into the page: its files and links to the neighbors. */
  html: string;
}

/** Prepares the page through the API. `writeText()` gives it its text. */
export async function createPublishingPlace(request: APIRequestContext): Promise<PublishingPlace> {
  const owner = await createUser(request, ["user"], "Ada Lovelace");
  const member = await createUser(request, ["user"], "Grace Hopper");
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, member);
  const role = await readRole(request, workspace, owner, "Member");
  await assignRoles(request, workspace, owner, member, [role]);
  const { projectId } = await createWorkplace(request, workspace, owner, [], () => []);

  return asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
    async function create<Answer>(path: string, data: object): Promise<Answer> {
      const creation = await request.post(`${root}/${path}`, { headers, data });
      expect(creation.status(), await creation.text()).toBe(201);
      return creation.json();
    }
    async function attach(
      pageId: string,
      name: string,
      content: string | Buffer,
      contentType = "text/plain",
    ): Promise<string> {
      const link = await create<Schemas["v1AttachmentUpload"]>(`pages/${pageId}/attachments`, {
        name,
        contentType,
        sizeBytes: content.length,
      });
      const transfer = await request.put(link.url, { headers: link.headers, data: content });
      expect(transfer.status()).toBe(200);
      const url = `${root}/pages/${pageId}/attachments/${link.id}/confirmation`;
      expect((await request.post(url, { headers })).status()).toBe(200);
      return link.id;
    }

    const page = await create<PageView>("pages", {
      title: "Release notes",
      parentKind: "project",
      parentId: projectId,
    });
    const subpage = await create<PageView>("pages", {
      title: "Launch budget",
      parentKind: "page",
      parentId: page.id,
    });
    const notesId = await attach(page.id, "notes.txt", "Shown to everybody");
    await attach(page.id, "salaries.txt", "Shown to nobody");
    const imageId = await attach(page.id, "plan.png", IMAGE, "image/png");
    const html = [
      `<p>Version two is ready. See <span data-page-id="${subpage.id}">x</span>.</p>`,
      `<div data-page-file data-attachment="${notesId}"></div>`,
      `<div data-page-image data-attachment="${imageId}" data-alt="Plan of the release"></div>`,
    ].join("");
    return { workspace, owner, member, projectId, page, subpage, html };
  });
}

export function pathOf({ workspace }: PublishingPlace, page: PageView): string {
  return `/${workspace.slug}/pages/${page.id}`;
}

/** Pastes what the page is about into its text, which must be open and empty, and waits until it is saved. */
export async function writeText(page: Page, { html }: PublishingPlace): Promise<void> {
  const field = page.getByRole("textbox", { name: /^(Text of the page|Teks halaman)$/ });
  await field.click();
  await field.evaluate((element, pasted) => {
    const clipboardData = new DataTransfer();
    clipboardData.setData("text/html", pasted);
    const options = { clipboardData, bubbles: true, cancelable: true };
    element.dispatchEvent(new ClipboardEvent("paste", options));
  }, html);
  await expect(field).toContainText("Version two is ready.");
  await expect(field.getByRole("button", { name: /notes\.txt/ })).toBeVisible();
  await expect(page.getByText(/^\s*(Saved|Tersimpan)\s*$/)).toBeVisible();
}

/** Closes a page to everybody but its owner and, in a restricted one, `reader`, as its owner. */
export async function closePage(
  request: APIRequestContext,
  { workspace, owner }: PublishingPlace,
  { id }: PageView,
  reader?: Account,
): Promise<void> {
  const readerId =
    reader && (await asAdministrator(request, (headers) => findUserId(request, headers, reader)));
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/pages/${id}`;
    const { updatedAt }: PageView = await (await request.get(url, { headers })).json();
    const data = readerId
      ? {
          updatedAt,
          visibility: "restricted",
          people: [{ id: readerId, permissions: ["page.view"] }],
        }
      : { updatedAt, visibility: "private", people: [] };
    expect((await request.put(`${url}/sharing`, { headers, data })).status()).toBe(200);
  });
}

/** Publishes a page as the owner of the workspace, through the API, and returns its link. */
export async function publishPage(
  request: APIRequestContext,
  { workspace, owner }: PublishingPlace,
  { id }: PageView,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/pages/${id}/publish`;
    const publishing = await request.post(url, { headers });
    expect(publishing.status(), await publishing.text()).toBe(200);
    const { publication }: PageView = await publishing.json();
    return `${webUrl}/public/page#token=${publication.token}`;
  });
}

/** What "Public access" says in each language. */
export const PUBLICATION_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    more: "More actions for Release notes",
    action: "Public access",
    dialog: "Public access to Release notes",
    setting: "Allow public sharing",
    save: "Save changes",
    turnedOn: "Public sharing is on.",
    turnedOff: "Public sharing is off.",
    opens: (count: number) =>
      [
        "No link opens when you turn it on, because nothing is published.",
        "Turning it on opens 1 link that is published already.",
      ][count] ?? `Turning it on opens ${count} links that are published already.`,
    closes: (count: number) =>
      count === 1
        ? "Turning it off closes 1 open link at once. Nothing is withdrawn, so turning it on again opens them again."
        : `Turning it off closes ${count} open links at once. Nothing is withdrawn, so turning it on again opens them again.`,
    membersOnly: "Only members of this workspace who may open this page can read it.",
    switchedOff:
      "Public sharing is turned off for this installation. Only an administrator can turn it on.",
    noPermission:
      "Your roles do not let you publish pages here. Ask somebody who manages the project.",
    publish: "Publish",
    staysPrivate:
      "Pages below this one, comments and earlier versions stay private. People, pages and work items that the text mentions appear only as not available.",
    submitPublish: "Publish to everybody with the link",
    published: "It is published. Everybody with the link can read it now.",
    everybody: "Everybody who has the link can read this page, without signing in.",
    link: "Public link",
    badge: "Public. Show public access",
    badgeOff: "Public link off. Show public access",
    withdraw: "Withdraw",
    submitWithdraw: "Withdraw the link",
    withdrawn: "It is withdrawn. The link does not work any more.",
    history: "History",
    entries: ["Ada Lovelace withdrew the link", "Ada Lovelace published it"],
    unavailablePage: "page not available",
    notFound: "Nothing to read here",
    notDownloaded: "The file could not be downloaded. Try again.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    more: "Tindakan lain untuk Release notes",
    action: "Akses publik",
    dialog: "Akses publik ke Release notes",
    setting: "Izinkan berbagi ke publik",
    save: "Simpan perubahan",
    turnedOn: "Berbagi ke publik aktif.",
    turnedOff: "Berbagi ke publik nonaktif.",
    opens: (count: number) =>
      count === 0
        ? "Tidak ada tautan yang terbuka jika Anda mengaktifkannya, karena belum ada yang diterbitkan."
        : `Mengaktifkannya membuka ${count} tautan yang sudah diterbitkan.`,
    closes: (count: number) =>
      `Menonaktifkannya langsung menutup ${count} tautan yang terbuka. Tidak ada yang ditarik, jadi tautan itu terbuka lagi jika Anda mengaktifkannya kembali.`,
    membersOnly:
      "Hanya anggota ruang kerja ini yang boleh membuka halaman ini yang dapat membacanya.",
    switchedOff:
      "Berbagi ke publik dinonaktifkan untuk instalasi ini. Hanya administrator yang dapat mengaktifkannya.",
    noPermission:
      "Peran Anda tidak mengizinkan Anda menerbitkan halaman di sini. Tanyakan kepada orang yang mengelola proyek ini.",
    publish: "Terbitkan",
    staysPrivate:
      "Halaman di bawahnya, komentar, dan versi sebelumnya tetap pribadi. Orang, halaman, dan item kerja yang disebut dalam teks hanya tampil sebagai tidak tersedia.",
    submitPublish: "Terbitkan untuk semua yang memiliki tautan",
    published: "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat membacanya.",
    everybody: "Semua orang yang memiliki tautan dapat membaca halaman ini tanpa masuk.",
    link: "Tautan publik",
    badge: "Publik. Tampilkan akses publik",
    badgeOff: "Tautan publik nonaktif. Tampilkan akses publik",
    withdraw: "Tarik",
    submitWithdraw: "Tarik tautan",
    withdrawn: "Sudah ditarik. Tautannya tidak berfungsi lagi.",
    history: "Riwayat",
    entries: ["Ada Lovelace menarik tautannya", "Ada Lovelace menerbitkannya"],
    unavailablePage: "halaman tidak tersedia",
    notFound: "Tidak ada yang dapat dibaca di sini",
    notDownloaded: "Berkas tidak dapat diunduh. Coba lagi.",
  },
] as const;
export type PublicationText = (typeof PUBLICATION_LANGUAGES)[number];
const [ENGLISH] = PUBLICATION_LANGUAGES;

/** The dialog about who can read the page "Release notes" without an account. */
export function publicAccessOf(page: Page, text: PublicationText = ENGLISH) {
  const dialog = page.getByRole("dialog", { name: text.dialog });
  return {
    dialog,
    publish: dialog.getByRole("button", { name: text.publish, exact: true }),
    withdraw: dialog.getByRole("button", { name: text.withdraw, exact: true }),
    link: dialog.getByRole("textbox", { name: text.link }),
    history: dialog.getByRole("region", { name: text.history }).getByRole("listitem"),
    /** The page itself, marked for everybody who has it open. */
    badge: page.getByRole("button", { name: text.badge }),
  };
}

/** Opens that dialog from the menu of the open page. */
export async function openPublicAccess(
  page: Page,
  text: PublicationText = ENGLISH,
): Promise<Locator> {
  await page.getByRole("main").getByRole("button", { name: text.more }).click();
  await page.getByRole("menuitem", { name: text.action }).click();
  const { dialog } = publicAccessOf(page, text);
  await expect(dialog).toBeVisible();
  return dialog;
}
