<script setup lang="ts">
import type { PageParticipant } from "~/composables/usePageText";
import { pageTextMessages } from "~/messages/pageText";

/** Who else has the page open. The names unfold, because a finger cannot point at a picture for them. */
const props = defineProps<{ participants: readonly PageParticipant[] }>();

const MOST_PICTURES = 5;

const messages = useMessages(pageTextMessages);
const pictured = computed(() => props.participants.slice(0, MOST_PICTURES));
const hiddenCount = computed(() => props.participants.length - pictured.value.length);
</script>

<template>
  <details v-if="participants.length > 0" class="relative">
    <summary
      class="flex touch-target cursor-pointer list-none items-center justify-end rounded-full [&::-webkit-details-marker]:hidden"
      :title="participants.map(({ name }) => name).join(', ')"
    >
      <span class="sr-only">{{ messages.participants(participants.length) }}</span>
      <PersonAvatar
        v-for="{ id, name, color } in pictured"
        :key="id"
        :name="name"
        :color="color"
        class="-ml-1 ring-2 ring-background"
      />
      <span v-if="hiddenCount > 0" aria-hidden="true" class="pl-1 text-xs text-muted-foreground">
        {{ messages.more(hiddenCount) }}
      </span>
    </summary>
    <ul
      class="absolute right-0 z-20 mt-1 max-h-64 w-max max-w-64 space-y-2 overflow-y-auto rounded-xl bg-popover p-3 text-sm text-popover-foreground shadow-menu"
    >
      <li v-for="{ id, name, color } in participants" :key="id" class="flex items-center gap-2">
        <PersonAvatar :name="name" :color="color" />
        <span class="min-w-0 wrap-anywhere">{{ name }}</span>
      </li>
    </ul>
  </details>
</template>
