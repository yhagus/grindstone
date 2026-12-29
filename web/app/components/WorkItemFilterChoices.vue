<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * Chooses several of the values of `field`, such as statuses or people, behind a button that names those
 * chosen. A person can be Me, whoever looks at the work items, where somebody does. A value that nobody can name any more stays
 * until the user takes it out.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  field: NamedQueryField;
  problemId?: string;
}>();
const operands = defineModel<readonly ConditionOperand[]>({ required: true });

/** Stands for Me among the IDs. */
const ME = "me";

const messages = useMessages(workItemFilterMessages);
const {
  options: loaded,
  failure,
  reload,
} = useQueryFieldChoices(props.workspaceId, props.place, props.field);
const listId = useId();
const isOpen = ref(operands.value.length === 0);

const chosen = computed({
  get: () => operands.value.map(({ me, text }) => (me ? ME : (text ?? ""))),
  set: (values: readonly string[]) => {
    operands.value = values.map((value) => (value === ME ? { me: true } : { text: value }));
  },
});
const options = computed<Record<string, string> | undefined>(() => {
  if (!loaded.value) return undefined;
  const { me, unknownValue } = messages.value;
  const unknown = Object.fromEntries(chosen.value.map((value) => [value, unknownValue]));
  const canBeMe = props.field.kind === "person" && !props.place.hasNoViewer;
  return { ...(canBeMe && { [ME]: me }), ...unknown, ...loaded.value };
});
const summary = computed(() => {
  if (chosen.value.length === 0) return messages.value.chooseValues;
  const names = options.value;
  return names ? chosen.value.map((value) => names[value]).join(", ") : messages.value.loading;
});
</script>

<template>
  <div class="min-w-0">
    <Button
      type="button"
      variant="outline"
      class="h-auto touch-target min-h-7 w-full justify-between border-input text-left font-normal text-foreground"
      :aria-label="`${messages.values}: ${summary}`"
      :aria-expanded="isOpen"
      :aria-controls="listId"
      :aria-invalid="problemId ? true : undefined"
      :aria-describedby="problemId"
      @click="isOpen = !isOpen"
    >
      <span class="min-w-0 truncate">{{ summary }}</span>
      <ChevronDown
        aria-hidden="true"
        class="transition-transform"
        :class="{ 'rotate-180': isOpen }"
      />
    </Button>
    <div v-show="isOpen" :id="listId" class="mt-2 rounded-md border bg-background p-2">
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!options" role="status" class="text-sm text-muted-foreground">
        {{ messages.loading }}
      </p>
      <p v-else-if="Object.keys(options).length === 0" class="text-sm text-muted-foreground">
        {{ messages.noValues }}
      </p>
      <CheckboxGroup v-else v-model="chosen" :name="field.name" :options="options" />
    </div>
  </div>
</template>
