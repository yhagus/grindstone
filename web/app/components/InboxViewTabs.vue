<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** The views of the inbox. Each is a link, so that it has an address, with its unread notifications. */
const props = defineProps<{ view: InboxView }>();

const messages = useMessages(inboxMessages);
const { counts } = useInboxCounts();
const row = useTemplateRef("row");

/** The open tab can be out of sight on a narrow screen. */
watch(
  () => props.view,
  async () => {
    await nextTick();
    row.value
      ?.querySelector("[aria-current='page']")
      ?.scrollIntoView({ block: "nearest", inline: "nearest" });
  },
  { immediate: true },
);
</script>

<template>
  <nav :aria-label="messages.tabs" class="border-b">
    <ul ref="row" class="-mb-px flex min-h-9 [scrollbar-width:thin] items-stretch overflow-x-auto">
      <li v-for="name in INBOX_VIEWS" :key="name" class="flex shrink-0">
        <NuxtLink
          :to="{ query: { view: name === 'all' ? undefined : name } }"
          :aria-current="view === name ? 'page' : undefined"
          class="flex touch-target items-center gap-1 border-b-2 border-transparent px-2 text-xs font-semibold whitespace-nowrap text-muted-foreground -outline-offset-2 hover:text-foreground aria-[current=page]:border-foreground aria-[current=page]:text-foreground"
        >
          {{ messages.views[name] }}
          <UnreadCount :count="countUnread(counts, name)" />
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
