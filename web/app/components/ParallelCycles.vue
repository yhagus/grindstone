<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { cycleMessages } from "~/messages/cycles";

/** Decides whether a project can have cycles at the same time. For those with `project.update` there. */
const props = defineProps<{
  workspaceId: string;
  project: Pick<PlanningProject, "id" | "updatedAt">;
  /** As for `<EditControls>`. */
  isSecondary?: boolean;
}>();

type Choice = "single" | "parallel";

const messages = useMessages(cycleMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();
const { settings, failure, reload, load, show, allowParallelCycles } = useCycleSettings(
  props.workspaceId,
  props.project.id,
);
const { reload: reloadProject } = useProjectAddress(props.workspaceId);

const { content, isEdited, isContested, save, discard } = useRebasedEdit<{ choice: Choice }>(
  () => ({
    choice: settings.value?.allowsParallelCycles ? "parallel" : "single",
  }),
);
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);

const choice = computed({
  get: () => content.value.choice,
  set: (chosen) => {
    content.value = { choice: chosen };
    wasSaved.value = false;
  },
});

// Both share one revision. Another change of the project makes the setting outdated, and this one the project.
watch(
  () => props.project.updatedAt,
  (updatedAt) => {
    if (updatedAt !== settings.value?.updatedAt) void reload();
  },
);
watch(
  () => settings.value?.updatedAt,
  (updatedAt) => {
    if (updatedAt !== props.project.updatedAt) void reloadProject();
  },
);

/** Ends once `settings` is the state after that, also after a refusal. */
async function send(): Promise<void> {
  const { value: current } = settings;
  if (!current) throw new Error("The form shows before its setting is loaded");
  try {
    await show(await allowParallelCycles(current.updatedAt, choice.value === "parallel"));
  } catch (refusal) {
    if (isRefusal(refusal, "PROJECT_CHANGED")) await show(await load());
    throw refusal;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await save(send);
  wasSaved.value = true;
});
const problem = computed(() => {
  const { changedMeanwhile, inUse } = messages.value.parallel;
  if (isRefusal(error.value, "PARALLEL_CYCLES_IN_USE")) return inUse;
  if (isRefusal(error.value, "PROJECT_CHANGED")) return changedMeanwhile;
  if (error.value) return describeApiError(error.value);
  return isContested.value ? changedMeanwhile : undefined;
});

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-xl space-y-5">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.parallel.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.parallel.detail }}</p>
    </div>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!settings" role="status" class="text-sm text-muted-foreground">
      {{ messages.parallel.loading }}
    </p>
    <form v-else class="space-y-5" novalidate @submit.prevent="submit">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <ChoiceGroup
        v-model="choice"
        :name="messages.parallel.choice"
        :options="messages.parallel.options"
      />
      <EditControls
        :texts="messages.parallel"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        :is-secondary="isSecondary"
        @discard="handleDiscard"
      />
    </form>
  </section>
</template>
