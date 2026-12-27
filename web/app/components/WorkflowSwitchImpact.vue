<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workflowImpactMessages } from "~/messages/workflowImpact";

/**
 * Stands below the choice of a workflow for a project or list: what the unsaved choice touches, and the
 * replacements that it needs. Shows nothing when no list gets other statuses.
 */
const props = defineProps<{ workflowSwitch: WorkflowSwitch }>();

const messages = useMessages(workflowImpactMessages);
const workspace = useOpenWorkspace();
const { can } = useWorkspacePermissions(() => workspace.value);
const { preview, failure, isLoading, choices, reload } = props.workflowSwitch;

const canSeeRoles = computed(() => can("workspace.manage_roles") || can("workflow.manage"));
const isWorkflowGone = computed(() => rejectedFields(failure.value).includes("workflowId"));
/** Why the choice cannot be saved whatever the user adds. */
const obstacle = computed(() => {
  const { withoutWorkflow, withoutStatuses, unknownDefault } = messages.value.choice;
  const offer = preview.value?.offer;
  if (offer?.kind === "none") return withoutWorkflow;
  if (offer?.kind === "unknown") return unknownDefault;
  return offer?.kind === "statuses" && offer.statuses.length === 0 ? withoutStatuses : undefined;
});
</script>

<template>
  <div v-if="isLoading || failure || (preview && touchesLists(preview.impact))" class="space-y-5">
    <p v-if="isLoading" role="status" class="text-sm text-muted-foreground">
      {{ messages.impact.loading }}
    </p>
    <p v-if="isWorkflowGone" role="alert" class="text-sm text-destructive">
      {{ messages.choice.gone }}
    </p>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <div
      v-if="preview && touchesLists(preview.impact)"
      class="space-y-5 rounded-md border p-4"
      :aria-busy="isLoading"
    >
      <WorkflowImpactSummary :impact="preview.impact" :can-see-roles="canSeeRoles" />
      <Alert v-if="obstacle" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ obstacle }}</AlertDescription>
      </Alert>
      <StatusReplacementFields
        v-else-if="preview.offer.kind === 'statuses'"
        v-model="choices"
        :impact="preview.impact"
        :offered="preview.offer.statuses"
      />
      <p v-else-if="preview.impact.statuses.length > 0" class="text-sm">
        {{ messages.replacements.unneeded }}
      </p>
    </div>
  </div>
</template>
