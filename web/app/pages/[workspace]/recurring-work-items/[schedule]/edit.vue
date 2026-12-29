<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  schedule: RecurringWorkItem;
  show: (current: RecurringWorkItem) => Promise<void>;
}>();

const route = useRoute();
const messages = useMessages(recurringWorkItemMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const schedulePath = computed(() =>
  toRecurringWorkItemPath(props.workspace.slug, props.schedule.id),
);
useHead({ title: () => messages.value.edit.title(props.schedule.name) });
announceBreadcrumbs(() => [
  { label: props.schedule.name, path: schedulePath.value },
  { label: messages.value.edit.open, path: route.path },
]);

const obstacle = computed(() => findScheduleObstacle(props.tree, props.schedule));
const canEdit = computed(() => !obstacle.value || obstacle.value === "trashed");
</script>

<template>
  <div class="space-y-6">
    <PageHeading
      :title="messages.edit.title(schedule.name)"
      :detail="messages.edit.detail"
      class="wrap-anywhere"
    />
    <!-- The form stays when the right goes, so that nobody loses what they typed. -->
    <RecurringWorkItemForm
      v-if="canEdit || hasUnsavedEdits"
      :workspace="workspace"
      :tree="tree"
      :schedule="schedule"
      :show="show"
    />
    <template v-else>
      <p v-if="obstacle">{{ messages.obstacles[obstacle] }}</p>
      <NuxtLink
        :to="schedulePath"
        :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
      >
        {{ messages.edit.cancel }}
      </NuxtLink>
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
