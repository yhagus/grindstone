<script setup lang="ts">
import { workflowImpactMessages } from "~/messages/workflowImpact";
import { workItemMoveMessages } from "~/messages/workItemMoves";

/**
 * Chooses a replacement for each status or type that the destination lacks. It leaves out what the user may
 * not choose and says why. The model has the choices by the ID of what they replace.
 */
const props = defineProps<{
  kind: "statuses" | "types";
  mappings: readonly MoveMapping[];
  /** Whether to mark what is missing. */
  wasTried: boolean;
}>();
const choices = defineModel<ReplacementChoices>({ required: true });

const messages = useMessages(workItemMoveMessages);
const impactTexts = useMessages(workflowImpactMessages);
const titleId = useId();
const detailId = useId();

const texts = computed(() => {
  const { statuses, statusesDetail, types, typesDetail, chooseStatus, chooseType } =
    messages.value.mappings;
  return props.kind === "statuses"
    ? { title: statuses, detail: statusesDetail, choose: chooseStatus }
    : { title: types, detail: typesDetail, choose: chooseType };
});
const fields = computed(() =>
  props.mappings.map((mapping) => ({
    id: mapping.id,
    name: messages.value.mappings.replaces(mapping.name, messages.value.items(mapping.items)),
    chosenId: readMapping(choices.value, mapping),
    options: {
      "": texts.value.choose,
      ...Object.fromEntries(mapping.permitted.map(({ id, name }) => [id, name])),
    },
    hint: explainWithheld(mapping),
    error: findProblem(mapping),
  })),
);

function explainWithheld({ withheld }: MoveMapping): string | undefined {
  if (withheld.length === 0) return undefined;
  return impactTexts.value.replacements.withheld(withheld.map(({ name }) => name).join(", "));
}

function findProblem(mapping: MoveMapping): string | undefined {
  if (mapping.permitted.length === 0) {
    return props.kind === "statuses"
      ? impactTexts.value.replacements.nonePermitted
      : messages.value.mappings.noType;
  }
  const isMissing = props.wasTried && readMapping(choices.value, mapping) === "";
  if (!isMissing) return undefined;
  // The error takes the place of the hint, which the user still needs for the choice.
  return [`${texts.value.choose}.`, explainWithheld(mapping)].filter(Boolean).join(" ");
}

function choose(id: string, replacementId: string): void {
  choices.value = { ...choices.value, [id]: replacementId };
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" :aria-describedby="detailId" class="space-y-4">
    <div class="space-y-1 text-sm">
      <h3 :id="titleId" class="font-semibold">{{ texts.title }}</h3>
      <p :id="detailId" class="text-muted-foreground">{{ texts.detail }}</p>
    </div>
    <SelectField
      v-for="{ id, name, chosenId, options, hint, error } in fields"
      :key="id"
      :model-value="chosenId"
      :name="name"
      :options="options"
      :hint="hint"
      :error="error"
      @update:model-value="choose(id, $event)"
    />
  </div>
</template>
