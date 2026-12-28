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
      const { someone, file } = messages.value;
      const nameReference = (kind: "mention" | "attachment", id: string): string => {
        const names = toRichTextNames(kind === "mention" ? mentions : attachments);
        return (
          names.find((entry) => entry.id === id)?.name ?? (kind === "mention" ? someone : file)
        );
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
