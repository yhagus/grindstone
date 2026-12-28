<script setup lang="ts">
import { Star } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/** Links of the navigation. With `favoriteIds`, each has a star that pins it. */
defineProps<{ links: NavigationLink[]; favoriteIds?: string[] }>();
const emit = defineEmits<{ toggleFavorite: [destinationId: string] }>();

const messages = useMessages(navigationMessages);
</script>

<template>
  <ul class="space-y-0.5">
    <li
      v-for="link in links"
      :key="link.id"
      class="group/link flex min-h-7 items-center rounded-md hover:bg-accent has-aria-[current=page]:bg-secondary"
    >
      <NuxtLink
        :to="link.path"
        class="flex touch-target min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1 text-muted-foreground aria-[current=page]:text-foreground"
      >
        <component
          :is="link.icon"
          aria-hidden="true"
          class="size-4 shrink-0 text-muted-foreground in-aria-[current=page]:text-primary"
        />
        <span class="min-w-0 wrap-anywhere">
          {{ link.label }}
          <span v-if="link.detail" class="block text-xs font-normal text-muted-foreground">
            {{ link.detail }}
          </span>
        </span>
        <UnreadCount :count="link.unreadCount" class="ml-auto" />
      </NuxtLink>
      <!-- Hidden only until a mouse is on the row, and never where a finger may be used too. -->
      <button
        v-if="favoriteIds"
        type="button"
        class="grid size-7 touch-target shrink-0 place-items-center rounded-md text-muted-foreground hover:text-foreground data-[pinned=true]:text-primary md:pointer-fine:not-any-pointer-coarse:data-[pinned=false]:not-focus-visible:not-group-hover/link:opacity-0"
        :aria-label="
          favoriteIds.includes(link.id)
            ? messages.favorites.remove(link.label)
            : messages.favorites.add(link.label)
        "
        :data-pinned="favoriteIds.includes(link.id)"
        @click="emit('toggleFavorite', link.id)"
      >
        <Star aria-hidden="true" class="size-4 in-data-[pinned=true]:fill-current" />
      </button>
    </li>
  </ul>
</template>
