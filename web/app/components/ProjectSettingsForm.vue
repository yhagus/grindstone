<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { projectMessages } from "~/messages/projects";

/**
 * Changes a project. The API asks for `project.update` there, and for `membership.assign_roles` to change
 * who can see it. It refuses an edit that started before somebody else's change. The form then shows the
 * current settings with the edit on top, and the user decides whether to save that.
 */
const props = defineProps<{
  workspaceId: string;
  project: Project;
  members: readonly WorkspaceMember[];
  workflows: readonly Workflow[];
  /** Loads `workflows` again. */
  reloadWorkflows: () => Promise<void>;
}>();
/** The API reported a state of the project that the page may not show yet. */
const emit = defineEmits<{ changed: [project: Project] }>();

const { $api } = useNuxtApp();
const { loadProjectImpact } = useWorkflowRequests(props.workspaceId);
const messages = useMessages(projectMessages);
const generalId = useId();
const peopleId = useId();
const workflowId = useId();
const accessId = useId();
const featuresId = useId();
const timeTrackingTitleId = useId();
const timeTrackingId = useId();

/** The state that the edit started from, which can be older than `props.project`. */
const original = shallowRef(props.project);
const settings = ref(readProjectSettings(props.project));
const isSaved = ref(false);

/** What the form would save now. The identifier is typed in any case. */
const entered = computed(() => ({
  ...settings.value,
  identifier: settings.value.identifier.toUpperCase(),
}));
const edits = computed(() => findProjectEdits(readProjectSettings(original.value), entered.value));
const isEdited = computed(() => Object.keys(edits.value).length > 0);
reportUnsavedEdits(isEdited);
const canChangeVisibility = computed(() =>
  props.project.permissions.includes("membership.assign_roles"),
);
const availableFeatures = computed(() =>
  props.project.features.filter(({ available }) => available).map(({ key }) => key),
);

const workflowSwitch = useWorkflowSwitch(props.workspaceId, {
  readChoice: () => edits.value.workflowId,
  readUpdatedAt: () => original.value.updatedAt,
  loadImpact: (chosenId) => loadProjectImpact(props.project.id, chosenId),
  findNextWorkflowId: async (chosenId) => chosenId,
  reloadWorkflows: () => props.reloadWorkflows(),
});
const { canSave } = workflowSwitch;

// The page loads the project again from time to time. An edit in progress keeps its own start, so that
// the API can tell when it is out of date. A change of something else, such as the types of its work
// items, takes nothing from the edit.
watch(
  () => props.project,
  (project) => {
    if (project.updatedAt === original.value.updatedAt) return;
    const before = readProjectSettings(original.value);
    const isChangedHere = !isSame(before, readProjectSettings(project));
    if (isEdited.value && isChangedHere) return;
    if (isChangedHere) isSaved.value = false;
    continueFrom(project, before);
  },
);

/** Shows `project`, with what the user changed since `before` on top. */
function continueFrom(project: Project, before: ProjectSettings): void {
  const later = findProjectEdits(before, entered.value);
  original.value = project;
  settings.value = { ...readProjectSettings(project), ...later };
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value || !canSave.value) return;
  isSaved.value = false;
  const params = { path: { workspaceId: props.workspaceId, projectId: props.project.id } };
  const sent = entered.value;
  const body = { ...edits.value, updatedAt: original.value.updatedAt };
  try {
    const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}";
    const saved = await workflowSwitch.send((fields) =>
      unwrap($api.PATCH(path, { params, body: { ...body, ...fields } })),
    );
    // The user may have gone on while the request was on its way.
    continueFrom(saved, sent);
    isSaved.value = true;
    emit("changed", saved);
  } catch (failure) {
    if (!isRefusal(failure, "PROJECT_CHANGED")) throw failure;
    const current = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}", { params }),
    );
    continueFrom(current, readProjectSettings(original.value));
    emit("changed", current);
    throw failure;
  }
});
const {
  name: nameError,
  identifier: identifierError,
  description: descriptionError,
  timeZone: timeZoneError,
  lead: leadError,
  defaultAssignee: defaultAssigneeError,
  workflow: workflowError,
  problem,
} = useProjectFormErrors(error, () => settings.value.visibility);

function discard(): void {
  settings.value = readProjectSettings(original.value);
  error.value = undefined;
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-xl space-y-10" novalidate @submit.prevent="submit">
    <section :aria-labelledby="generalId" class="space-y-5">
      <h2 :id="generalId" class="text-xl font-semibold">{{ messages.settings.general }}</h2>
      <ProjectFields
        v-model:name="settings.name"
        v-model:identifier="settings.identifier"
        v-model:description="settings.description"
        v-model:icon="settings.icon"
        :identifier-hint="messages.settings.identifierHint"
        :name-error="nameError"
        :identifier-error="identifierError"
        :description-error="descriptionError"
      />
      <SelectField
        v-model="settings.timeZone"
        :name="messages.fields.timeZone"
        :options="nameTimeZones(settings.timeZone)"
        :error="timeZoneError"
      />
    </section>

    <section :aria-labelledby="peopleId" class="space-y-5">
      <div class="space-y-1">
        <h2 :id="peopleId" class="text-xl font-semibold">{{ messages.settings.people }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.settings.peopleDetail }}</p>
      </div>
      <ProjectPersonField
        v-model="settings.leadId"
        :name="messages.fields.lead"
        :members="members"
        :error="leadError"
      />
      <ProjectPersonField
        v-model="settings.defaultAssigneeId"
        :name="messages.fields.defaultAssignee"
        :members="members"
        :hint="messages.fields.defaultAssigneeHint"
        :error="defaultAssigneeError"
      />
    </section>

    <section :aria-labelledby="workflowId" class="space-y-5">
      <h2 :id="workflowId" class="text-xl font-semibold">{{ messages.settings.workflow }}</h2>
      <WorkflowField
        v-model="settings.workflowId"
        :name="messages.fields.workflow"
        :none="messages.fields.noWorkflow"
        :workflows="workflows"
        :hint="messages.fields.workflowHint"
        :error="workflowError"
      />
      <WorkflowSwitchImpact :workflow-switch="workflowSwitch" />
    </section>

    <section :aria-labelledby="accessId" class="space-y-5">
      <h2 :id="accessId" class="text-xl font-semibold">{{ messages.settings.access }}</h2>
      <ChoiceGroup
        v-if="canChangeVisibility"
        v-model="settings.visibility"
        :name="messages.fields.visibility"
        :options="messages.visibilities"
        :hint="messages.fields.visibilityHint"
      />
      <div v-else class="space-y-2 text-sm">
        <p>{{ messages.visibilities[project.visibility] }}</p>
        <p class="text-muted-foreground">{{ messages.fields.visibilityHint }}</p>
        <p class="text-muted-foreground">{{ messages.settings.visibilityNotPermitted }}</p>
      </div>
      <p v-if="edits.visibility === 'private'" role="status" class="text-sm">
        {{ messages.settings.closing }}
      </p>
    </section>

    <section :aria-labelledby="featuresId" class="space-y-5">
      <div class="space-y-1">
        <h2 :id="featuresId" class="text-xl font-semibold">{{ messages.settings.features }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.settings.featuresDetail }}</p>
      </div>
      <ProjectFeatureSettings v-model="settings.features" :available="availableFeatures" />
    </section>

    <section :aria-labelledby="timeTrackingTitleId" class="space-y-5">
      <div class="space-y-1">
        <h2 :id="timeTrackingTitleId" class="text-xl font-semibold">
          {{ messages.settings.timeTracking }}
        </h2>
        <p :id="`${timeTrackingId}-detail`" class="text-sm text-muted-foreground">
          {{ messages.settings.timeTrackingDetail }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Checkbox
          :id="timeTrackingId"
          v-model="settings.timeTracking"
          :aria-describedby="`${timeTrackingId}-detail`"
        />
        <Label :for="timeTrackingId" class="touch-target font-normal">
          {{ messages.settings.trackTime }}
        </Label>
      </div>
      <p v-if="edits.timeTracking === false" role="status" class="text-sm">
        {{ messages.settings.endingTimeTracking }}
      </p>
    </section>

    <div class="space-y-4">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <div class="flex flex-wrap items-center gap-3">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting || !isEdited || !canSave"
        >
          {{ isSubmitting ? messages.settings.submitting : messages.settings.submit }}
        </Button>
        <Button
          v-if="isEdited"
          type="button"
          variant="outline"
          class="touch-target"
          @click="discard"
        >
          {{ messages.settings.discard }}
        </Button>
        <p v-if="isEdited" class="text-sm">{{ messages.settings.unsaved }}</p>
        <p v-else-if="isSaved" role="status" class="text-sm">{{ messages.settings.saved }}</p>
      </div>
    </div>
  </form>
</template>
