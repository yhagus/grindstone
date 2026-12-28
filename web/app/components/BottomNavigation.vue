<script setup lang="ts">
import { navigationMessages } from "~/messages/navigation";

/**
 * The frequent destinations of `identity`, without hidden sections, along the bottom of a narrow screen. It takes a place of its
 * own after the page, so the end of a page is never behind it.
 */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
const { shown } = useSidebarSections(props.identity);
const links = computed(() =>
  shown.value.flatMap((section) => section.links).filter(({ isFrequent }) => isFrequent),
);
</script>

<template>
  <nav
    v-if="links.length > 0"
    :aria-label="messages.frequent"
    class="sticky bottom-0 z-20 border-t bg-background pb-[env(safe-area-inset-bottom)] md:hidden"
  >
    <ul class="flex">
      <li v-for="link in links" :key="link.id" class="min-w-0 flex-1">
        <NuxtLink
          :to="link.path"
          class="relative flex touch-target flex-col items-center gap-1 px-1 py-2 text-center text-xs font-medium text-muted-foreground -outline-offset-2 aria-[current=page]:text-primary"
        >
          <component :is="link.icon" aria-hidden="true" class="size-5 shrink-0" />
          <span class="max-w-full wrap-anywhere">{{ link.label }}</span>
          <span class="absolute top-1 left-1/2 ml-1 flex"
            ><UnreadCount :count="link.unreadCount"
          /></span>
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
