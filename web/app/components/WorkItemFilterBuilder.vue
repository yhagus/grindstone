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
  place?: QueryPlace;
  problems?: readonly string[];
  hasFixedCondition?: boolean;
}>();
const expression = defineModel<WorkItemExpression | undefined>({ required: true });

const messages = useMessages(workItemFilterMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);
const frame = useTemplateRef("frame");

/** The filter as the model has it. Every edit makes new objects, so an old one shows what was refused. */
const applied = shallowRef(startFilter(expression.value));
const edited = shallowRef(applied.value);
const isEdited = computed(() => !isSame(toExpression(edited.value), toExpression(applied.value)));
const mostConditions = computed(() => MOST_CONDITIONS - (props.hasFixedCondition ? 1 : 0));

watch(expression, (current) => {
  if (isSame(current, toExpression(applied.value))) return;
  applied.value = startFilter(current);
  edited.value = applied.value;
});

const openProblems = computed(() =>
  (props.problems ?? [])
    .map((path) => locateProblem(applied.value, path))
    .filter(
      ({ nodeId }) =>
        findFilterNode(edited.value, nodeId) === findFilterNode(applied.value, nodeId),
    ),
);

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
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <form v-else ref="frame" class="space-y-3" novalidate @submit.prevent="apply">
    <WorkItemFilterGroup
      v-model="edited"
      :workspace-id="workspaceId"
      :place="place ?? {}"
      :fields="fields"
      :problems="openProblems"
      :depth="hasFixedCondition ? 2 : 1"
      :most="mostConditions"
      :is-full="countConditions(edited) >= mostConditions"
    />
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
  </form>
</template>
