<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { estimationMessages } from "~/messages/estimation";

/** Chooses the scale with which a project estimates its work, or none. */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  settings: ProjectWorkItemSettings;
}>();

const messages = useMessages(estimationMessages);
const { describeApiError } = useApiErrorMessages();
const { describeScale } = useEstimationTexts();
const titleId = useId();

const {
  entries: scales,
  failure: scalesFailure,
  reload: reloadScales,
} = useEstimationScales(props.workspaceId);
onScopeDispose(onTabReturn(() => void reloadScales()));
const { load, show, selectScale } = useProjectWorkItemSettings(props.workspaceId, props.projectId);

const { content, isEdited, isContested, save, discard } = useRebasedEdit(() => ({
  scaleId: props.settings.estimationScale?.id ?? "",
}));
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);

const scaleId = computed({
  get: () => content.value.scaleId,
  set: (chosen) => {
    content.value = { scaleId: chosen };
    wasSaved.value = false;
  },
});
const options = computed<Record<string, string>>(() => ({
  "": messages.value.project.none,
  ...Object.fromEntries((scales.value ?? []).map(({ id, name }) => [id, name])),
}));
const hint = computed(() => {
  const chosen = scales.value?.find(({ id }) => id === scaleId.value);
  return chosen ? describeScale(chosen) : messages.value.project.noneHint;
});

function isScaleGone(failure: unknown): boolean {
  return rejectedFields(failure).includes("scaleId");
}

/** Ends once the property has the state after that, also after a refusal. */
async function send(): Promise<void> {
  try {
    await show(await selectScale(props.settings.updatedAt, scaleId.value));
  } catch (failure) {
    if (isRefusal(failure, "PROJECT_CHANGED") || isScaleGone(failure)) await show(await load());
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  try {
    await save(send);
    wasSaved.value = true;
  } catch (failure) {
    if (isScaleGone(failure)) {
      // The list no longer offers what the user chose.
      discard();
      await reloadScales();
    }
    throw failure;
  }
});
const problem = computed(() => {
  const { changedMeanwhile, scaleGone } = messages.value.project;
  if (isScaleGone(error.value)) return scaleGone;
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
  <section :aria-labelledby="titleId" class="space-y-5">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.project.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.project.detail }}</p>
    </div>
    <LoadFailure v-if="scalesFailure" :error="scalesFailure" @retry="reloadScales" />
    <p v-else-if="!scales" role="status" class="text-sm text-muted-foreground">
      {{ messages.project.loading }}
    </p>
    <form v-else class="space-y-5" novalidate @submit.prevent="submit">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <SelectField
        v-model="scaleId"
        :name="messages.project.scale"
        :options="options"
        :hint="hint"
      />
      <EditControls
        :texts="messages.project"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
    </form>
  </section>
</template>
