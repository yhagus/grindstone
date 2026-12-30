<script setup lang="ts">
import type { components } from "~/generated/api";
import { treeMessages } from "~/messages/tree";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(treeMessages);
const subpagesId = useId();
/** Another page starts this one afresh. */
const pageId = String(route.params.page).toLowerCase();

useLiveWorkspace(props.workspace.id);
const { tree } = useWorkspaceTree();
const { recordVisit } = useRecentPages();

const canOpen = computed(() => tree.value?.find(pageId)?.isPathOnly === false);
watch(
  canOpen,
  (isOpen) => {
    if (isOpen) void recordVisit(pageId);
  },
  { immediate: true },
);
</script>

<template>
  <TreeNodePage kind="page" :node-id="pageId" :workspace-slug="workspace.slug">
    <template #badge="{ node }">
      <PagePublicationBadge :workspace-id="workspace.id" :page-id="node.id" />
    </template>
    <template #actions="{ node }">
      <PageFollowing :workspace-id="workspace.id" :page-id="node.id" />
      <ReminderButton
        :source="{ kind: 'page', isAvailable: true, page: { id: node.id, title: node.name } }"
      />
    </template>
    <template #default="{ tree: known, node }">
      <OpenPage
        :workspace-id="workspace.id"
        :workspace-slug="workspace.slug"
        :page="{ id: node.id, title: node.name }"
        :is-archived="findArchivedProject(known, node) !== undefined"
      />
      <section :aria-labelledby="subpagesId" class="space-y-4">
        <h2 :id="subpagesId" class="text-xl font-semibold">{{ messages.contents.subpages }}</h2>
        <TreeContents :tree="known" :container="node" :workspace-slug="workspace.slug" />
      </section>
    </template>
  </TreeNodePage>
</template>
