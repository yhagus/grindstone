import { richTextMessages } from "~/messages/richText";

/** Why no work item can come from its source: it is not there for the user, or their rights ended. */
export type ConversionRefusal = "gone" | "forbidden";

/** What the form starts with, and the keys of the work items that came from the source before. */
interface SourceContent {
  values: Pick<NewWorkItem, "title"> & Partial<Pick<NewWorkItem, "description">>;
  formerKeys: readonly string[];
}

interface CommentConversion {
  /** The source as it is now, or why nothing can be made of it. Throws when the API gives no verdict. */
  readSource(source: ConversionSource): Promise<SourceContent | { refusal: ConversionRefusal }>;
}

/** Longer titles are hard to read in a list. The API takes more. */
const MOST_TITLE_CHARACTERS = 120;

/** Makes work items of comments and passages of the workspace. */
export function useCommentConversion(workspaceId: string): CommentConversion {
  const { $api } = useNuxtApp();
  const messages = useMessages(richTextMessages);

  /** What the comment says, as the values of a new work item. */
  function toValues({ body, mentions, attachments }: WorkItemComment): SourceContent["values"] {
    const nameReference = (kind: ReferenceKind, id: string): string => {
      const names = toRichTextNames(kind === "mention" ? mentions : attachments);
      return describeReference(kind, findRichTextName(names, id), messages.value);
    };
    return {
      title: shortenText(readFirstLine(body, nameReference), MOST_TITLE_CHARACTERS),
      // Files belong to where the comment is, so the new work item cannot refer to them.
      description: replaceOtherReferences(
        body,
        (kind) => kind === "mention",
        (kind, id) => escapeMarkdown(nameReference(kind, id)),
      ),
    };
  }

  function readThread(place: CommentPlace, commentId: string): Promise<CommentThread> {
    const requests =
      "itemId" in place
        ? createWorkItemComments($api, workspaceId, place.itemId)
        : createPageComments($api, workspaceId, place.pageId);
    return requests.readThread(commentId);
  }

  async function readComment(place: CommentPlace, commentId: string) {
    const { comment, replies } = await readThread(place, commentId);
    const found = [comment, ...replies.items].find(({ id }) => id === commentId);
    if (!found || found.isDeleted) return { refusal: "gone" as const };
    if (!found.canConvert) return { refusal: "forbidden" as const };
    return { values: toValues(found), formerKeys: found.convertedItems.map(({ key }) => key) };
  }

  /** Only the title takes something from the page, where the user sees what others will read. */
  async function readPassage({ pageId, quote }: PassageSource): Promise<SourceContent> {
    const params = { path: { workspaceId, pageId } };
    await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}", { params }));
    return { values: { title: shortenText(quote, MOST_TITLE_CHARACTERS) }, formerKeys: [] };
  }

  return {
    async readSource(source) {
      try {
        return isPassageSource(source)
          ? await readPassage(source)
          : await readComment(source, source.commentId);
      } catch (refusal) {
        if (isUnavailableAddress(refusal)) return { refusal: "gone" };
        throw refusal;
      }
    },
  };
}

/**
 * Follows whether the comment or passage that is becoming a work item is still there for the user. `readSource` gives it, or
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
    /** The user cannot see the work item or page around it any more. */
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
    const [id, whole, discussion] =
      "itemId" in source
        ? [source.itemId, "work_items", "comments"]
        : [source.pageId, "pages", "page_comments"];
    const isLost = message.type === whole && "removed" in message && message.removed.includes(id);
    const isNamed =
      (message.type === whole || message.type === discussion) &&
      "changed" in message &&
      message.changed.includes(id);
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
