<script setup lang="ts">
import { Paperclip } from "@lucide/vue";

import { richTextMessages } from "~/messages/richText";

/**
 * A person or a file that a text refers to. The name comes from `provideRichTextNames()`. The one in the
 * text itself can be of somebody whom the user may not see, so nothing shows that.
 */
const props = defineProps<{ kind: "mention" | "attachment"; id: string }>();

const messages = useMessages(richTextMessages);
const { namePerson, nameAttachment, openAttachment } = useRichTextNames();
const name = computed(() =>
  props.kind === "mention" ? namePerson(props.id) : nameAttachment(props.id),
);
</script>

<template>
  <span v-if="kind === 'mention'" class="rich-text-reference" :data-unknown="!name || undefined">{{
    name ? `@${name}` : messages.someone
  }}</span>
  <button
    v-else-if="name && openAttachment"
    type="button"
    class="rich-text-reference underline underline-offset-2"
    :aria-label="messages.downloadFile(name)"
    @click="openAttachment(id)"
  >
    <Paperclip aria-hidden="true" class="inline size-3.5 align-[-0.125em]" />{{ name }}
  </button>
  <span v-else class="rich-text-reference" :data-unknown="!name || undefined">
    <Paperclip aria-hidden="true" class="inline size-3.5 align-[-0.125em]" />{{
      name ?? messages.file
    }}
  </span>
</template>
