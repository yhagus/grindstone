import type { components } from "../generated/api";
import type { ApiClient } from "./api";

type Schemas = components["schemas"];

/** The operations of the API for the discussion of one work item or page. Both answer the same. */
export interface CommentRequests {
  listThreads(query: { limit: number; cursor?: string }): Promise<{
    items: CommentThread[];
    nextCursor?: string;
    canComment: boolean;
  }>;
  readThread(commentId: string): Promise<CommentThread>;
  listReplies(
    commentId: string,
    query: { limit: number; cursor?: string },
  ): Promise<CommentReplies>;
  create(comment: NewComment): Promise<WorkItemComment>;
  edit(commentId: string, change: { updatedAt: string; body: string }): Promise<WorkItemComment>;
  remove(commentId: string): Promise<unknown>;
  react(commentId: string, reaction: ReactionName, isOn: boolean): Promise<WorkItemComment>;
  /** Without a user, nobody is asked any more. */
  assign(commentId: string, userId: string | undefined): Promise<WorkItemComment>;
  completeAssignment(commentId: string, isDone: boolean): Promise<WorkItemComment>;
  pin(commentId: string, isPinned: boolean): Promise<unknown>;
  resolve(commentId: string, isResolved: boolean): Promise<CommentThread>;
}

/** A reply with `threadId`, and otherwise the start of a thread. Only one of a page can have a `passage`. */
export interface NewComment {
  body: string;
  threadId?: string;
  passage?: Schemas["v1PageSelection"];
}

/** The discussion of the work item with the ID `itemId`. */
export function createWorkItemComments(
  $api: ApiClient,
  workspaceId: string,
  itemId: string,
): CommentRequests {
  const path = { workspaceId, itemId };
  const toComment = (commentId: string) => ({ params: { path: { ...path, commentId } } });
  const address = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}";
  const one = `${address}/comments/{commentId}` as const;

  return {
    listThreads: (query) =>
      unwrap($api.GET(`${address}/comment-threads`, { params: { path, query } })),
    readThread: (id) => unwrap($api.GET(`${one}/thread`, toComment(id))),
    listReplies: (commentId, query) =>
      unwrap($api.GET(`${one}/replies`, { params: { path: { ...path, commentId }, query } })),
    create: ({ body, threadId }) =>
      unwrap($api.POST(`${address}/comments`, { params: { path }, body: { body, threadId } })),
    edit: (id, body) => unwrap($api.PATCH(one, { ...toComment(id), body })),
    remove: (id) => unwrap($api.DELETE(one, toComment(id))),
    react(commentId, reaction, isOn) {
      const options = { params: { path: { ...path, commentId, reaction } } };
      const target = `${one}/reactions/{reaction}` as const;
      return unwrap(isOn ? $api.PUT(target, options) : $api.DELETE(target, options));
    },
    assign(id, userId) {
      const target = `${one}/assignment` as const;
      return unwrap(
        userId === undefined
          ? $api.DELETE(target, toComment(id))
          : $api.PUT(target, { ...toComment(id), body: { userId } }),
      );
    },
    completeAssignment(id, isDone) {
      const target = `${one}/assignment/completion` as const;
      return unwrap(isDone ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)));
    },
    pin(id, isPinned) {
      const target = `${one}/pin` as const;
      return unwrap(
        isPinned ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)),
      );
    },
    resolve(id, isResolved) {
      const target = `${one}/resolution` as const;
      return unwrap(
        isResolved ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)),
      );
    },
  };
}

/** The discussion of the page with the ID `pageId`. */
export function createPageComments(
  $api: ApiClient,
  workspaceId: string,
  pageId: string,
): CommentRequests {
  const path = { workspaceId, pageId };
  const toComment = (commentId: string) => ({ params: { path: { ...path, commentId } } });
  const address = "/api/v1/workspaces/{workspaceId}/pages/{pageId}";
  const one = `${address}/comments/{commentId}` as const;

  return {
    listThreads: (query) =>
      unwrap($api.GET(`${address}/comment-threads`, { params: { path, query } })),
    readThread: (id) => unwrap($api.GET(`${one}/thread`, toComment(id))),
    listReplies: (commentId, query) =>
      unwrap($api.GET(`${one}/replies`, { params: { path: { ...path, commentId }, query } })),
    create: (body) => unwrap($api.POST(`${address}/comments`, { params: { path }, body })),
    edit: (id, body) => unwrap($api.PATCH(one, { ...toComment(id), body })),
    remove: (id) => unwrap($api.DELETE(one, toComment(id))),
    react(commentId, reaction, isOn) {
      const options = { params: { path: { ...path, commentId, reaction } } };
      const target = `${one}/reactions/{reaction}` as const;
      return unwrap(isOn ? $api.PUT(target, options) : $api.DELETE(target, options));
    },
    assign(id, userId) {
      const target = `${one}/assignment` as const;
      return unwrap(
        userId === undefined
          ? $api.DELETE(target, toComment(id))
          : $api.PUT(target, { ...toComment(id), body: { userId } }),
      );
    },
    completeAssignment(id, isDone) {
      const target = `${one}/assignment/completion` as const;
      return unwrap(isDone ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)));
    },
    pin(id, isPinned) {
      const target = `${one}/pin` as const;
      return unwrap(
        isPinned ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)),
      );
    },
    resolve(id, isResolved) {
      const target = `${one}/resolution` as const;
      return unwrap(
        isResolved ? $api.PUT(target, toComment(id)) : $api.DELETE(target, toComment(id)),
      );
    },
  };
}
