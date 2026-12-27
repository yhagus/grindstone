<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { transitionMessages } from "~/messages/transitions";

/**
 * The transitions that a role has, in the editor of the role. Each can be limited and removed, and another
 * one is added by choosing its workflow first.
 */
const props = defineProps<{ permission: CatalogPermission }>();
const grants = defineModel<WorkspaceGrant[]>({ required: true });

const messages = useMessages(transitionMessages);
const { nameOf, unavailabilityOf } = usePermissionTexts();
const { find, workflows, failure, reload } = useTransitionNames();
const titleId = useId();
const addTitleId = useId();
const conditionId = useId();
const addButton = useTemplateRef("addButton");

const transitions = computed(() =>
  [...Map.groupBy(grants.value, ({ target }) => target)].map(([target, held]) => {
    const known = find(target);
    return {
      target,
      name: known?.name ?? messages.value.unnamed(1),
      workflowName: known?.workflowName,
      choice: toConditionChoice(held.map(({ condition }) => condition)),
    };
  }),
);

const chosenWorkflowId = ref("");
const chosenTarget = ref("");
const chosenConditions = ref(toConditionChoice(["ALL"]));
const isIncomplete = ref(false);

const workflowOptions = computed<Record<string, string>>(() => ({
  "": messages.value.ofRole.chooseWorkflow,
  ...Object.fromEntries((workflows.value ?? []).map(({ id, name }) => [id, name])),
}));
const chosenWorkflow = computed(() =>
  workflows.value?.find(({ id }) => id === chosenWorkflowId.value),
);
/** The transitions of the chosen workflow that the role does not have yet. */
const addable = computed(() => {
  if (!chosenWorkflow.value) return [];
  const held = new Set(grants.value.map(({ target }) => target));
  return listTransitions(chosenWorkflow.value)
    .map(({ name, transition }) => ({ name, target: toTransitionTarget(transition) }))
    .filter(({ target }) => !held.has(target));
});
const transitionOptions = computed<Record<string, string>>(() => ({
  "": messages.value.ofRole.chooseTransition,
  ...Object.fromEntries(addable.value.map(({ target, name }) => [target, name])),
}));
const transitionHint = computed(() => {
  if (!chosenWorkflow.value || addable.value.length > 0) return undefined;
  return chosenWorkflow.value.transitions.length === 0
    ? messages.value.ofRole.noTransitions
    : messages.value.ofRole.nothingLeft;
});
const canAdd = computed(() => addable.value.some(({ target }) => target === chosenTarget.value));

watch(chosenWorkflowId, () => {
  chosenTarget.value = "";
});

function toGrants(target: string, choice: string): WorkspaceGrant[] {
  const permission = props.permission.name;
  return readConditionChoice(choice).map((condition) => ({ permission, condition, target }));
}

/** Keeps the order, so that the lines stay in place. */
function changeConditions(changedTarget: string, choice: string): void {
  grants.value = transitions.value.flatMap(({ target, choice: current }) =>
    toGrants(target, target === changedTarget ? choice : current),
  );
}

async function remove(removedTarget: string): Promise<void> {
  grants.value = grants.value.filter(({ target }) => target !== removedTarget);
  await nextTick();
  // The button that had the focus is gone.
  addButton.value?.focus();
}

function add(): void {
  isIncomplete.value = !canAdd.value;
  if (!canAdd.value) return;
  grants.value = [...grants.value, ...toGrants(chosenTarget.value, chosenConditions.value)];
  chosenTarget.value = "";
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-4 py-3">
    <div class="space-y-1">
      <div class="flex flex-wrap items-center justify-between gap-x-4">
        <p :id="titleId" class="text-sm">{{ nameOf(permission.name) }}</p>
        <p class="text-xs text-muted-foreground">
          {{ unavailabilityOf(permission) ?? messages.ofRole.count(transitions.length) }}
        </p>
      </div>
      <p class="text-sm text-muted-foreground">
        {{ messages.ofRole.detail }} {{ messages.matrix.limit }}
      </p>
    </div>

    <p v-if="transitions.length === 0" class="text-sm">{{ messages.ofRole.none }}</p>
    <ul v-else class="divide-y border-y">
      <li
        v-for="{ target, name, workflowName, choice } in transitions"
        :key="target"
        class="flex flex-wrap items-center justify-between gap-3 py-2 text-sm"
      >
        <div class="min-w-0">
          <p class="font-medium wrap-anywhere">{{ name }}</p>
          <p v-if="workflowName" class="wrap-anywhere text-muted-foreground">{{ workflowName }}</p>
        </div>
        <div class="flex max-w-full flex-wrap items-center gap-2">
          <TransitionConditionSelect
            :model-value="choice"
            :aria-label="messages.ofRole.appliesTo(name)"
            class="max-w-full"
            @update:model-value="changeConditions(target, $event)"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            :aria-label="`${messages.ofRole.remove}: ${name}`"
            @click="remove(target)"
          >
            {{ messages.ofRole.remove }}
          </Button>
        </div>
      </li>
    </ul>

    <div role="group" :aria-labelledby="addTitleId" class="space-y-3">
      <p :id="addTitleId" class="text-sm font-medium">{{ messages.ofRole.add }}</p>
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!workflows" role="status" class="text-sm text-muted-foreground">
        {{ messages.ofRole.loading }}
      </p>
      <p v-else-if="workflows.length === 0" class="text-sm">{{ messages.ofRole.noWorkflows }}</p>
      <div v-else class="grid items-start gap-3 sm:grid-cols-2">
        <SelectField
          v-model="chosenWorkflowId"
          :name="messages.ofRole.workflow"
          :options="workflowOptions"
        />
        <SelectField
          v-model="chosenTarget"
          :name="messages.ofRole.transition"
          :options="transitionOptions"
          :hint="transitionHint"
          :error="isIncomplete && !canAdd ? messages.ofRole.incomplete : undefined"
        />
        <div class="grid gap-2">
          <Label :for="conditionId">{{ messages.ofRole.conditions }}</Label>
          <TransitionConditionSelect :id="conditionId" v-model="chosenConditions" class="w-full" />
        </div>
        <button
          ref="addButton"
          type="button"
          :class="
            buttonVariants({
              variant: 'outline',
              class: 'touch-target self-end justify-self-start',
            })
          "
          @click="add"
        >
          {{ messages.ofRole.submit }}
        </button>
      </div>
    </div>
  </div>
</template>
