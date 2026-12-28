<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** Adds the open work item to one more cycle of its project, for `<WorkItemCyclesProperty>`. */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  explain: (error: unknown) => string;
}>();
const emit = defineEmits<{ added: [cycle: string] }>();

const messages = useMessages(cycleMessages);
const { id: itemId, projectId } = props.item;
const { cycles, failure, reload } = useCycles(props.workspaceId, projectId);
const { add } = useCycleMembership(props.workspaceId, projectId);

const offered = computed(() =>
  cycles.value
    ?.filter(
      ({ id, state }) => state !== "CLOSED" && !props.item.cycles?.some((cycle) => cycle.id === id),
    )
    .map(({ id, name, state }) => ({
      id,
      name,
      label: `${name} (${messages.value.states[state]})`,
    })),
);

function isOutdated(error: unknown): boolean {
  return isRefusal(error, "NOT_FOUND") || isRefusal(error, "CYCLE_CLOSED");
}
</script>

<template>
  <WorkItemPlanAddition
    :open-item="openItem"
    :texts="messages.property"
    :offered="offered"
    :failure="failure"
    :reload="reload"
    :add="(cycleId) => add(cycleId, [itemId])"
    :is-outdated="isOutdated"
    :explain="explain"
    @added="emit('added', $event)"
  />
</template>
