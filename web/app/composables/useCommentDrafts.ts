/** What an open form of the discussion is for. */
export type DraftPlace = "new" | `reply:${string}` | `edit:${string}`;

export interface CommentDraft {
  body: string;
  /** What the form started with. */
  before: string;
  /** For an edit, the `updatedAt` of the comment that it started from. */
  updatedAt?: string;
}

export interface CommentDrafts {
  /** `undefined` while no form is open there. */
  find(place: DraftPlace): CommentDraft | undefined;
  open(place: DraftPlace, start?: { body: string; updatedAt: string }): void;
  write(place: DraftPlace, body: string): void;
  close(place: DraftPlace): void;
  isEdited(place: DraftPlace): boolean;
  /** Whether something is typed that would be lost without the comment, which can be the first of a thread. */
  isNeeded(commentId: string): boolean;
}

/**
 * What the user is typing in the discussion of a work item or page. It is kept apart from the forms, because a live
 * update can move or remove the comment below which a form stands. The page learns of it through
 * `reportUnsavedEdits()`.
 */
export function useCommentDrafts(): CommentDrafts {
  const drafts = shallowReactive(new Map<DraftPlace, CommentDraft>());

  function isEdited(place: DraftPlace): boolean {
    const draft = drafts.get(place);
    return draft !== undefined && draft.body !== draft.before;
  }

  reportUnsavedEdits(computed(() => [...drafts.keys()].some(isEdited)));

  return {
    find: (place) => drafts.get(place),
    open(place, { body, updatedAt } = { body: "", updatedAt: "" }) {
      drafts.set(place, { body, before: body, updatedAt });
    },
    write(place, body) {
      const draft = drafts.get(place);
      if (draft) drafts.set(place, { ...draft, body });
    },
    close: (place) => void drafts.delete(place),
    isEdited,
    isNeeded: (commentId) => isEdited(`edit:${commentId}`) || isEdited(`reply:${commentId}`),
  };
}
