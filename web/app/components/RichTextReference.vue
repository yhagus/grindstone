<script setup lang="ts">
import { Paperclip } from "@lucide/vue";

import { richTextMessages } from "~/messages/richText";

/**
 * A person or a file that a text refers to. The name comes from `provideRichTextNames()`. The one in the
 * text itself can be of somebody whom the user may not see, so nothing shows that.
 */
const props = defineProps<{ kind: ReferenceKind; id: string }>();

const messages = useMessages(richTextMessages);
const { findName, openAttachment } = useRichTextNames();
const name = computed(() => findName(props.kind, props.id));
const label = computed(() => describeReference(props.kind, name.value, messages.value));
</script>

<template>
  <span v-if="kind === 'mention'" class="rich-text-reference" :data-unknown="!name || undefined">{{
    name ? `@${name}` : label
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
    <Paperclip aria-hidden="true" class="inline size-3.5 align-[-0.125em]" />{{ label }}
  </span>
</template>
