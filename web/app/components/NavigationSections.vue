<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";

/** The links of the navigation. A section with a title folds. The parent names the navigation. */
defineProps<{ sections: NavigationSection[]; expandedGroups: string[] }>();
const emit = defineEmits<{ toggle: [sectionId: string] }>();

const idPrefix = useId();
</script>

<template>
  <div class="space-y-4 text-sm">
    <div v-for="{ id, title, links } in sections" :key="id" class="space-y-1">
      <button
        v-if="title"
        type="button"
        class="flex touch-target w-full items-center justify-between gap-2 rounded-md px-2 py-1 text-left text-xs font-medium text-muted-foreground hover:bg-accent hover:text-accent-foreground"
        :aria-expanded="expandedGroups.includes(id)"
        :aria-controls="`${idPrefix}-${id}`"
        @click="emit('toggle', id)"
      >
        {{ title }}
        <ChevronDown
          aria-hidden="true"
          class="size-3.5 shrink-0 transition-transform"
          :class="{ '-rotate-90': !expandedGroups.includes(id) }"
        />
      </button>
      <ul
        v-show="!title || expandedGroups.includes(id)"
        :id="`${idPrefix}-${id}`"
        :aria-label="title"
        class="space-y-0.5"
      >
        <li v-for="link in links" :key="link.id">
          <NuxtLink
            :to="link.path"
            class="flex touch-target items-center gap-2.5 rounded-md px-2 py-1.5 font-medium hover:bg-accent aria-[current=page]:bg-accent aria-[current=page]:text-accent-foreground"
          >
            <component
              :is="link.icon"
              aria-hidden="true"
              class="size-4 shrink-0 text-muted-foreground in-aria-[current=page]:text-primary"
            />
            <span class="min-w-0 wrap-anywhere">{{ link.label }}</span>
          </NuxtLink>
        </li>
      </ul>
    </div>
  </div>
</template>
