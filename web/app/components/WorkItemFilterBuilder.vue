<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * Edits an expression that selects work items, with groups of conditions inside each other. The model changes
 * when the user applies the edit. `problems` are the paths in the model that the API refused, see
 * `readQueryProblems()`. Each marks its condition until that is edited. `place` limits the lists, labels and
 * statuses on offer. A condition about a field that is gone stays, so that the user can repair it.
 * `hasFixedCondition` leaves room for what `addFixedCondition()` adds.
 */
const props = defineProps<{
  workspaceId: string;
  allowedFields?: readonly string[];
  place?: QueryPlace;
  problems?: readonly string[];
  hasFixedCondition?: boolean;
}>();
const expression = defineModel<WorkItemExpression | undefined>({ required: true });

const messages = useMessages(workItemFilterMessages);
const frame = useTemplateRef("frame");

/** The filter as the model has it. */
const applied = shallowRef(startFilter(expression.value));
const edited = shallowRef(applied.value);
const isEdited = computed(() => !isSame(toExpression(edited.value), toExpression(applied.value)));

watch(expression, (current) => {
  if (isSame(current, toExpression(applied.value))) return;
  applied.value = startFilter(current);
  edited.value = applied.value;
});

/** Whether the answer to what the user just applied is still on its way. */
let isAwaitingAnswer = false;
watch(
  () => props.problems,
  async (problems) => {
    if (!isAwaitingAnswer || !problems?.length) return;
    isAwaitingAnswer = false;
    await nextTick();
    focusProblem();
  },
);

function focusProblem(): void {
  frame.value?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
}

function apply(): void {
  // Nobody asks the API again about the same filter. A link can hold one without conditions, which has to go.
  const isWithoutConditions = expression.value && edited.value.nodes.length === 0;
  if (!isEdited.value && !isWithoutConditions) return focusProblem();
  isAwaitingAnswer = true;
  applied.value = edited.value;
  expression.value = toExpression(edited.value);
}

async function clear(): Promise<void> {
  edited.value = createGroup("all");
  apply();
  // The button is gone with the conditions.
  await nextTick();
  frame.value?.querySelector<HTMLElement>("[data-add-condition]")?.focus();
}
</script>

<template>
  <form ref="frame" novalidate @submit.prevent="apply">
    <WorkItemFilterFields
      v-model="edited"
      :workspace-id="workspaceId"
      :allowed-fields="allowedFields"
      :place="place"
      :refused="applied"
      :problems="problems"
      :has-fixed-condition="hasFixedCondition"
    >
      <div class="flex flex-wrap items-center gap-2">
        <Button type="submit" class="touch-target">{{ messages.apply }}</Button>
        <Button
          v-if="expression || edited.nodes.length > 0"
          type="button"
          variant="outline"
          class="touch-target"
          @click="clear"
        >
          {{ messages.clear }}
        </Button>
        <p role="status" class="text-sm text-muted-foreground">
          {{ isEdited ? messages.unsaved : "" }}
        </p>
      </div>
    </WorkItemFilterFields>
  </form>
</template>
