import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";
import { createWorkplace } from "./workItems";
import { addMemberWith } from "./workspaceRoles";
import { createWorkspace } from "./workspaces";

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];
export type InboxEntry = Schemas["v1InboxEntry"];

/** What the inbox says in each language. */
export const INBOX_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    inbox: "Inbox",
    navigation: "Staff navigation",
    frequent: "Frequent destinations",
    unread: (count: number) =>
      count === 1 ? "1 unread notification" : `${count} unread notifications`,
    tabs: "Views of the inbox",
    /** Each view with what it says while it is empty. */
    views: {
      All: "You have dealt with everything. News about work that you follow arrives here.",
      Unread: "You have read everything.",
      Mentions: "Nobody has mentioned you.",
      Replies: "Nobody has replied in your threads.",
      "Assigned comments": "No comment is assigned to you.",
      "Assigned work items": "There is no news about work items assigned to you.",
      Reminders: "No reminder is due.",
      Snoozed: "Nothing is snoozed.",
      Archived: "Nothing is archived.",
    },
    all: "All",
    unreadView: "Unread",
    mentions: "Mentions",
    replies: "Replies",
    assigned: "Assigned work items",
    snoozed: "Snoozed",
    archived: "Archived",
    entries: "Entries",
    selection: "Selected entries",
    choose: (entry: string) => `Select ${entry}`,
    choosePage: "Select all entries shown",
    chosen: (count: number) => `${count} selected`,
    more: "Show older entries",
    readAll: "Mark all as read",
    read: "Mark as read",
    markUnread: "Mark as unread",
    snooze: "Snooze",
    unsnooze: "End snooze",
    archive: "Archive",
    unarchive: "Unarchive",
    tomorrow: /^Tomorrow \(/,
    otherEnd: "Choose a date and time",
    snoozeDialog: "Snooze until",
    moment: "Date and time",
    invalidMoment: "Enter a date and time in the future.",
    snoozedUntil: "Snoozed until 5 Jan 2099, 08:30",
    lost: "Some entries are no longer available.",
    noneLeft: "What you chose is no longer in this view, so nothing was snoozed.",
    others: (count: number) =>
      count === 1 ? "1 more notification" : `${count} more notifications`,
    follow: "Follow",
    unfollow: "Unfollow",
    assignedYou: "Ada Lovelace assigned this work item to you",
    mentioned: "Ada Lovelace mentioned you in a comment",
    replied: "Ada Lovelace replied in a thread",
    commented: "Ada Lovelace wrote a comment",
    statusChanged: "Ada Lovelace changed the status from Pending to Done",
    discussion: "Discussion",
    resolve: "Resolve",
    unavailable: "This work item is not available",
    workspaceUnavailable: "This workspace is not available",
    addFavorite: "Add Inbox to favorites",
    favorites: "Favorites",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    inbox: "Kotak masuk",
    navigation: "Navigasi Staf",
    frequent: "Tujuan yang sering dibuka",
    unread: (count: number) => `${count} notifikasi belum dibaca`,
    tabs: "Tampilan kotak masuk",
    views: {
      Semua:
        "Semuanya sudah Anda bereskan. Kabar tentang pekerjaan yang Anda ikuti akan muncul di sini.",
      "Belum dibaca": "Anda sudah membaca semuanya.",
      Sebutan: "Belum ada yang menyebut Anda.",
      Balasan: "Belum ada yang membalas di utas Anda.",
      "Komentar yang ditugaskan": "Tidak ada komentar yang ditugaskan kepada Anda.",
      "Item kerja yang ditugaskan":
        "Tidak ada kabar tentang item kerja yang ditugaskan kepada Anda.",
      Pengingat: "Tidak ada pengingat yang jatuh tempo.",
      Ditunda: "Tidak ada yang ditunda.",
      Diarsipkan: "Tidak ada yang diarsipkan.",
    },
    all: "Semua",
    unreadView: "Belum dibaca",
    mentions: "Sebutan",
    replies: "Balasan",
    assigned: "Item kerja yang ditugaskan",
    snoozed: "Ditunda",
    archived: "Diarsipkan",
    entries: "Entri",
    selection: "Entri terpilih",
    choose: (entry: string) => `Pilih ${entry}`,
    choosePage: "Pilih semua entri yang tampil",
    chosen: (count: number) => `${count} dipilih`,
    more: "Tampilkan entri yang lebih lama",
    readAll: "Tandai semua sudah dibaca",
    read: "Tandai sudah dibaca",
    markUnread: "Tandai belum dibaca",
    snooze: "Tunda",
    unsnooze: "Akhiri penundaan",
    archive: "Arsipkan",
    unarchive: "Keluarkan dari arsip",
    tomorrow: /^Besok \(/,
    otherEnd: "Pilih tanggal dan waktu",
    snoozeDialog: "Tunda sampai",
    moment: "Tanggal dan waktu",
    invalidMoment: "Masukkan tanggal dan waktu yang akan datang.",
    snoozedUntil: "Ditunda sampai 5 Jan 2099, 08.30",
    lost: "Beberapa entri tidak lagi tersedia.",
    noneLeft: "Yang Anda pilih tidak ada lagi di tampilan ini, jadi tidak ada yang ditunda.",
    others: (count: number) => `${count} notifikasi lainnya`,
    follow: "Ikuti",
    unfollow: "Berhenti mengikuti",
    assignedYou: "Ada Lovelace menugaskan item kerja ini kepada Anda",
    mentioned: "Ada Lovelace menyebut Anda dalam komentar",
    replied: "Ada Lovelace membalas di sebuah utas",
    commented: "Ada Lovelace menulis komentar",
    statusChanged: "Ada Lovelace mengubah status dari Pending menjadi Done",
    discussion: "Diskusi",
    resolve: "Tandai selesai",
    unavailable: "Item kerja ini tidak tersedia",
    workspaceUnavailable: "Ruang kerja ini tidak tersedia",
    addFavorite: "Tambahkan Kotak masuk ke favorit",
    favorites: "Favorit",
  },
] as const;
export const [ENGLISH] = INBOX_LANGUAGES;
export type InboxText = (typeof INBOX_LANGUAGES)[number];

/** The open inbox and its parts. */
export function inboxOf(page: Page, text: InboxText = ENGLISH) {
  const main = page.getByRole("main");
  const list = main.getByRole("list", { name: text.entries, exact: true });
  /** The counter follows the name, and "Unread" is not the start of another name. */
  const tab = (view: string): Locator =>
    main
      .getByRole("navigation", { name: text.tabs })
      .getByRole("link", { name: new RegExp(`^${view}(?=$| \\d)`) });
  return {
    main,
    list,
    tab,
    /** Opens the view, and ends once nothing of the one before is left. */
    async openView(view: string): Promise<void> {
      await tab(view).click();
      await expect(tab(view)).toHaveAttribute("aria-current", "page");
    },
    rows: list.locator("> li"),
    /** The entries about the work item or, with more words, one of them. */
    row: (words: string | RegExp) => list.locator("> li").filter({ hasText: words }),
    selection: main.getByRole("group", { name: text.selection }),
    more: main.getByRole("button", { name: text.more }),
    /** The link to the inbox beside the page, with the counter. */
    destination: page
      .getByRole("navigation", { name: text.navigation })
      .getByRole("link", { name: new RegExp(`^${text.inbox}`) })
      .first(),
  };
}

/** Expects the counter in the navigation to say so. Without unread notifications, there is none. */
export async function expectUnread(
  destination: Locator,
  count: number,
  text: InboxText = ENGLISH,
): Promise<void> {
  const name = count === 0 ? text.inbox : `${text.inbox} ${text.unread(count)}`;
  await expect(destination).toHaveAccessibleName(name, { timeout: 15_000 });
}

export interface Team {
  ada: Account;
  ben: Account;
  cem: Account;
  workspace: Workspace;
  listId: string;
  statuses: Record<string, string>;
  /** The IDs of the members by their email. */
  members: Record<string, string>;
}

/** Ada owns the workspace, and Ben and Cem may do work in it. `titles` are ATL-1 and the next, for Ben. */
export async function createTeam(
  request: APIRequestContext,
  accounts: { ada: Account; ben: Account; cem: Account },
  titles: readonly string[] = [],
): Promise<Team> {
  const { ada, ben, cem } = accounts;
  const workspace = await createWorkspace(request, ada, "Atlas");
  for (const member of [ben, cem]) {
    await addMemberWith(request, workspace, ada, member, [
      "folder.view",
      "work_item.view",
      "work_item.view_field",
      "comment.create",
    ]);
  }
  const workplace = await createWorkplace(request, workspace, ada, [], ({ members }) =>
    titles.map((title) => ({ title, assignees: [members[ben.email] ?? ""] })),
  );
  return { ...accounts, workspace, ...workplace };
}

export async function setFollowing(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  itemId: string,
  isFollowing: boolean,
): Promise<void> {
  await asUser(request, user, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${itemId}/subscription`;
    const method = isFollowing ? "PUT" : "DELETE";
    expect((await request.fetch(url, { method, headers })).status()).toBe(200);
  });
}

/** The entries that the API has for the user in the view. */
export async function readInbox(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  view = "all",
): Promise<InboxEntry[]> {
  return asUser(request, user, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/inbox?limit=100&view=${view}`;
    const answer = await request.get(url, { headers });
    expect(answer.status()).toBe(200);
    const { items }: Schemas["v1ListInboxEntriesResponse"] = await answer.json();
    return items;
  });
}

/** Waits until the workers have delivered that many notifications to the user. */
export async function expectDelivered(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  count: number,
): Promise<void> {
  await expect
    .poll(
      async () => {
        const entries = await readInbox(request, workspace, user);
        return entries.reduce((sum, entry) => sum + entry.count, 0);
      },
      { timeout: 20_000 },
    )
    .toBe(count);
}

/** Changes entries of the user as another device would. */
export async function changeInbox(
  request: APIRequestContext,
  workspace: Workspace,
  user: Account,
  body: Schemas["InboxServiceUpdateInboxBody"],
): Promise<void> {
  await asUser(request, user, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/inbox`;
    const answer = await request.patch(url, { headers, data: body });
    expect(answer.status(), await answer.text()).toBe(200);
  });
}
