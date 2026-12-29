import type { commentMessages } from "~/messages/comments";

export type CommentOutcome = keyof typeof commentMessages.en.outcome;

/** What every part of the discussion of the open work item shares. */
export interface DiscussionContext {
  workspaceId: string;
  workspaceSlug: string;
  openItem: OpenWorkItem;
  readItem: () => WorkItem;
  discussion: Discussion;
  drafts: CommentDrafts;
  attachments: WorkItemAttachments;
  openAttachment: (attachmentId: string) => void;
  /** The comment that the address names. */
  linkedId: Readonly<Ref<string | undefined>>;
  /** Says what the user just did. */
  announce(outcome: CommentOutcome): Promise<void>;
  /**
   * Runs a change and announces what it returns. Throws a refusal only while `place` is still there to explain
   * it. The focus goes to `place`, or to the section without it, when the change took its control away.
   */
  perform(
    change: () => Promise<CommentOutcome | undefined>,
    place: HTMLElement | null,
  ): Promise<void>;
}

const DISCUSSION: InjectionKey<DiscussionContext> = Symbol("discussion");

export function provideDiscussionContext(context: DiscussionContext): void {
  provide(DISCUSSION, context);
}

export function useDiscussionContext(): DiscussionContext {
  const context = inject(DISCUSSION);
  if (!context) throw new Error("There is no discussion around this component");
  return context;
}
