<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";
import { workflowMessages } from "~/messages/workflows";

/** Gives a list a workflow of its own, or lets it follow the default of its project. */
const props = defineProps<{ tree: WorkspaceTree; list: ReachedNode }>();
const emit = defineEmits<{ changed: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(treeMessages);
const workflowTexts = useMessages(workflowMessages);
const { workspaceId } = props.tree;
const { projectId } = props.list;
const { workflows, failure, reload } = useWorkflowList(workspaceId);
const { chooseWorkflow } = useTreeRequests(workspaceId);
const { loadListImpact } = useWorkflowRequests(workspaceId);
const { describeImpactRefusal } = useImpactRefusals();

function canReadProject(): boolean {
  return props.tree.find(projectId)?.isPathOnly === false;
}

async function loadDefaultWorkflowId(): Promise<string> {
  const params = { path: { workspaceId, projectId } };
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
  return (await unwrap($api.GET(path, { params }))).workflowId;
}

/** The default of the project. Nobody tells it to those who only reach something inside. */
const { data: defaultWorkflowId } = useAsyncData(
  `workspace:${workspaceId}:project-workflow:${projectId}`,
  loadDefaultWorkflowId,
  { enabled: canReadProject },
);
const followText = computed(() => {
  const { follow, followNone, followUnknown } = messages.value.workflow;
  if (defaultWorkflowId.value === "") return followNone;
  const followed = workflows.value?.find(({ id }) => id === defaultWorkflowId.value);
  return followed ? follow(followed.name) : followUnknown;
});

/** `undefined` until the user chooses something else than what is saved. */
const ownChoice = ref<string>();
/** Follows the list as long as the user has not chosen, so that saving never reverts somebody else's choice. */
const chosenId = computed({
  get: () => ownChoice.value ?? props.list.workflowId,
  set: (workflowId) => {
    ownChoice.value = workflowId === props.list.workflowId ? undefined : workflowId;
  },
});
const workflowSwitch = useWorkflowSwitch(workspaceId, {
  readChoice: () => (chosenId.value === props.list.workflowId ? undefined : chosenId.value),
  readUpdatedAt: () => props.list.updatedAt,
  loadImpact: (workflowId) => loadListImpact(props.list.id, workflowId),
  async findNextWorkflowId(workflowId) {
    if (workflowId) return workflowId;
    if (!canReadProject()) return undefined;
    // Somebody can have changed it since the form opened.
    defaultWorkflowId.value = await loadDefaultWorkflowId();
    return defaultWorkflowId.value;
  },
  reloadWorkflows: reload,
});
const { canSave } = workflowSwitch;
const { isSubmitting, error, submit } = useTreeSubmission(
  () => props.list,
  async (updatedAt) => {
    if (!canSave.value) return;
    if (chosenId.value !== props.list.workflowId) {
      await workflowSwitch.send((fields) =>
        chooseWorkflow(props.list, updatedAt, chosenId.value, fields),
      );
    }
    emit("changed");
  },
);
const { problem: treeProblem } = useTreeErrors(
  error,
  () => messages.value.workflow.changedMeanwhile,
);
const workflowError = computed(() =>
  rejectedFields(error.value).includes("workflowId") ? messages.value.workflow.gone : undefined,
);
const problem = computed(() =>
  workflowError.value ? undefined : (describeImpactRefusal(error.value) ?? treeProblem.value),
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!workflows" role="status" class="text-sm text-muted-foreground">
    {{ workflowTexts.list.loading }}
  </p>
  <form v-else class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <WorkflowField
      v-model="chosenId"
      :name="messages.workflow.field"
      :none="followText"
      :workflows="workflows"
      :error="workflowError"
    />
    <WorkflowSwitchImpact :workflow-switch="workflowSwitch" />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting || !canSave"
    >
      {{ isSubmitting ? messages.workflow.submitting : messages.workflow.submit }}
    </Button>
  </form>
</template>
