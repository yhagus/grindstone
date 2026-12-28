<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** Adds the open work item to one more cycle of its project, for `<WorkItemCyclesProperty>`. */
const props = defineProps<{
  workspaceId: string;
  openItem: OpenWorkItem;
  item: WorkItem;
  explain: (error: unknown) => string;
}>();
const emit = defineEmits<{ added: [cycle: string] }>();

const messages = useMessages(cycleMessages);
const { id: itemId, projectId } = props.item;
const { cycles, failure, reload } = useCycles(props.workspaceId, projectId);
const { add } = useCycleMembership(props.workspaceId, projectId);

const chosenId = ref("");
/** Whether the user sent the form without a choice. */
const isMissing = ref(false);
reportUnsavedEdits(computed(() => chosenId.value !== ""));

const offered = computed(() =>
  (cycles.value ?? []).filter(
    ({ id, state }) => state !== "CLOSED" && !props.item.cycles?.some((cycle) => cycle.id === id),
  ),
);
const options = computed<Record<string, string>>(() => ({
  "": messages.value.property.choose,
  ...Object.fromEntries(
    offered.value.map(({ id, name, state }) => [id, `${name} (${messages.value.states[state]})`]),
  ),
}));

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const cycle = offered.value.find(({ id }) => id === chosenId.value);
  isMissing.value = !cycle;
  if (!cycle) return;
  try {
    await props.openItem.changeBeside(() => add(cycle.id, [itemId]));
  } catch (failed) {
    // The list offered what is no longer there.
    if (isRefusal(failed, "NOT_FOUND") || isRefusal(failed, "CYCLE_CLOSED")) await reload();
    throw failed;
  }
  emit("added", cycle.name);
});
const problem = computed(() => {
  if (isMissing.value) return messages.value.property.missing;
  return error.value ? props.explain(error.value) : undefined;
});
watch(chosenId, () => {
  error.value = undefined;
  isMissing.value = false;
});
</script>

<template>
  <form class="space-y-3 rounded-md border p-3" novalidate @submit.prevent="submit">
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!cycles" role="status" class="text-muted-foreground">
      {{ messages.property.loading }}
    </p>
    <p v-else-if="offered.length === 0">{{ messages.property.noOther }}</p>
    <template v-else>
      <SelectField
        v-model="chosenId"
        :name="messages.property.cycle"
        :options="options"
        :error="problem"
      />
      <Button
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.property.submitting : messages.property.submit }}
      </Button>
    </template>
  </form>
</template>
