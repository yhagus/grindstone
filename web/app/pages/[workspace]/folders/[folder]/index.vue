<script setup lang="ts">
import type { components } from "~/generated/api";
import { treeMessages } from "~/messages/tree";
import { workItemMessages } from "~/messages/workItems";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(treeMessages);
const itemTexts = useMessages(workItemMessages);
const contentsId = useId();
const itemsId = useId();
</script>

<template>
  <TreeNodePage
    v-slot="{ tree, node }"
    kind="folder"
    :node-id="String(route.params.folder)"
    :workspace-slug="workspace.slug"
  >
    <FolderNavigation :workspace-slug="workspace.slug" :folder="node" />
    <section :aria-labelledby="contentsId" class="space-y-4">
      <h2 :id="contentsId" class="text-xl font-semibold">{{ messages.contents.title }}</h2>
      <TreeContents :tree="tree" :container="node" :workspace-slug="workspace.slug" />
    </section>
    <section :aria-labelledby="itemsId" class="space-y-4">
      <h2 :id="itemsId" class="text-xl font-semibold">{{ itemTexts.list.title }}</h2>
      <WorkItemList :key="node.id" :workspace="workspace" :place="{ folderId: node.id }" />
    </section>
  </TreeNodePage>
</template>
