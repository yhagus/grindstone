<script setup lang="ts">
import {
  AlarmClock,
  CircleCheck,
  Ellipsis,
  Link,
  Pencil,
  Pin,
  PinOff,
  SquarePen,
  Trash2,
  UserCheck,
  UserX,
} from "@lucide/vue";

import { automationRunMessages } from "~/messages/automationRuns";
import { commentMessages } from "~/messages/comments";
import { reminderMessages } from "~/messages/reminders";
import { workItemMessages } from "~/messages/workItems";

/** A comment of the discussion, with what the user can do with it. The first one of a thread stands for that. */
const props = defineProps<{ comment: WorkItemComment; thread: CommentThread }>();
/** More buttons, in the row below the text. */
defineSlots<{ default?(): unknown }>();

const messages = useMessages(commentMessages);
const itemTexts = useMessages(workItemMessages);
const runTexts = useMessages(automationRunMessages);
const { describeApiError } = useApiErrorMessages();
const { formatDateTime } = useDates();
const { workspaceSlug, discussion, drafts, linkedId, openAttachment, perform, subject } =
  useDiscussionContext();
const { canReadIn } = useAutomationAccess();
const { canCreate, openCreation } = useWorkItemCreation();
const reminderTexts = useMessages(reminderMessages);
const { openReminder } = useReminderForm();
const frame = useTemplateRef("frame");
const menuButton = useTemplateRef("menuButton");
const removal = useTemplateRef("removal");
const questionId = useId();

const isFirst = computed(() => props.comment.id === props.thread.comment.id);
const isLinked = computed(() => props.comment.id === linkedId.value);
const author = computed(
  () =>
    props.comment.author?.name ??
    props.comment.automation?.ruleName ??
    (props.comment.automation?.isHidden ? runTexts.value.hiddenActor : undefined) ??
    itemTexts.value.details.deletedUser,
);
const label = computed(() =>
  props.comment.isDeleted ? messages.value.deleted : messages.value.comment(author.value),
);
const editPlace = computed((): DraftPlace => `edit:${props.comment.id}`);
/** Somebody can lose the right to edit, or the comment, while they are typing. */
const isEditing = computed(
  () =>
    drafts.find(editPlace.value) !== undefined &&
    (props.comment.canEdit || drafts.isEdited(editPlace.value)),
);
const resolution = computed(() => {
  const { resolvedAt, resolvedBy } = props.thread;
  if (!isFirst.value || !resolvedAt) return undefined;
  const person = resolvedBy?.name ?? itemTexts.value.details.deletedUser;
  return messages.value.resolvedBy(person, formatDateTime(resolvedAt));
});

const canOpenRule = computed(() => {
  const listId = subject.readListId();
  return listId !== undefined && canReadIn(listId);
});

const isMenuOpen = ref(false);
const isAsking = ref(false);
const isAssigning = ref(false);
const isRunning = ref(false);
const failure = shallowRef<unknown>();
const problem = computed(() => {
  if (!failure.value) return undefined;
  if (isRefusal(failure.value, "NOT_FOUND")) return messages.value.actionGone;
  return describeApiError(failure.value);
});

async function run(change: () => Promise<CommentOutcome | undefined>): Promise<void> {
  if (isRunning.value) return;
  isRunning.value = true;
  failure.value = undefined;
  try {
    await perform(change, frame.value);
  } catch (error) {
    failure.value = error;
  } finally {
    isRunning.value = false;
  }
}

const actions = computed((): TreeAction[] => {
  const { actions: texts, followUp } = messages.value;
  const { comment, thread } = props;
  return [
    ...(comment.canEdit && !isEditing.value
      ? [{ id: "edit", label: texts.edit, icon: Pencil, group: "edit" as const, run: startEdit }]
      : []),
    ...(isFirst.value && thread.canPin
      ? [
          {
            id: "pin",
            label: thread.isPinned ? texts.unpin : texts.pin,
            icon: thread.isPinned ? PinOff : Pin,
            group: "place" as const,
            run: togglePin,
          },
        ]
      : []),
    ...(comment.canAssign
      ? [
          {
            id: "assign",
            label: comment.assignment ? followUp.reassign : followUp.assign,
            icon: UserCheck,
            group: "access" as const,
            run: startAssigning,
          },
        ]
      : []),
    ...(comment.canAssign && comment.assignment
      ? [
          {
            id: "unassign",
            label: followUp.unassign,
            icon: UserX,
            group: "access" as const,
            run: unassign,
          },
        ]
      : []),
    ...(comment.canConvert && canCreate.value
      ? [
          {
            id: "convert",
            label: followUp.convert,
            icon: SquarePen,
            group: "create" as const,
            run: convert,
          },
        ]
      : []),
    ...(comment.isDeleted
      ? []
      : [
          {
            id: "remind",
            label: reminderTexts.value.remindMe,
            icon: AlarmClock,
            group: "personal" as const,
            run: remind,
          },
        ]),
    ...(comment.canDelete
      ? [
          {
            id: "delete",
            label: texts.remove,
            icon: Trash2,
            group: "lifecycle" as const,
            run: askRemoval,
          },
        ]
      : []),
  ];
});

function startEdit(): void {
  drafts.open(editPlace.value, props.comment);
}

function togglePin(): Promise<void> {
  const isPinned = !props.thread.isPinned;
  return run(async () => {
    await discussion.pin(props.thread, isPinned);
    return isPinned ? "pinned" : "unpinned";
  });
}

function toggleResolution(): Promise<void> {
  const isResolved = props.thread.resolvedAt === undefined;
  return run(async () => {
    await discussion.resolve(props.thread, isResolved);
    return isResolved ? "resolved" : "reopened";
  });
}

function startAssigning(): void {
  isAssigning.value = true;
}

function unassign(): Promise<void> {
  return run(async () => {
    await discussion.assign(props.comment, undefined);
    return "unassigned";
  });
}

function completeAssignment(isDone: boolean): Promise<void> {
  return run(async () => {
    await discussion.completeAssignment(props.comment, isDone);
    return isDone ? "completed" : "uncompleted";
  });
}

function convert(): void {
  openCreation({ source: { ...subject.place, commentId: props.comment.id } });
}

function remind(): void {
  const { comment } = props;
  const source = subject.readReminderSource();
  openReminder({ source: { kind: "comment", isAvailable: true, ...source, comment } });
}

async function handleAssigningClosed(): Promise<void> {
  isAssigning.value = false;
  await nextTick();
  focusMenu();
}

function react(reaction: ReactionName, isOn: boolean): Promise<void> {
  return run(async () => {
    await discussion.react(props.comment, reaction, isOn);
    return undefined;
  });
}

async function askRemoval(): Promise<void> {
  failure.value = undefined;
  isAsking.value = true;
  await nextTick();
  removal.value?.focus();
}

async function remove(): Promise<void> {
  await run(async () => {
    await discussion.remove(props.comment);
    return "removed";
  });
  isAsking.value = false;
}

async function keep(): Promise<void> {
  if (isRunning.value) return;
  isAsking.value = false;
  await nextTick();
  focusMenu();
}

function focusMenu(): void {
  menuButton.value?.querySelector("button")?.focus();
}

async function handleEditClosed(): Promise<void> {
  await nextTick();
  frame.value?.focus({ preventScroll: true });
}
</script>

<template>
  <article
    ref="frame"
    :data-comment-id="comment.id"
    :aria-label="label"
    tabindex="-1"
    class="space-y-2 text-sm outline-none"
    :class="{ 'rounded-lg bg-theme-subtle p-3': isLinked }"
  >
    <p v-if="isLinked" class="flex items-center gap-1 text-xs font-medium text-theme-text">
      <Link aria-hidden="true" class="size-4 shrink-0" />{{ messages.link.title }}
    </p>
    <div class="flex items-start justify-between gap-2">
      <p v-if="comment.isDeleted" class="text-muted-foreground italic">{{ messages.deleted }}</p>
      <p v-else class="min-w-0 wrap-anywhere">
        <span class="font-medium">{{ author }}</span>{{ " " }}
        <span class="text-muted-foreground">
          <time :datetime="comment.createdAt">{{ formatDateTime(comment.createdAt) }}</time>
          <template v-if="comment.isEdited"> · {{ messages.edited }}</template>
        </span>
      </p>
      <span v-if="actions.length > 0" ref="menuButton" class="inline-flex shrink-0">
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          class="touch-target"
          aria-haspopup="menu"
          :aria-expanded="isMenuOpen"
          :aria-label="messages.actions.more(author)"
          @click="isMenuOpen = !isMenuOpen"
        >
          <Ellipsis aria-hidden="true" />
        </Button>
        <TreeMenu
          v-model:open="isMenuOpen"
          :label="messages.actions.more(author)"
          :actions="actions"
          :anchor="menuButton ?? undefined"
          @closed="focusMenu"
        />
      </span>
    </div>
    <AutomationSourceNote
      v-if="comment.automation && !comment.isDeleted"
      :workspace-slug="workspaceSlug"
      :source="comment.automation"
      :can-open="canOpenRule"
    />
    <ul
      v-if="(isFirst && thread.isPinned) || resolution"
      class="flex flex-wrap gap-x-3 gap-y-1 text-xs font-medium"
    >
      <li v-if="isFirst && thread.isPinned" class="flex items-center gap-1 text-theme-text">
        <Pin aria-hidden="true" class="size-4 shrink-0" />{{ messages.pinned }}
      </li>
      <li v-if="resolution" class="flex items-center gap-1 text-success">
        <CircleCheck aria-hidden="true" class="size-4 shrink-0" />
        <span class="wrap-anywhere">{{ resolution }}</span>
      </li>
    </ul>
    <CommentEdit v-if="isEditing" :comment="comment" @closed="handleEditClosed" />
    <LazyRichText
      v-else-if="!comment.isDeleted"
      :text="comment.body"
      surface="comment"
      :mentions="toRichTextNames(comment.mentions)"
      :attachments="toRichTextNames(comment.attachments)"
      :open-attachment="openAttachment"
    />
    <CommentFollowUp :comment="comment" :is-locked="isRunning" @complete="completeAssignment" />
    <div class="flex flex-wrap items-center gap-1 empty:hidden">
      <CommentReactions
        v-if="!comment.isDeleted"
        :comment="comment"
        :is-locked="isRunning"
        @react="react"
      />
      <slot />
      <Button
        v-if="isFirst && thread.canResolve"
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isRunning"
        @click="toggleResolution"
      >
        <CircleCheck aria-hidden="true" />
        {{ thread.resolvedAt ? messages.actions.reopen : messages.actions.resolve }}
      </Button>
    </div>
    <CommentAssignmentForm
      v-if="isAssigning && comment.canAssign"
      :comment="comment"
      @closed="handleAssigningClosed"
    />
    <div
      v-if="isAsking"
      ref="removal"
      role="group"
      tabindex="-1"
      :aria-labelledby="questionId"
      class="space-y-3 rounded-md border bg-background p-3 outline-none"
      @keydown.esc.stop.prevent="keep"
    >
      <p :id="questionId">
        {{
          isFirst && thread.replyCount > 0
            ? messages.removal.questionWithReplies
            : messages.removal.question
        }}
      </p>
      <div class="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="destructive"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isRunning"
          @click="remove"
        >
          {{ messages.actions.remove }}
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isRunning"
          @click="keep"
        >
          {{ messages.write.cancel }}
        </Button>
      </div>
    </div>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
  </article>
</template>
