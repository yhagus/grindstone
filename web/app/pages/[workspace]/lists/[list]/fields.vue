<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { fieldSettingsMessages } from "~/messages/fieldSettings";

defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(fieldSettingsMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
</script>

<template>
  <div>
    <TreeNodePage
      v-slot="{ tree, node }"
      kind="list"
      :node-id="String(route.params.list)"
      :workspace-slug="workspace.slug"
      :subpage="{ label: messages.listPage.title, path: '/fields' }"
    >
      <ListNavigation :workspace-slug="workspace.slug" :list-id="node.id" />
      <ListFieldSettings :key="node.id" :workspace="workspace" :tree="tree" :list="node" />
    </TreeNodePage>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
