<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/**
 * The planned and active cycles of the open work item, with links. Unlike the fields beside it, each
 * change is a request of its own, so that nobody undoes the change of somebody else.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const messages = useMessages(cycleMessages);
const { describeCycleRefusal } = useCycleRefusals();
const { tree } = useWorkspaceTree();
const frame = useTemplateRef("frame");
const formId = useId();
const isAdding = ref(false);

const cycles = computed(() => props.item.cycles ?? []);
const canEdit = computed(
  () => !props.openItem.isReadOnly.value && props.item.editableFields.includes("cycles"),
);

function findPath(cycleId: string): string {
  const { projectId } = props.item;
  const project = tree.value?.find(projectId);
  const identifier =
    project?.kind === "project" && !project.isPathOnly ? project.identifier : undefined;
  return toCyclePath(props.workspaceSlug, { id: projectId, identifier }, cycleId);
}

function explain(error: unknown): string {
  const { gone, inActiveCycle } = messages.value.property;
  if (isRefusal(error, "NOT_FOUND")) return gone;
  // The refusal is about this work item, so nobody needs a list of names.
  if (isRefusal(error, "WORK_ITEM_IN_ACTIVE_CYCLE")) return inActiveCycle;
  return describeCycleRefusal(error);
}

const { outcome, problem, announce, runForButton } = useSectionOutcome<string>(frame, explain);

async function takeOut(cycleId: string, name: string): Promise<string> {
  const { id, projectId } = props.item;
  const { remove } = useCycleMembership(props.workspaceId, projectId);
  try {
    await props.openItem.changeBeside(() => remove(cycleId, id));
  } catch (error) {
    // Somebody removed it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  return messages.value.property.removed(name);
}

function handleRemoval(cycleId: string, name: string): Promise<void> {
  return runForButton(
    () => takeOut(cycleId, name),
    () => canEdit.value && cycles.value.some(({ id }) => id === cycleId),
  );
}

async function handleAdded(name: string): Promise<void> {
  isAdding.value = false;
  announce(messages.value.property.added(name));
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
    :aria-label="messages.title"
    tabindex="-1"
    class="space-y-2 text-sm outline-none"
  >
    <p class="font-medium">{{ messages.title }}</p>
    <p v-if="cycles.length === 0">{{ messages.property.none }}</p>
    <ul v-else class="divide-y border-y">
      <li
        v-for="{ id, name, state } in cycles"
        :key="id"
        class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-1"
      >
        <span class="flex min-w-0 flex-wrap items-center gap-x-2">
          <NuxtLink
            :to="findPath(id)"
            class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
          >
            {{ name }}
          </NuxtLink>
          <CycleStateMark :state="state" />
        </span>
        <RowAction
          v-if="canEdit"
          :label="messages.property.remove"
          :subject="name"
          :run="() => handleRemoval(id, name)"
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
        {{ isAdding ? messages.property.close : messages.property.open }}
      </Button>
      <WorkItemCycleAddition
        v-if="isAdding"
        :id="formId"
        :workspace-id="workspaceId"
        :open-item="openItem"
        :item="item"
        :explain="explain"
        @added="handleAdded"
      />
    </template>
  </div>
</template>
