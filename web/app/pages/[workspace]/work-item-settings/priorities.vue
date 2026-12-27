<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workItemSettingsMessages } from "~/messages/workItemSettings";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  canManage: boolean;
}>();

const messages = useMessages(workItemSettingsMessages);
const common = useMessages(commonMessages);
useHead({ title: () => messages.value.priorities.title });
const hasUnsavedEdits = collectUnsavedEdits();

const catalog = useWorkItemPriorities(props.workspace.id);
onScopeDispose(onTabReturn(() => void catalog.reload()));
</script>

<template>
  <div>
    <CatalogSection
      :catalog="catalog"
      :title="messages.priorities.title"
      :detail="messages.priorities.detail"
      :texts="messages.priorities.texts"
      :can-manage="canManage"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
