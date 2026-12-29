<script setup lang="ts">
import { TextSelect } from "@lucide/vue";

import { pagePassageMessages } from "~/messages/pagePassages";

/** The text of the page that a thread is about, with the way there as long as the page has it. */
const props = defineProps<{ passage: NonNullable<CommentThread["passage"]> }>();

const messages = useMessages(pagePassageMessages);
const { activeId, lostIds, request, takeDraft } = usePagePassages();

const isLost = computed(() => !props.passage.place || lostIds.value.has(props.passage.id));
/** Without the text, there is nothing to lead to yet. */
const isTextOpen = computed(() => takeDraft.value !== undefined);

function show(): void {
  // A resolved thread is marked in the text only while somebody looks at it.
  activeId.value = props.passage.id;
  request.value = { id: props.passage.id, takesFocus: true };
}
</script>

<template>
  <PassageQuote :quote="passage.quote" :label="messages.quote">
    <p v-if="isLost" class="text-xs text-muted-foreground">{{ messages.lost }}</p>
    <Button
      v-else-if="isTextOpen"
      type="button"
      variant="link"
      size="sm"
      class="touch-target px-0"
      @click="show"
    >
      <TextSelect aria-hidden="true" />
      {{ messages.show }}
    </Button>
  </PassageQuote>
</template>
