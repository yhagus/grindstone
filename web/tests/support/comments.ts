import { randomUUID } from "node:crypto";

import { expect } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import type { components } from "../../app/generated/api";
import { asUser } from "./accounts";
import type { Account } from "./accounts";
import { apiUrl } from "./environment";

type Schemas = components["schemas"];
type Comment = Schemas["v1CommentView"];

/** What the discussion of a work item says in each language. */
export const COMMENT_LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    discussion: "Discussion",
    history: "History",
    toolbar: "Formatting",
    bold: "Bold",
    start: "Write a comment",
    comment: "Comment",
    reply: "Reply",
    edit: "Edit comment",
    send: "Send",
    save: "Save",
    cancel: "Cancel",
    discard: "Discard my text",
    attach: "Attach files",
    more: (author: string) => `More for the comment of ${author}`,
    commentOf: (author: string) => `Comment of ${author}`,
    actions: { edit: "Edit", remove: "Delete", pin: "Pin thread", unpin: "Unpin thread" },
    assign: "Assign",
    convert: "Create work item",
    remind: "Remind me",
    resolve: "Resolve",
    reopen: "Reopen",
    resolvedBy: (person: string) => `Resolved by ${person}`,
    pinned: "Pinned",
    edited: "edited",
    deleted: "This comment was deleted.",
    react: "Add a reaction",
    thumbsUp: "Thumbs up",
    none: "Nobody has written anything yet.",
    older: "Show older threads",
    earlier: "Show earlier replies",
    later: "Show later replies",
    count: (replies: number) => `${replies} replies`,
    changed:
      "Somebody changed this comment in the meantime, so your text is not saved yet. Check what is saved now, then decide.",
    saveAnyway: "Save my text",
    gone: "This comment is no longer available, so your text is not saved. You can still copy it.",
    refusedReference:
      "Nothing was saved. The text mentions somebody who cannot view this work item, or refers to a file that it does not have. Take that out and try again.",
    forbidden: "You can read this discussion, but your roles do not let you write in it.",
    archived: "Nobody can write here while the work item is archived.",
    linked: "Linked comment",
    closeLink: "Show the whole discussion",
    uploadsLost: "A file is still on its way. It is not attached if you leave this thread now.",
    leaveThread: "Leave the thread",
    broken: "The linked comment is not available. The rest of the discussion is below.",
    unavailable: "This work item is not available",
    someone: "someone",
    download: (name: string) => `Download ${name}`,
    people: "People to mention",
    entries: {
      commented: "wrote a comment",
      deleted: "deleted a comment",
      resolved: "resolved a thread",
      reopened: "reopened a thread",
    },
    leaveQuestion: "Leave without saving?",
    stay: "Keep editing",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    discussion: "Diskusi",
    history: "Riwayat",
    toolbar: "Pemformatan",
    bold: "Tebal",
    start: "Tulis komentar",
    comment: "Komentar",
    reply: "Balas",
    edit: "Edit komentar",
    send: "Kirim",
    save: "Simpan",
    cancel: "Batal",
    discard: "Buang teks saya",
    attach: "Lampirkan berkas",
    more: (author: string) => `Lainnya untuk komentar ${author}`,
    commentOf: (author: string) => `Komentar ${author}`,
    actions: {
      edit: "Edit",
      remove: "Hapus",
      pin: "Sematkan utas",
      unpin: "Lepas sematan utas",
    },
    assign: "Tugaskan",
    convert: "Buat item kerja",
    remind: "Ingatkan saya",
    resolve: "Tandai selesai",
    reopen: "Buka kembali",
    resolvedBy: (person: string) => `Diselesaikan oleh ${person}`,
    pinned: "Disematkan",
    edited: "diedit",
    deleted: "Komentar ini sudah dihapus.",
    react: "Tambahkan reaksi",
    thumbsUp: "Jempol ke atas",
    none: "Belum ada yang menulis apa pun.",
    older: "Tampilkan utas yang lebih lama",
    earlier: "Tampilkan balasan sebelumnya",
    later: "Tampilkan balasan berikutnya",
    count: (replies: number) => `${replies} balasan`,
    changed:
      "Seseorang sudah mengubah komentar ini sementara itu, jadi teks Anda belum disimpan. Periksa yang tersimpan sekarang, lalu putuskan.",
    saveAnyway: "Simpan teks saya",
    gone: "Komentar ini tidak lagi tersedia, jadi teks Anda tidak disimpan. Anda masih dapat menyalinnya.",
    refusedReference:
      "Belum ada yang disimpan. Teks ini menyebut seseorang yang tidak dapat melihat item kerja ini, atau merujuk berkas yang tidak dimilikinya. Hapus bagian itu, lalu coba lagi.",
    forbidden: "Anda dapat membaca diskusi ini, tetapi peran Anda tidak mengizinkan Anda menulis.",
    archived: "Tidak ada yang dapat menulis di sini selama item kerja diarsipkan.",
    linked: "Komentar yang ditautkan",
    closeLink: "Tampilkan seluruh diskusi",
    uploadsLost:
      "Sebuah berkas masih dikirim. Berkas itu tidak terlampir jika Anda meninggalkan utas ini sekarang.",
    leaveThread: "Tinggalkan utas",
    broken: "Komentar yang ditautkan tidak tersedia. Diskusi lainnya ada di bawah.",
    unavailable: "Item kerja ini tidak tersedia",
    someone: "seseorang",
    download: (name: string) => `Unduh ${name}`,
    people: "Orang yang dapat disebut",
    entries: {
      commented: "menulis komentar",
      deleted: "menghapus komentar",
      resolved: "menyelesaikan utas",
      reopened: "membuka kembali utas",
    },
    leaveQuestion: "Tinggalkan halaman tanpa menyimpan?",
    stay: "Lanjutkan mengedit",
  },
] as const;

export const [ENGLISH] = COMMENT_LANGUAGES;
export type CommentText = (typeof COMMENT_LANGUAGES)[number];

/** The discussion of the open work item, and its parts. */
export function discussionOf(page: Page, text: CommentText = ENGLISH) {
  const section = page.getByRole("region", { name: text.discussion, exact: true });
  const editorOf = (label: string): Locator =>
    section.getByRole("textbox", { name: label, exact: true });
  return {
    section,
    /** The comment or reply that says `words`. */
    comment: (words: string) => section.getByRole("article").filter({ hasText: words }),
    comments: section.getByRole("article"),
    start: section.getByRole("button", { name: text.start }),
    newComment: editorOf(text.comment),
    newReply: editorOf(text.reply),
    edit: editorOf(text.edit),
    send: section.getByRole("button", { name: text.send, exact: true }),
    save: section.getByRole("button", { name: text.save, exact: true }),
    older: section.getByRole("button", { name: text.older }),
    earlier: section.getByRole("button", { name: text.earlier }),
    later: section.getByRole("button", { name: text.later }),
    /** The entries of the history that say so. */
    entries: (action: string) =>
      page
        .getByRole("region", { name: text.history })
        .getByRole("listitem")
        .filter({ hasText: action }),
  };
}

/** The reaction at `comment`, with how many people chose it. */
export function reactionAt(comment: Locator, name: string, count: number): Locator {
  return comment.getByRole("button", { name: `${name}: ${count}`, exact: true });
}

export async function writeComment(
  page: Page,
  words: string,
  text: CommentText = ENGLISH,
): Promise<void> {
  const { start, newComment, send, comment } = discussionOf(page, text);
  await start.click();
  await newComment.pressSequentially(words);
  await send.click();
  await expect(comment(words)).toBeVisible();
  await expect(newComment).toHaveCount(0);
}

export async function writeReply(
  page: Page,
  to: Locator,
  words: string,
  text: CommentText = ENGLISH,
): Promise<void> {
  const { newReply, send, comment } = discussionOf(page, text);
  await to.getByRole("button", { name: text.reply, exact: true }).click();
  await newReply.pressSequentially(words);
  await send.click();
  await expect(comment(words)).toBeVisible();
  await expect(newReply).toHaveCount(0);
}

/** Chooses `action` in the menu of the comment. */
export async function chooseAction(
  page: Page,
  comment: Locator,
  author: string,
  action: string,
  text: CommentText = ENGLISH,
): Promise<void> {
  await comment.getByRole("button", { name: text.more(author) }).click();
  await page.getByRole("menuitem", { name: action, exact: true }).click();
}

/** Removes the comment that says `words`, and confirms that. */
export async function deleteComment(
  page: Page,
  comment: Locator,
  author: string,
  text: CommentText = ENGLISH,
): Promise<void> {
  await chooseAction(page, comment, author, text.actions.remove, text);
  await comment.getByRole("button", { name: text.actions.remove, exact: true }).click();
}

function commentsUrl(workspaceId: string, itemId: string): string {
  return `${apiUrl}/api/v1/workspaces/${workspaceId}/work-items/${itemId}/comments`;
}

interface CommentPlace {
  workspace: { id: string };
  item: { id: string };
}

/** Writes comments through the API, one after the other. With `threadId`, they are replies. */
export async function createComments(
  request: APIRequestContext,
  { workspace, item }: CommentPlace,
  author: Account,
  bodies: readonly string[],
  threadId?: string,
): Promise<Comment[]> {
  return asUser(request, author, async (headers) => {
    const created: Comment[] = [];
    for (const body of bodies) {
      const data = { body, threadId };
      const answer = await request.post(commentsUrl(workspace.id, item.id), { headers, data });
      expect(answer.status(), await answer.text()).toBe(201);
      created.push(await answer.json());
    }
    return created;
  });
}

/** The newest threads that the API has for the user, each with its latest replies. */
export async function readThreads(
  request: APIRequestContext,
  { workspace, item }: CommentPlace,
  user: Account,
): Promise<Schemas["v1CommentThread"][]> {
  return asUser(request, user, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${item.id}/comment-threads`;
    const answer = await request.get(url, { headers });
    expect(answer.status()).toBe(200);
    const { items }: Schemas["v1ListCommentThreadsResponse"] = await answer.json();
    return items;
  });
}

/** Sends a request about the comment as `actor`, such as `PUT` to `reactions/heart`. */
export async function changeComment(
  request: APIRequestContext,
  { workspace, item }: CommentPlace,
  actor: Account,
  method: "PUT" | "PATCH" | "DELETE",
  path: string,
  data?: object,
): Promise<void> {
  await asUser(request, actor, async (headers) => {
    const url = `${commentsUrl(workspace.id, item.id)}/${path}`;
    const answer = await request.fetch(url, { method, headers, data });
    expect(answer.ok(), await answer.text()).toBe(true);
  });
}

/** Makes a work item of the comment, as somebody else would while a page is open. */
export async function convertComment(
  request: APIRequestContext,
  { workspace, item }: CommentPlace,
  actor: Account,
  comment: Comment | undefined,
  listId: string,
  title: string,
): Promise<Schemas["v1WorkItemView"]> {
  return asUser(request, actor, async (headers) => {
    const url = `${commentsUrl(workspace.id, item.id)}/${comment?.id}/work-items`;
    const data = {
      conversionKey: randomUUID(),
      listId,
      title,
      description: "",
    };
    const answer = await request.post(url, { headers, data });
    expect(answer.status(), await answer.text()).toBe(201);
    return answer.json();
  });
}
