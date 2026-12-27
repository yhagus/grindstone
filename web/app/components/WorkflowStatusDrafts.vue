<script lang="ts">
/** A status of a workflow that is not created yet. */
export interface StatusDraft {
  id: string;
  content: WorkflowStatusContent;
}
</script>

<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { workflowMessages } from "~/messages/workflows";

/** Prepares the first statuses of a new workflow, in their order. `errors` belong to the ID of a draft. */
const props = defineProps<{
  categories: readonly StatusCategory[];
  errors: ReadonlyMap<string, StatusFieldErrors>;
}>();
const drafts = defineModel<StatusDraft[]>({ required: true });

const messages = useMessages(workflowMessages);
const list = useTemplateRef("list");
const isFull = computed(() => drafts.value.length >= MOST_WORKFLOW_STATUSES);
let draftCount = 0;

const items = computed(() =>
  drafts.value.map(({ id, content }, index) => ({
    id,
    label: content.name.trim() || messages.value.create.unnamedStatus(index + 1),
    content,
  })),
);

async function add(): Promise<void> {
  if (isFull.value) return;
  draftCount += 1;
  const draft = { id: `draft-${draftCount}`, content: startStatus(props.categories) };
  drafts.value = [...drafts.value, draft];
  await nextTick();
  const names = list.value?.querySelectorAll<HTMLInputElement>("input[name='status-name']");
  names?.item(names.length - 1).focus();
}

function change(id: string, content: WorkflowStatusContent): void {
  drafts.value = drafts.value.map((draft) => (draft.id === id ? { id, content } : draft));
}

function remove(id: string): void {
  drafts.value = drafts.value.filter((draft) => draft.id !== id);
}

function move(id: string, step: -1 | 1): void {
  const arranged = [...drafts.value];
  const from = arranged.findIndex((draft) => draft.id === id);
  const moved = arranged.splice(from, 1);
  arranged.splice(from + step, 0, ...moved);
  drafts.value = arranged;
}
</script>

<template>
  <div ref="list" class="space-y-3">
    <ArrangeableList
      :title="messages.create.statuses"
      :items="items"
      :empty="messages.create.noStatuses"
      @move="move"
    >
      <template #default="{ item }">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.create.removeStatus(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.create.remove }}
        </Button>
      </template>
      <template #below="{ item }">
        <div role="group" :aria-label="item.label" class="py-3">
          <WorkflowStatusFields
            :model-value="item.content"
            :categories="categories"
            :errors="errors.get(item.id) ?? {}"
            @update:model-value="change(item.id, $event)"
          />
        </div>
      </template>
    </ArrangeableList>
    <p class="text-sm text-muted-foreground">
      {{ isFull ? messages.create.full(MOST_WORKFLOW_STATUSES) : messages.create.statusesHint }}
    </p>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isFull"
      @click="add"
    >
      <Plus aria-hidden="true" />
      {{ messages.create.addStatus }}
    </Button>
  </div>
</template>
