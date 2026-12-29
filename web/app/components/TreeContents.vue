<script setup lang="ts">
import { treeMessages } from "~/messages/tree";

/** What is directly in the project, folder or page `container`, with links, in the order of the tree. */
const props = defineProps<{ tree: WorkspaceTree; container: TreeEntry; workspaceSlug: string }>();

const messages = useMessages(treeMessages);
const { nameEntry } = useTreeNames();

const items = computed(() =>
  props.tree.childrenOf(props.container.id).map((entry) => ({
    id: entry.id,
    entry,
    kind: messages.value.kinds[entry.kind],
    name: nameEntry(entry),
    icon: findEntryIcon(entry),
    path: findEntryPath(props.workspaceSlug, entry),
  })),
);
</script>

<template>
  <p v-if="items.length === 0" class="text-sm text-muted-foreground">
    {{ container.kind === "page" ? messages.contents.noSubpages : messages.contents.empty }}
  </p>
  <ul v-else class="max-w-2xl divide-y border-y text-sm">
    <li
      v-for="{ id, entry, kind, name, icon, path } in items"
      :key="id"
      class="flex touch-target items-center gap-2.5 py-2.5"
    >
      <component :is="icon" aria-hidden="true" class="size-4 shrink-0 text-muted-foreground" />
      <template v-if="path">
        <NuxtLink
          :to="path"
          class="inline-flex touch-target min-w-0 flex-1 items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
        >
          {{ name }}
        </NuxtLink>
        <RestrictedMark :entry="entry" class="size-4" />
        <span class="shrink-0 text-muted-foreground">{{ kind }}</span>
      </template>
      <div v-else class="min-w-0">
        <p class="font-medium">{{ name }}</p>
        <p class="text-muted-foreground">{{ messages.contents.pathOnly }}</p>
      </div>
    </li>
  </ul>
</template>
