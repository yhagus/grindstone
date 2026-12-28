<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** The planned and active cycles of the open work item, which the user can change. */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(cycleMessages);
const { describeCycleRefusal } = useCycleRefusals();
const { remove } = useCycleMembership(props.workspaceId, props.item.projectId);

function explain(error: unknown): string {
  const { gone, inActiveCycle } = messages.value.property;
  if (isRefusal(error, "NOT_FOUND")) return gone;
  // The refusal is about this work item, so nobody needs a list of names.
  if (isRefusal(error, "WORK_ITEM_IN_ACTIVE_CYCLE")) return inActiveCycle;
  return describeCycleRefusal(error);
}
</script>

<template>
  <WorkItemPlansProperty
    :open-item="openItem"
    :item="item"
    field-key="cycles"
    :title="messages.title"
    :texts="messages.property"
    :plans="item.cycles ?? []"
    :to-path="(project, cycleId) => toCyclePath(workspaceSlug, project, cycleId)"
    :remove="(cycleId) => remove(cycleId, item.id)"
    :explain="explain"
  >
    <template #mark="{ plan }"><CycleStateMark :state="plan.state" /></template>
    <template #addition="{ handleAdded }">
      <WorkItemCycleAddition
        :workspace-id="workspaceId"
        :open-item="openItem"
        :item="item"
        :explain="explain"
        @added="handleAdded"
      />
    </template>
  </WorkItemPlansProperty>
</template>
