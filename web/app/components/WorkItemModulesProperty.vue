<script setup lang="ts">
import { moduleMessages } from "~/messages/modules";

/** The modules of the open work item, without the archived ones, which the user can change. */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(moduleMessages);
const { describeModuleRefusal } = useModuleRefusals();
const { remove } = useModuleMembership(props.workspaceId, props.item.projectId);

function explain(error: unknown): string {
  if (isRefusal(error, "NOT_FOUND")) return messages.value.property.gone;
  return describeModuleRefusal(error);
}
</script>

<template>
  <WorkItemPlansProperty
    :open-item="openItem"
    :item="item"
    field-key="modules"
    :title="messages.title"
    :texts="messages.property"
    :plans="item.modules ?? []"
    :to-path="(project, moduleId) => toModulePath(workspaceSlug, project, moduleId)"
    :remove="(moduleId) => remove(moduleId, item.id)"
    :explain="explain"
  >
    <template #addition="{ handleAdded }">
      <WorkItemModuleAddition
        :workspace-id="workspaceId"
        :open-item="openItem"
        :item="item"
        :explain="explain"
        @added="handleAdded"
      />
    </template>
  </WorkItemPlansProperty>
</template>
