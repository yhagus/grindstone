import type { commentMessages } from "~/messages/comments";

export type CommentOutcome = keyof typeof commentMessages.en.outcome;

/** The work item or page that a discussion is about, as far as the two differ. */
export interface DiscussionSubject {
  kind: "work_item" | "page";
  place: CommentPlace;
  /** Its files. Those that a comment brings along belong to it too. */
  attachments: OwnerAttachments;
  /** Shows the files again after one was added. */
  reloadFiles(): Promise<unknown>;
  /** Whether it is archived, so that nobody can write. */
  isReadOnly(): boolean;
  /** Where to look for the people to mention and assign. */
  readMentionPlace(): MentionPlace;
  /** What to call it in a reminder. */
  readReminderSource(): Pick<ReminderSource, "item" | "page">;
  /** The list whose automation rules can have written here, or `undefined` where none can. */
  readListId(): string | undefined;
  /** Starts a thread. */
  start(body: string): Promise<void>;
  /** Says why a comment was refused, when that is something that only this subject knows. */
  explainRefusal?(refusal: unknown): string | undefined;
}

/** What every part of a discussion shares. */
export interface DiscussionContext {
  workspaceId: string;
  workspaceSlug: string;
  subject: DiscussionSubject;
  discussion: Discussion;
  drafts: CommentDrafts;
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
