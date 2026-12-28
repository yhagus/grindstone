<script setup lang="ts" generic="Plan extends WorkItemPlan">
import { workItemPlanMessages } from "~/messages/workItemPlans";

/**
 * The plans of one kind that have the open work item, such as its cycles, with links. Unlike the fields
 * beside it, each change is a request of its own, so that nobody undoes the change of somebody else.
 */
const props = defineProps<{
  openItem: OpenWorkItem;
  item: WorkItem;
  /** The key of the field that somebody has to be able to edit. */
  fieldKey: WorkItemFieldKey;
  title: string;
  texts: PlanPropertyTexts;
  plans: readonly Plan[];
  toPath: (project: AddressedProject, planId: string) => string;
  remove: (planId: string) => Promise<void>;
  explain: (error: unknown) => string;
}>();
defineSlots<{
  /** Says more about a plan beside its name. */
  mark?(props: { plan: Plan }): unknown;
  /** The form that adds the work item to one more plan. It calls `handleAdded` with the name of that. */
  addition(props: { handleAdded: (name: string) => Promise<void> }): unknown;
}>();

const messages = useMessages(workItemPlanMessages);
const { tree } = useWorkspaceTree();
const frame = useTemplateRef("frame");
const formId = useId();
const isAdding = ref(false);

const canEdit = computed(
  () => !props.openItem.isReadOnly.value && props.item.editableFields.includes(props.fieldKey),
);

const project = computed<AddressedProject>(() => {
  const { projectId: id } = props.item;
  const entry = tree.value?.find(id);
  const isKnown = entry?.kind === "project" && !entry.isPathOnly;
  return { id, identifier: isKnown ? entry.identifier : undefined };
});

const { outcome, problem, announce, runForButton } = useSectionOutcome<string>(
  frame,
  props.explain,
);

async function takeOut({ id, name }: Plan): Promise<string> {
  try {
    await props.openItem.changeBeside(() => props.remove(id));
  } catch (error) {
    // Somebody removed it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  return messages.value.removed(name);
}

function handleRemoval(plan: Plan): Promise<void> {
  return runForButton(
    () => takeOut(plan),
    () => canEdit.value && props.plans.some(({ id }) => id === plan.id),
  );
}

async function handleAdded(name: string): Promise<void> {
  isAdding.value = false;
  announce(messages.value.added(name));
  await nextTick();
  frame.value?.focus();
}

function toggleForm(): void {
  announce(undefined);
  isAdding.value = !isAdding.value;
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="title"
    tabindex="-1"
    class="space-y-2 text-sm outline-none"
  >
    <p class="font-medium">{{ title }}</p>
    <p v-if="plans.length === 0">{{ messages.none }}</p>
    <ul v-else class="divide-y border-y">
      <li
        v-for="plan in plans"
        :key="plan.id"
        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-1"
      >
        <span class="flex min-w-0 flex-wrap items-center gap-x-2">
          <NuxtLink
            :to="toPath(project, plan.id)"
            class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
          >
            {{ plan.name }}
          </NuxtLink>
          <slot name="mark" :plan="plan" />
        </span>
        <RowAction
          v-if="canEdit"
          :label="messages.remove"
          :subject="plan.name"
          :run="() => handleRemoval(plan)"
          :explain="explain"
        />
      </li>
    </ul>
    <p role="status" :class="outcome ? 'wrap-anywhere' : 'sr-only'">{{ outcome }}</p>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
    <template v-if="canEdit">
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-expanded="isAdding"
        :aria-controls="formId"
        @click="toggleForm"
      >
        {{ isAdding ? messages.close : texts.open }}
      </Button>
      <div v-if="isAdding" :id="formId">
        <slot name="addition" :handle-added="handleAdded" />
      </div>
    </template>
  </div>
</template>
