import { richTextMessages } from "~/messages/richText";

/** The comment that becomes a work item. */
export interface ConversionSource {
  itemId: string;
  commentId: string;
}

/** Why no work item can come from a comment: it is not there for the user, or their rights ended. */
export type ConversionRefusal = "gone" | "forbidden";

type SourceState = { comment: WorkItemComment } | { refusal: ConversionRefusal };

interface CommentConversion {
  /** The comment as it is now, or why nothing can be made of it. Throws when the API gives no verdict. */
  readSource(source: ConversionSource): Promise<SourceState>;
  /** What the comment says, as the values of a new work item. */
  toValues(comment: WorkItemComment): Pick<NewWorkItem, "title" | "description">;
}

/** Longer titles are hard to read in a list. The API takes more. */
const MOST_TITLE_CHARACTERS = 120;

/** Makes work items of comments of the workspace. */
export function useCommentConversion(workspaceId: string): CommentConversion {
  const { $api } = useNuxtApp();
  const messages = useMessages(richTextMessages);

  return {
    async readSource({ itemId, commentId }) {
      const params = { path: { workspaceId, itemId, commentId } };
      try {
        const { comment, replies } = await unwrap(
          $api.GET(
            "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/comments/{commentId}/thread",
            { params },
          ),
        );
        const found = [comment, ...replies.items].find(({ id }) => id === commentId);
        if (!found || found.isDeleted) return { refusal: "gone" };
        return found.canConvert ? { comment: found } : { refusal: "forbidden" };
      } catch (refusal) {
        if (isUnavailableAddress(refusal)) return { refusal: "gone" };
        throw refusal;
      }
    },
    toValues({ body, mentions, attachments }) {
      const nameReference = (kind: ReferenceKind, id: string): string => {
        const names = toRichTextNames(kind === "mention" ? mentions : attachments);
        return describeReference(kind, findRichTextName(names, id), messages.value);
      };
      return {
        title: shortenText(readFirstLine(body, nameReference), MOST_TITLE_CHARACTERS),
        // Files belong to the work item of the comment, so the new one cannot refer to them.
        description: replaceOtherReferences(
          body,
          (kind) => kind === "mention",
          (kind, id) => escapeMarkdown(nameReference(kind, id)),
        ),
      };
    },
  };
}

/**
 * Follows whether the comment that is becoming a work item is still there for the user. `readSource` gives it, or
 * `undefined` while nothing is open or nothing of it is left to take away. `check` asks the API about it.
 */
export function useSourceAccess(
  workspaceId: string,
  {
    readSource,
    check,
    onLost,
  }: {
    readSource: () => ConversionSource | undefined;
    check: () => Promise<boolean>;
    /** The user cannot see its work item any more. */
    onLost: () => void;
  },
): { countChanges(): number } {
  let changes = 0;
  const reading = createLiveReading(
    async (noteRequests) => {
      if (!readSource()) return true;
      noteRequests(1);
      return check();
    },
    () => 1,
  );
  useLiveUpdates(workspaceId, (message) => {
    const source = readSource();
    if (!source) return;
    const isLost = message.type === "work_items" && message.removed.includes(source.itemId);
    const isNamed =
      (message.type === "work_items" || message.type === "comments") &&
      message.changed.includes(source.itemId);
    const isUnknown =
      message.type === "refresh" || (message.type === "subscribed" && !message.isFirst);
    if (!isLost && !isNamed && !isUnknown) return;
    changes += 1;
    if (isLost) onLost();
    else reading.request();
  });
  return {
    /** Another number tells that an answer from before can be out of date. */
    countChanges: () => changes,
  };
}
