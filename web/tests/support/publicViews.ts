import { expect } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser, createUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl, webUrl } from "./environment";
import { createFolder, createView } from "./savedViews";
import type { SavedView } from "./savedViews";
import { createLabel, createWorkItem, createWorkplace } from "./workItems";
import { assignRoles, readRole } from "./workspaceRoles";
import { addMember, createWorkspace } from "./workspaces";

type Schemas = components["schemas"];

/** The project Atlas with a board and a list to publish, whose neighbors readers must not learn of. */
export interface PublicViewPlace {
  workspace: Schemas["v1WorkspaceView"];
  owner: Account;
  /** Somebody with the role Member, which does not let them publish or change these views. */
  member: Account;
  projectId: string;
  listId: string;
  /** The IDs of the statuses Pending, Waiting and Done. */
  statuses: Record<string, string>;
  /** "Roadmap": by status, with the priority, the assignees and the custom fields Effort and Contact. */
  board: SavedView;
  /** "Releases": a list of what is due, by title, with the status, the due date, the labels and the assignees. */
  list: SavedView;
}

/** Prepares both views through the API. "Salary review" is in a restricted folder of the project. */
export async function createPublicViewPlace(request: APIRequestContext): Promise<PublicViewPlace> {
  const owner = await createUser(request, ["user"], "Ada Lovelace");
  const member = await createUser(request, ["user"], "Grace Hopper");
  const workspace = await createWorkspace(request, owner);
  await addMember(request, workspace, owner, member);
  const role = await readRole(request, workspace, owner, "Member");
  await assignRoles(request, workspace, owner, member, [role]);
  const { projectId, listId, statuses } = await createWorkplace(
    request,
    workspace,
    owner,
    [
      { key: "effort", name: "Effort", type: "number" },
      { key: "contact", name: "Contact", type: "text" },
      { key: "share", name: "Share", type: "percentage" },
    ],
    ({ statuses: { Pending, Waiting }, priorities, members }) => [
      {
        title: "Offline mode",
        description: "Only for the team",
        statusId: Pending,
        priorityId: priorities.High,
        assignees: [members[owner.email] ?? ""],
        dueDate: "2027-03-01",
        customFields: { effort: "3", contact: "Joan of accounting", share: "40" },
      },
      { title: "Dark theme", statusId: Pending },
      { title: "Export", statusId: Waiting, dueDate: "2027-02-01" },
    ],
  );
  const label = await createLabel(request, workspace, owner, projectId, "Customer wish");
  await createWorkItem(request, workspace, owner, {
    listId,
    title: "Printing",
    statusId: statuses.Waiting,
    dueDate: "2027-04-01",
    labelIds: [label],
  });
  const closedListId = await createRestrictedList(request, workspace, owner, projectId);
  await createWorkItem(request, workspace, owner, {
    listId: closedListId,
    title: "Salary review",
    statusId: statuses.Pending,
    dueDate: "2027-03-05",
  });

  const board = await createView(request, workspace, owner, {
    projectId,
    name: "Roadmap",
    visibility: "shared",
    layout: "board",
    definition: {
      groupBy: "status",
      properties: ["priority", "assignees", "effort", "contact"],
    },
  });
  const list = await createView(request, workspace, owner, {
    projectId,
    name: "Releases",
    visibility: "shared",
    layout: "list",
    definition: {
      filter: { condition: { field: "due_date", operator: "is_not_empty" } },
      sorts: [{ field: "title" }],
      properties: ["status", "due_date", "labels", "assignees"],
    },
  });
  return { workspace, owner, member, projectId, listId, statuses, board, list };
}

/** Creates the list "Salaries" in a folder that no role from above it reaches, and returns its ID. */
async function createRestrictedList(
  request: APIRequestContext,
  workspace: Schemas["v1WorkspaceView"],
  owner: Account,
  projectId: string,
): Promise<string> {
  const folderId = await createFolder(request, workspace, owner, projectId, { name: "Management" });
  return asUser(request, owner, async (headers) => {
    const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
    const listsUrl = `${root}/projects/${projectId}/lists`;
    const data = { name: "Salaries", parentId: folderId };
    const creation = await request.post(listsUrl, { headers, data });
    expect(creation.status()).toBe(201);
    const tree: Schemas["v1Tree"] = await (await request.get(`${root}/tree`, { headers })).json();
    const updatedAt = tree.nodes.find(({ id }) => id === folderId)?.updatedAt;
    const restriction = await request.put(`${root}/folders/${folderId}/restriction`, {
      headers,
      data: { updatedAt, restricted: true },
    });
    expect(restriction.status()).toBe(200);
    const list: { id: string } = await creation.json();
    return list.id;
  });
}

export function pathOfView({ workspace }: PublicViewPlace, { id }: SavedView): string {
  return `/${workspace.slug}/projects/ATL/work-items?tab=${id}`;
}

/** Publishes a view as the owner of the workspace, through the API, and returns its link. */
export async function publishView(
  request: APIRequestContext,
  { workspace, owner }: PublicViewPlace,
  { id }: SavedView,
): Promise<string> {
  return asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-item-views/${id}/publish`;
    const publishing = await request.post(url, { headers });
    expect(publishing.status(), await publishing.text()).toBe(200);
    const { publication }: SavedView = await publishing.json();
    return `${webUrl}/public/view#token=${publication.token}`;
  });
}

/** What "Public access" of a view and a published view say in each language. */
export const PUBLIC_VIEW_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    more: (name: string) => `Actions for the view ${name}`,
    action: "Public access",
    dialog: (name: string) => `Public access to ${name}`,
    membersOnly: "Only members of this workspace who find this view can read it.",
    everybody: "Everybody who has the link can read this view, without signing in.",
    switchedOff:
      "Public sharing is turned off for this installation. Only an administrator can turn it on.",
    noPermission:
      "Your roles do not let you publish views here. Ask somebody who manages the project.",
    notEditable:
      "Only those who may change this view can publish it: its owner, and whoever manages this place.",
    boardColumns: "Readers see these columns: Title, Priority, Effort, Status.",
    boardWithheld: "These columns of the view stay out: Assignees, Contact.",
    listColumns: "Readers see these columns: Title, Status, Due date, Labels.",
    listWithheld: "These columns of the view stay out: Assignees.",
    publish: "Publish",
    submitPublish: "Publish to everybody with the link",
    published: "It is published. Everybody with the link can read it now.",
    withdraw: "Withdraw",
    submitWithdraw: "Withdraw the link",
    withdrawn: "It is withdrawn. The link does not work any more.",
    link: "Public link",
    badge: "Public. Show public access",
    badgeOff: "Public link off. Show public access",
    history: "History",
    entries: ["Ada Lovelace withdrew the link", "Ada Lovelace published it"],
    boardRegion: "Columns of the board",
    table: "Work items",
    total: (count: number) => `${count} work items`,
    cardOfOffline: ["Offline mode", "Priority:", "High", "Effort:", "3"],
    headers: ["Title", "Status", "Due date", "Labels"],
    rows: [
      ["Export", "Waiting", "1 Feb 2027", ""],
      ["Offline mode", "Pending", "1 Mar 2027", ""],
      ["Printing", "Waiting", "1 Apr 2027", "Customer wish"],
    ],
    notFound: "Nothing to read here",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    more: (name: string) => `Tindakan untuk tampilan ${name}`,
    action: "Akses publik",
    dialog: (name: string) => `Akses publik ke ${name}`,
    membersOnly: "Hanya anggota ruang kerja ini yang menemukan tampilan ini yang dapat membacanya.",
    everybody: "Semua orang yang memiliki tautan dapat membaca tampilan ini tanpa masuk.",
    switchedOff:
      "Berbagi ke publik dinonaktifkan untuk instalasi ini. Hanya administrator yang dapat mengaktifkannya.",
    noPermission:
      "Peran Anda tidak mengizinkan Anda menerbitkan tampilan di sini. Tanyakan kepada orang yang mengelola proyek ini.",
    notEditable:
      "Hanya orang yang boleh mengubah tampilan ini yang dapat menerbitkannya: pemiliknya, dan orang yang mengelola tempat ini.",
    boardColumns: "Pembaca melihat kolom ini: Judul, Prioritas, Effort, Status.",
    boardWithheld: "Kolom tampilan ini tidak ikut diterbitkan: Penerima tugas, Contact.",
    listColumns: "Pembaca melihat kolom ini: Judul, Status, Tenggat, Label.",
    listWithheld: "Kolom tampilan ini tidak ikut diterbitkan: Penerima tugas.",
    publish: "Terbitkan",
    submitPublish: "Terbitkan untuk semua yang memiliki tautan",
    published: "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat membacanya.",
    withdraw: "Tarik",
    submitWithdraw: "Tarik tautan",
    withdrawn: "Sudah ditarik. Tautannya tidak berfungsi lagi.",
    link: "Tautan publik",
    badge: "Publik. Tampilkan akses publik",
    badgeOff: "Tautan publik nonaktif. Tampilkan akses publik",
    history: "Riwayat",
    entries: ["Ada Lovelace menarik tautannya", "Ada Lovelace menerbitkannya"],
    boardRegion: "Kolom papan",
    table: "Item kerja",
    total: (count: number) => `${count} item kerja`,
    cardOfOffline: ["Offline mode", "Prioritas:", "High", "Effort:", "3"],
    headers: ["Judul", "Status", "Tenggat", "Label"],
    rows: [
      ["Export", "Waiting", "1 Feb 2027", ""],
      ["Offline mode", "Pending", "1 Mar 2027", ""],
      ["Printing", "Waiting", "1 Apr 2027", "Customer wish"],
    ],
    notFound: "Tidak ada yang dapat dibaca di sini",
  },
] as const;
export type PublicViewText = (typeof PUBLIC_VIEW_LANGUAGES)[number];
const [ENGLISH] = PUBLIC_VIEW_LANGUAGES;

/** The dialog about who can read the view with this name without an account. */
export function viewAccessOf(page: Page, name: string, text: PublicViewText = ENGLISH) {
  const dialog = page.getByRole("dialog", { name: text.dialog(name) });
  return {
    dialog,
    publish: dialog.getByRole("button", { name: text.publish, exact: true }),
    withdraw: dialog.getByRole("button", { name: text.withdraw, exact: true }),
    link: dialog.getByRole("textbox", { name: text.link }),
    history: dialog.getByRole("region", { name: text.history }).getByRole("listitem"),
  };
}

/** Opens that dialog from the menu of the open view. */
export async function openViewAccess(
  page: Page,
  name: string,
  text: PublicViewText = ENGLISH,
): Promise<ReturnType<typeof viewAccessOf>> {
  await page.getByRole("button", { name: text.more(name) }).click();
  await page.getByRole("menuitem", { name: text.action }).click();
  const access = viewAccessOf(page, name, text);
  await expect(access.dialog).toBeVisible();
  return access;
}

/** A column of a published board. */
export function publicColumn(page: Page, name: string, text: PublicViewText = ENGLISH) {
  return page
    .getByRole("region", { name: text.boardRegion })
    .getByRole("region", { name, exact: true });
}
