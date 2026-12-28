<script setup lang="ts">
import type { components } from "~/generated/api";
import { subItemMessages } from "~/messages/subItems";
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates a sub-item of the open work item in a list of the project, first in that of the parent. Without
 * the right to, it shows only input that can no longer be saved, until the user discards that.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
  /** Whether the user may change the sub-items of the work item. */
  canEdit: boolean;
}>();
const emit = defineEmits<{ created: [item: WorkItem] }>();

const messages = useMessages(subItemMessages);
const itemTexts = useMessages(workItemMessages);
const { tree } = useWorkspaceTree();
const { nameDestination } = useTreeNames();
const revealSection = useSectionReveal();
const titleId = useId();
const frame = useTemplateRef("frame");
const section = useTemplateRef("section");

const lists = computed(() =>
  tree.value ? listCreatableLists(tree.value, props.item.projectId) : [],
);
const listNames = computed<Record<string, string>>(() => {
  const { value: openTree } = tree;
  if (!openTree) return {};
  return Object.fromEntries(lists.value.map((list) => [list.id, nameDestination(openTree, list)]));
});
const chosenListId = ref(props.item.listId);
const list = computed(
  () =>
    lists.value.find(({ id }) => id === chosenListId.value) ??
    lists.value.find(({ id }) => id === props.item.listId) ??
    lists.value[0],
);
const canCreate = computed(() => props.canEdit && list.value !== undefined);

const isOpen = ref(false);
const isSending = ref(false);
/** What the user entered. It outlives the form, which each list has its own of. */
const entered = shallowRef<Partial<NewWorkItem>>({});
const hasInput = computed(() => Object.keys(entered.value).length > 0);
// While the creation is on its way, nobody knows whether the input is still needed.
const isInputLost = computed(() => !canCreate.value && hasInput.value && !isSending.value);
reportUnsavedEdits(hasInput);
watch(isInputLost, (isLost) => {
  if (isLost) void revealSection();
});

async function open(): Promise<void> {
  chosenListId.value = props.item.listId;
  isOpen.value = true;
  await nextTick();
  section.value?.focus();
}

async function close(): Promise<void> {
  isOpen.value = false;
  entered.value = {};
  await nextTick();
  (frame.value?.querySelector("button") ?? frame.value)?.focus();
}

async function sendInTurn<Result>(send: () => Promise<Result>): Promise<Result> {
  isSending.value = true;
  try {
    return await props.openItem.changeBeside(send);
  } finally {
    isSending.value = false;
  }
}

async function handleCreated(created: WorkItem): Promise<void> {
  emit("created", created);
  await close();
}
</script>

<template>
  <div ref="frame" tabindex="-1" class="outline-none">
    <template v-if="canCreate && list">
      <section
        v-if="isOpen"
        ref="section"
        :aria-labelledby="titleId"
        tabindex="-1"
        class="max-w-2xl space-y-5 rounded-md border p-3 outline-none"
      >
        <h3 :id="titleId" class="text-base font-semibold">{{ messages.create.title }}</h3>
        <!-- Another list has a form of its own, which would not hear of a creation that is on its way. -->
        <fieldset :disabled="isSending" class="min-w-0">
          <SelectField
            :model-value="list.id"
            :name="messages.create.list"
            :options="listNames"
            :hint="messages.create.listHint"
            @update:model-value="chosenListId = $event"
          />
        </fieldset>
        <WorkItemForm
          :key="list.id"
          v-model:entered="entered"
          :workspace-id="workspace.id"
          :list-id="list.id"
          :parent-id="item.id"
          :send-in-turn="sendInTurn"
          :finish="handleCreated"
        />
        <RowAction
          :label="hasInput ? messages.create.discard : itemTexts.create.close"
          :subject="messages.create.title"
          :question="hasInput ? messages.create.discardQuestion : undefined"
          :is-locked="isSending"
          :run="close"
        />
      </section>
      <Button v-else type="button" variant="outline" size="sm" class="touch-target" @click="open">
        {{ messages.create.open }}
      </Button>
    </template>
    <SubItemLostInput
      v-else-if="isInputLost"
      :workspace-id="workspace.id"
      :parent="item"
      :list-id="chosenListId"
      :entered="entered"
      @discard="close"
    />
  </div>
</template>
