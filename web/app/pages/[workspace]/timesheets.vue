<script setup lang="ts">
import type { components } from "~/generated/api";
import { timesheetMessages } from "~/messages/timesheets";

/** The recorded time that the user may view, for a period and filters that the address names. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const messages = useMessages(timesheetMessages);
const { can, isLoaded } = useWorkspacePermissions(() => props.workspace);
const { tree } = useWorkspaceTree();
const period = useTimesheetPeriod();
const { query, detail } = period;

useHead({ title: () => messages.value.title });

/** Not before both answers are there, because a grant can be for a single project. */
const seesOnlyOwn = computed(
  () =>
    isLoaded.value &&
    tree.value !== undefined &&
    !can(VIEW_TIME_OF_OTHERS) &&
    !holdsSomewhere(tree.value, [VIEW_TIME_OF_OTHERS]),
);
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)">
      <p v-if="seesOnlyOwn" class="text-sm">{{ messages.onlyOwn }}</p>
    </PageHeading>
    <TimesheetToolbar :workspace-id="workspace.id" :period="period" :sees-only-own="seesOnlyOwn" />
    <TimesheetReport
      v-if="query"
      :workspace="workspace"
      :query="query"
      :detail="detail"
      :sees-only-own="seesOnlyOwn"
    />
    <p v-else class="text-muted-foreground">{{ messages.period.nothing }}</p>
  </div>
</template>
