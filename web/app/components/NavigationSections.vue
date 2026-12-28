<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";

/**
 * The links of the navigation. A section with a title folds. The parent names the navigation. With
 * `favoriteIds`, the links can be pinned.
 */
defineProps<{
  sections: NavigationSection[];
  collapsedGroups: string[];
  favoriteIds?: string[];
}>();
const emit = defineEmits<{
  toggle: [sectionId: string];
  toggleFavorite: [destinationId: string];
}>();

const idPrefix = useId();
</script>

<template>
  <div v-for="{ id, title, links } in sections" :key="id" class="space-y-1">
    <button
      v-if="title"
      type="button"
      class="flex touch-target min-h-7 w-full items-center justify-between gap-2 rounded-md px-2 py-1 text-left text-xs font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground"
      :aria-expanded="!collapsedGroups.includes(id)"
      :aria-controls="`${idPrefix}-${id}`"
      @click="emit('toggle', id)"
    >
      {{ title }}
      <ChevronDown
        aria-hidden="true"
        class="size-4 shrink-0 transition-transform"
        :class="{ '-rotate-90': collapsedGroups.includes(id) }"
      />
    </button>
    <NavigationLinks
      v-show="!title || !collapsedGroups.includes(id)"
      :id="`${idPrefix}-${id}`"
      :aria-label="title"
      :links="links"
      :favorite-ids="favoriteIds"
      @toggle-favorite="emit('toggleFavorite', $event)"
    />
  </div>
</template>
