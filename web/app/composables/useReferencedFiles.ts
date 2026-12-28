import { attachmentMessages } from "~/messages/attachments";

interface ReferencedFiles {
  /** Lets the browser save a file to which a text refers. Never throws. */
  openAttachment(attachmentId: string): Promise<void>;
  /** Why the last file could not be saved. */
  problem: ComputedRef<string | undefined>;
}

/** What the references to files do in the texts of a work item, for `<RichText>` and `<RichTextField>`. */
export function useReferencedFiles({
  download,
}: Pick<WorkItemAttachments, "download">): ReferencedFiles {
  const messages = useMessages(attachmentMessages);
  const { describeApiError } = useApiErrorMessages();
  const failure = shallowRef<unknown>();

  return {
    async openAttachment(attachmentId) {
      failure.value = undefined;
      try {
        await download(attachmentId);
      } catch (error) {
        failure.value = error;
      }
    },
    problem: computed(() => {
      if (!failure.value) return undefined;
      if (isRefusal(failure.value, "NOT_FOUND")) return messages.value.download.gone;
      return describeApiError(failure.value);
    }),
  };
}
