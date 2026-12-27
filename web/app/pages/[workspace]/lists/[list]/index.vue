<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workItemMessages } from "~/messages/workItems";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(workItemMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const itemsId = useId();
const items = useTemplateRef("items");
</script>

<template>
  <div>
    <TreeNodePage
      v-slot="{ tree, node }"
      kind="list"
      :node-id="String(route.params.list)"
      :workspace-slug="workspace.slug"
    >
      <ListNavigation :workspace-slug="workspace.slug" :list-id="node.id" />
      <WorkItemCreation
        :key="node.id"
        :workspace="workspace"
        :tree="tree"
        :list="node"
        @created="items?.showNewest()"
      />
      <section :aria-labelledby="itemsId" class="space-y-4">
        <h2 :id="itemsId" class="text-xl font-semibold">{{ messages.list.title }}</h2>
        <WorkItemList
          :key="node.id"
          ref="items"
          :workspace="workspace"
          :place="{ listId: node.id }"
        />
      </section>
      <ListWorkflowSummary :key="node.id" :workspace="workspace" :list="node" />
    </TreeNodePage>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
