<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";
import { workItemViewMessages } from "~/messages/workItemViews";

/** Loads more of one part of a public view, whose group has this `name`, empty without groups. */
const props = defineProps<{ part: PublicViewPart; name: string }>();
const emit = defineEmits<{ more: [] }>();

const messages = useMessages(publicationMessages);
const viewTexts = useMessages(workItemViewMessages);
const end = useTemplateRef("end");

/** The button is gone with the last page, so whoever pressed it continues here. */
watch(
  () => props.part.hasMore,
  async (hasMore) => {
    if (hasMore) return;
    await nextTick();
    end.value?.focus({ preventScroll: true });
  },
);
</script>

<template>
  <div v-if="part.hasMore || part.isExtended" class="space-y-1 text-sm">
    <p v-if="part.failure" role="alert" class="text-destructive">
      {{ messages.reading[part.failure].title }}. {{ messages.reading[part.failure].detail }}
    </p>
    <Button
      v-if="part.hasMore"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target max-w-full aria-disabled:opacity-50"
      :aria-disabled="part.isLoading"
      @click="emit('more')"
    >
      <span class="truncate">
        {{ name ? viewTexts.groupBy.more(name) : viewTexts.rows.more }}
      </span>
    </Button>
    <p v-else ref="end" role="status" tabindex="-1" class="text-muted-foreground outline-none">
      {{ messages.reading.view.allShown(name) }}
    </p>
  </div>
</template>
