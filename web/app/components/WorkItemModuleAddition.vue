<script setup lang="ts">
import { moduleMessages } from "~/messages/modules";

/** Adds the open work item to one more module of its project, for `<WorkItemModulesProperty>`. */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  explain: (error: unknown) => string;
}>();
const emit = defineEmits<{ added: [module: string] }>();

const messages = useMessages(moduleMessages);
const { id: itemId, projectId } = props.item;
const { modules, failure, reload } = useModules(props.workspaceId, projectId);
const { add } = useModuleMembership(props.workspaceId, projectId);

const offered = computed(() =>
  modules.value
    ?.filter(({ id }) => !props.item.modules?.some((module) => module.id === id))
    .map(({ id, name, status }) => ({
      id,
      name,
      label: `${name} (${messages.value.statuses[status]})`,
    })),
);

function isOutdated(error: unknown): boolean {
  return isRefusal(error, "NOT_FOUND") || isRefusal(error, "MODULE_ARCHIVED");
}
</script>

<template>
  <WorkItemPlanAddition
    :open-item="openItem"
    :texts="messages.property"
    :offered="offered"
    :failure="failure"
    :reload="reload"
    :add="(moduleId) => add(moduleId, [itemId])"
    :is-outdated="isOutdated"
    :explain="explain"
    @added="emit('added', $event)"
  />
</template>
