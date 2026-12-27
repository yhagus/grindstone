<script setup lang="ts">
import type { components } from "~/generated/api";
import { treeMessages } from "~/messages/tree";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(treeMessages);
const contentsId = useId();
</script>

<template>
  <TreeNodePage
    v-slot="{ tree, node }"
    kind="folder"
    :node-id="String(route.params.folder)"
    :workspace-slug="workspace.slug"
  >
    <section :aria-labelledby="contentsId" class="space-y-4">
      <h2 :id="contentsId" class="text-xl font-semibold">{{ messages.contents.title }}</h2>
      <TreeContents :tree="tree" :container="node" :workspace-slug="workspace.slug" />
    </section>
  </TreeNodePage>
</template>
