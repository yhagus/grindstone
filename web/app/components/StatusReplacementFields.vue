<script setup lang="ts">
import { workflowImpactMessages } from "~/messages/workflowImpact";

/**
 * Chooses one of the `offered` statuses for each status that goes and has work items, one by one or the
 * same for all. It leaves out what the user may not choose and says why.
 */
const props = defineProps<{ impact: WorkflowImpact; offered: readonly WorkflowStatus[] }>();
const choices = defineModel<ReplacementChoices>({ required: true });

const messages = useMessages(workflowImpactMessages);
const titleId = useId();
const detailId = useId();

const occupied = computed(() => listOccupiedStatuses(props.impact));
const fields = computed(() =>
  occupied.value.map((status) => {
    const permitted = listPermittedReplacements(status, props.offered);
    const { withheld, nonePermitted } = messages.value.replacements;
    const others = props.offered.filter((offered) => !permitted.includes(offered));
    return {
      status,
      options: nameOptions(permitted),
      hint: others.length > 0 ? withheld(others.map(({ name }) => name).join(", ")) : undefined,
      error: permitted.length === 0 ? nonePermitted : undefined,
    };
  }),
);
/** The statuses that the user may choose for every one that goes. */
const shared = computed(() =>
  props.offered.filter(({ id }) =>
    occupied.value.every(({ replacementIds }) => replacementIds.includes(id)),
  ),
);
const missingCount = computed(
  () => occupied.value.length - listReplacements(props.impact, props.offered, choices.value).length,
);

/** The replacement that all statuses share, otherwise empty. */
const sharedReplacementId = computed({
  get: () => {
    const [first = "", ...others] = occupied.value.map(read);
    return others.every((replacementId) => replacementId === first) ? first : "";
  },
  set: (replacementId) => {
    const forAll = occupied.value.map(({ statusId }) => [statusId, replacementId]);
    choices.value = { ...choices.value, ...Object.fromEntries(forAll) };
  },
});

function nameOptions(statuses: readonly WorkflowStatus[]): Record<string, string> {
  const names = statuses.map(({ id, name }) => [id, name]);
  return { "": messages.value.replacements.choose, ...Object.fromEntries(names) };
}

function read(status: ImpactedStatus): string {
  return readReplacement(choices.value, props.offered, status);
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
      v-if="occupied.length > 1 && shared.length > 0"
      v-model="sharedReplacementId"
      :name="messages.replacements.all"
      :options="nameOptions(shared)"
    />
    <SelectField
      v-for="{ status, options, hint, error } in fields"
      :key="status.statusId"
      :model-value="read(status)"
      :name="messages.replacements.status(status.name, messages.impact.items(status.items))"
      :options="options"
      :hint="hint"
      :error="error"
      @update:model-value="choose(status.statusId, $event)"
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
