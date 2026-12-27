<script setup lang="ts">
import { Lock } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Marks a private project or a restricted folder. Absent for everything else. Give it a size. */
const props = defineProps<{ entry: TreeEntry }>();

const messages = useMessages(treeMessages);
const label = computed(() => {
  const { entry } = props;
  if (entry.isPathOnly || !entry.isRestricted || entry.kind === "list") return undefined;
  return messages.value.marks[entry.kind];
});
</script>

<template>
  <span
    v-if="label"
    role="img"
    :aria-label="label"
    :title="label"
    class="inline-flex shrink-0 text-muted-foreground"
  >
    <Lock aria-hidden="true" class="size-full" />
  </span>
</template>
