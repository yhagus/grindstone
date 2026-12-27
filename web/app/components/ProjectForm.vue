<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { projectMessages } from "~/messages/projects";

/**
 * Creates a project with its first list and opens it. The user becomes its lead. A private one gives them
 * roles in it, so the API asks for `membership.assign_roles` in the workspace too, which `canAssignRoles`
 * tells.
 */
const props = defineProps<{
  workspace: { id: string; slug: string };
  canAssignRoles: boolean;
  workflows: readonly Workflow[];
  /** Loads `workflows` again. */
  reloadWorkflows: () => Promise<void>;
}>();

const { $api } = useNuxtApp();
const messages = useMessages(projectMessages);
const openFromHere = useNavigationFromHere();

const name = ref("");
const identifier = ref("");
const description = ref("");
const icon = ref("");
const timeZone = ref(readDeviceTimeZone());
const workflowId = ref("");
const chosenVisibility = ref<ProjectVisibility>("workspace");
/** The user can lose the permission after they chose. */
const visibility = computed<ProjectVisibility>({
  get: () => (props.canAssignRoles ? chosenVisibility.value : "workspace"),
  set: (chosen) => {
    chosenVisibility.value = chosen;
  },
});

// The identifier follows the name until the user writes their own.
watch(name, (current, previous) => {
  if (identifier.value === suggestIdentifier(previous)) {
    identifier.value = suggestIdentifier(current);
  }
});

async function createProject(): Promise<Project> {
  const params = { path: { workspaceId: props.workspace.id } };
  const body = {
    name: name.value,
    identifier: identifier.value.toUpperCase(),
    description: description.value,
    icon: icon.value,
    timeZone: timeZone.value,
    visibility: visibility.value,
    workflowId: workflowId.value,
    listName: messages.value.create.firstList,
  };
  try {
    return await unwrap($api.POST("/api/v1/workspaces/{workspaceId}/projects", { params, body }));
  } catch (refusal) {
    // The chosen workflow was deleted, so it is not offered any more.
    if (rejectedFields(refusal).includes("workflowId")) await props.reloadWorkflows();
    throw refusal;
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const project = await createProject();
  await openFromHere(`/${props.workspace.slug}/projects/${project.identifier}`);
});
const {
  name: nameError,
  identifier: identifierError,
  description: descriptionError,
  timeZone: timeZoneError,
  lead: leadError,
  workflow: workflowError,
  problem: otherProblem,
} = useProjectFormErrors(error, () => visibility.value);
// The form has no field for the lead, who is the user.
const problem = computed(() =>
  leadError.value ? messages.value.create.withoutAccess : otherProblem.value,
);
</script>

<template>
  <div class="space-y-5">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>

    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="max-w-sm space-y-5" novalidate @submit.prevent="submit">
      <ProjectFields
        v-model:name="name"
        v-model:identifier="identifier"
        v-model:description="description"
        v-model:icon="icon"
        :identifier-hint="messages.fields.identifierHint"
        :name-error="nameError"
        :identifier-error="identifierError"
        :description-error="descriptionError"
      />
      <SelectField
        v-model="timeZone"
        :name="messages.fields.timeZone"
        :options="nameTimeZones(timeZone)"
        :error="timeZoneError"
      />
      <WorkflowField
        v-model="workflowId"
        :name="messages.fields.workflow"
        :none="messages.fields.noWorkflow"
        :workflows="workflows"
        :hint="messages.fields.workflowHint"
        :error="workflowError"
      />
      <ChoiceGroup
        v-if="canAssignRoles"
        v-model="visibility"
        :name="messages.fields.visibility"
        :options="messages.visibilities"
        :hint="messages.fields.visibilityHint"
      />
      <div v-else class="space-y-2 text-sm">
        <p class="font-medium">{{ messages.fields.visibility }}</p>
        <p>{{ messages.visibilities[visibility] }}</p>
        <p class="text-muted-foreground">{{ messages.create.privateNotPermitted }}</p>
      </div>
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
      </Button>
    </form>
  </div>
</template>
