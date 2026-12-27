<script setup lang="ts">
import { workflowImpactMessages } from "~/messages/workflowImpact";

/**
 * Chooses one of the `offered` statuses for each status that goes and has work items, one by one or the
 * same for all.
 */
const props = defineProps<{ impact: WorkflowImpact; offered: readonly WorkflowStatus[] }>();
const choices = defineModel<ReplacementChoices>({ required: true });

const messages = useMessages(workflowImpactMessages);
const titleId = useId();
const detailId = useId();

const occupied = computed(() => listOccupiedStatuses(props.impact));
const options = computed<Record<string, string>>(() => ({
  "": messages.value.replacements.choose,
  ...Object.fromEntries(props.offered.map(({ id, name }) => [id, name])),
}));
const missingCount = computed(
  () => occupied.value.length - listReplacements(props.impact, props.offered, choices.value).length,
);

/** The replacement that all statuses share, otherwise empty. */
const sharedReplacementId = computed({
  get: () => {
    const [first = "", ...others] = occupied.value.map(({ statusId }) => read(statusId));
    return others.every((replacementId) => replacementId === first) ? first : "";
  },
  set: (replacementId) => {
    const forAll = occupied.value.map(({ statusId }) => [statusId, replacementId]);
    choices.value = { ...choices.value, ...Object.fromEntries(forAll) };
  },
});

function read(statusId: string): string {
  return readReplacement(choices.value, props.offered, statusId);
}

function choose(statusId: string, replacementId: string): void {
  choices.value = { ...choices.value, [statusId]: replacementId };
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" :aria-describedby="detailId" class="space-y-4">
    <div class="space-y-1 text-sm">
      <p :id="titleId" class="font-semibold">{{ messages.replacements.title }}</p>
      <p :id="detailId" class="text-muted-foreground">{{ messages.replacements.detail }}</p>
    </div>
    <SelectField
      v-if="occupied.length > 1"
      v-model="sharedReplacementId"
      :name="messages.replacements.all"
      :options="options"
    />
    <SelectField
      v-for="{ statusId, name, items } in occupied"
      :key="statusId"
      :model-value="read(statusId)"
      :name="messages.replacements.status(name, messages.impact.items(items))"
      :options="options"
      @update:model-value="choose(statusId, $event)"
    />
    <p role="status" class="text-sm">
      {{
        missingCount > 0
          ? messages.replacements.missing(missingCount)
          : messages.replacements.complete
      }}
    </p>
  </div>
</template>
