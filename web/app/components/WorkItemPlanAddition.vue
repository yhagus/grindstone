<script setup lang="ts">
import { workItemPlanMessages } from "~/messages/workItemPlans";

/** Adds the open work item to one more plan of its project, for `<WorkItemPlansProperty>`. */
const props = defineProps<{
  openItem: OpenWorkItem;
  texts: PlanPropertyTexts;
  /** The plans that do not have the work item yet. `undefined` until they are loaded. */
  offered: readonly OfferedPlan[] | undefined;
  /** Why they are not loaded. */
  failure: unknown;
  reload: () => Promise<void>;
  add: (planId: string) => Promise<unknown>;
  /** Whether a refusal means that the plan is no longer on offer. */
  isOutdated: (error: unknown) => boolean;
  explain: (error: unknown) => string;
}>();
const emit = defineEmits<{ added: [name: string] }>();

const messages = useMessages(workItemPlanMessages);
const chosenId = ref("");
const form = useTemplateRef("form");
/** Whether the user sent the form without a choice. */
const isMissing = ref(false);
reportUnsavedEdits(computed(() => chosenId.value !== ""));

const options = computed<Record<string, string>>(() => ({
  "": props.texts.choose,
  ...Object.fromEntries((props.offered ?? []).map(({ id, label }) => [id, label])),
}));

/** Loads what is on offer without the refused plan. The form stays, also when nothing else is left. */
async function reloadOffer(): Promise<void> {
  await props.reload();
  if (!props.offered?.some(({ id }) => id === chosenId.value)) chosenId.value = "";
  await nextTick();
  if (props.offered?.length === 0) form.value?.focus();
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const plan = props.offered?.find(({ id }) => id === chosenId.value);
  isMissing.value = !plan;
  if (!plan) return;
  try {
    await props.openItem.changeBeside(() => props.add(plan.id));
  } catch (failed) {
    if (props.isOutdated(failed)) await reloadOffer();
    throw failed;
  }
  emit("added", plan.name);
});
const problem = computed(() => {
  if (isMissing.value) return props.texts.missing;
  return error.value ? props.explain(error.value) : undefined;
});
watch(chosenId, () => {
  error.value = undefined;
  isMissing.value = false;
});
</script>

<template>
  <form
    ref="form"
    tabindex="-1"
    class="space-y-3 rounded-md border p-3 outline-none"
    novalidate
    @submit.prevent="submit"
  >
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!offered" role="status" class="text-muted-foreground">{{ texts.loading }}</p>
    <template v-else-if="offered.length === 0">
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
      <p>{{ texts.noOther }}</p>
    </template>
    <template v-else>
      <SelectField v-model="chosenId" :name="texts.plan" :options="options" :error="problem" />
      <Button
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.submitting : messages.submit }}
      </Button>
    </template>
  </form>
</template>
