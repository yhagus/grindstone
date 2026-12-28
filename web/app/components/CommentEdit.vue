<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commentMessages } from "~/messages/comments";

/** Edits a comment. When somebody else changes it meanwhile, nothing is saved before the user decides. */
const props = defineProps<{ comment: WorkItemComment }>();
const emit = defineEmits<{ closed: [] }>();

const messages = useMessages(commentMessages);
const { discussion, drafts } = useDiscussionContext();

const place = computed((): DraftPlace => `edit:${props.comment.id}`);
const mentions = computed(() => toRichTextNames(props.comment.mentions));
const references = computed(() => toRichTextNames(props.comment.attachments));
const blocked = computed(() => {
  if (props.comment.isDeleted) return messages.value.write.gone;
  return props.comment.canEdit ? undefined : messages.value.write.forbidden;
});
const isContested = computed(
  () =>
    !blocked.value &&
    drafts.isEdited(place.value) &&
    drafts.find(place.value)?.updatedAt !== props.comment.updatedAt,
);

// Without an edit yet, the form goes on with the present text.
watch(
  () => props.comment.updatedAt,
  () => {
    if (!drafts.isEdited(place.value) && !props.comment.isDeleted) {
      drafts.open(place.value, props.comment);
    }
  },
);

async function save(body: string): Promise<CommentOutcome> {
  // Whoever sends a contested text has seen what it replaces. Otherwise, the API finds out whether the text is
  // still the one that the edit started from.
  const { updatedAt } = isContested.value
    ? props.comment
    : { ...props.comment, ...drafts.find(place.value) };
  await discussion.edit(props.comment, updatedAt, body);
  return "edited";
}
</script>

<template>
  <CommentForm
    :place="place"
    :label="messages.write.edit"
    :submit="messages.write.save"
    :mentions="mentions"
    :references="references"
    :blocked="blocked"
    :is-contested="isContested"
    :send="save"
    @closed="emit('closed')"
  >
    <template #default="{ submit, isSending }">
      <Alert v-if="isContested && !isSending" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>
          <p>{{ messages.write.changed }}</p>
          <p>{{ messages.write.storedNow }}</p>
          <LazyRichText
            class="text-foreground"
            :text="comment.body"
            surface="comment"
            :mentions="mentions"
            :attachments="references"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="mt-2 touch-target text-foreground"
            @click="submit"
          >
            {{ messages.write.saveAnyway }}
          </Button>
        </AlertDescription>
      </Alert>
    </template>
  </CommentForm>
</template>
