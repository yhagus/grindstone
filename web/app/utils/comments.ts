import type { components } from "../generated/api";

type Schemas = components["schemas"];

export type WorkItemComment = Schemas["v1CommentView"];
/** A comment with its replies, or with some of them. It has the ID of that comment. */
export type CommentThread = Schemas["v1CommentThread"];
export type CommentReplies = Schemas["v1CommentReplies"];
export type ReplyDirection = "earlier" | "later";
export type ReactionName = Schemas["CommentViewReaction"]["reaction"];

/** Where a discussion belongs. */
export type CommentPlace = { itemId: string } | { pageId: string };

/** The most characters that the API takes for a comment. */
export const MOST_COMMENT_CHARACTERS = 20_000;

/** What somebody can choose, in the order of the API. */
export const REACTIONS = [
  { name: "thumbs_up", sign: "👍" },
  { name: "thumbs_down", sign: "👎" },
  { name: "smile", sign: "😄" },
  { name: "celebrate", sign: "🎉" },
  { name: "confused", sign: "😕" },
  { name: "heart", sign: "❤️" },
  { name: "rocket", sign: "🚀" },
  { name: "eyes", sign: "👀" },
] as const satisfies { name: ReactionName; sign: string }[];

/** Whether nothing is left of the thread, not even a place for its replies. */
export function isThreadGone({ comment, replyCount }: CommentThread): boolean {
  return comment.isDeleted && replyCount === 0;
}

/** What the API would answer about a comment whose place is all that is left. */
export function toDeletedComment(comment: WorkItemComment): WorkItemComment {
  return {
    ...comment,
    author: undefined,
    body: "",
    mentions: [],
    attachments: [],
    reactions: [],
    isDeleted: true,
    canEdit: false,
    canDelete: false,
    canReact: false,
    assignment: undefined,
    canAssign: false,
    canComplete: false,
    canConvert: false,
  };
}

/** The work items that came from the comments of the thread. */
export function listConvertedIds({ comment, replies }: CommentThread): string[] {
  return [comment, ...replies.items].flatMap(({ convertedItems }) =>
    convertedItems.map(({ id }) => id),
  );
}

/** The thread once the user cannot see these work items any more. */
export function hideConvertedItems(
  { comment, replies, ...thread }: CommentThread,
  itemIds: readonly string[],
): CommentThread {
  const hide = (entry: WorkItemComment): WorkItemComment => ({
    ...entry,
    convertedItems: entry.convertedItems.filter(({ id }) => !itemIds.includes(id)),
  });
  return {
    ...thread,
    comment: hide(comment),
    replies: { ...replies, items: replies.items.map(hide) },
  };
}

/** The thread with the present state of one of its comments. */
export function replaceComment(thread: CommentThread, changed: WorkItemComment): CommentThread {
  const pick = (comment: WorkItemComment): WorkItemComment =>
    comment.id === changed.id ? changed : comment;
  const replies = { ...thread.replies, items: thread.replies.items.map(pick) };
  return { ...thread, comment: pick(thread.comment), replies };
}

/** The thread with a new reply at its end. */
export function addReply(thread: CommentThread, reply: WorkItemComment): CommentThread {
  if (includes(thread.replies.items, reply)) return thread;
  const replies = { ...thread.replies, items: [...thread.replies.items, reply] };
  return { ...thread, replies, replyCount: thread.replyCount + 1 };
}

/** The thread with one more page of its replies. A reply can be on both pages. */
export function addReplies(
  thread: CommentThread,
  direction: ReplyDirection,
  page: CommentReplies,
): CommentThread {
  const { replies } = thread;
  const [earlier, later] = direction === "earlier" ? [page, replies] : [replies, page];
  const items = [
    ...earlier.items,
    ...later.items.filter((reply) => !includes(earlier.items, reply)),
  ];
  const { previousCursor } = earlier;
  return { ...thread, replies: { items, previousCursor, nextCursor: later.nextCursor } };
}

/** Whether there are more replies in that direction before the page reaches the end of what was `shown`. */
export function isReplyMissing(
  { items, previousCursor, nextCursor }: CommentReplies,
  shown: readonly WorkItemComment[],
  direction: ReplyDirection,
): boolean {
  if (direction === "earlier") {
    const [end] = shown;
    const [first] = items;
    if (!end || !previousCursor) return false;
    return !includes(items, end) && !(first && isEarlier(first, end));
  }
  const end = shown.at(-1);
  const last = items.at(-1);
  if (!end || !nextCursor) return false;
  return !includes(items, end) && !(last && isEarlier(end, last));
}

export function isThreadIn(threads: readonly CommentThread[], { comment }: CommentThread): boolean {
  return threads.some((thread) => thread.comment.id === comment.id);
}

/**
 * Whether the threads, the pinned ones first and otherwise the newest first, go as far as `shown` did. New
 * threads and pins move the others to later pages.
 */
export function reachesAsFar(
  threads: readonly CommentThread[],
  shown: readonly CommentThread[],
): boolean {
  const last = shown.findLast(({ isPinned }) => !isPinned);
  if (!last) return threads.length >= shown.length;
  if (isThreadIn(threads, last)) return true;
  const reached = threads.at(-1);
  return reached !== undefined && !reached.isPinned && isEarlier(reached.comment, last.comment);
}

function includes(items: readonly WorkItemComment[], { id }: WorkItemComment): boolean {
  return items.some((item) => item.id === id);
}

function isEarlier(one: WorkItemComment, other: WorkItemComment): boolean {
  return Date.parse(one.createdAt) < Date.parse(other.createdAt);
}

/** The threads that the discussion of a page can show. */
export const THREAD_STATES = ["open", "resolved", "all"] as const;
export type ThreadState = (typeof THREAD_STATES)[number];

export function isInState({ resolvedAt }: CommentThread, state: ThreadState): boolean {
  return state === "all" || (state === "resolved") === (resolvedAt !== undefined);
}
