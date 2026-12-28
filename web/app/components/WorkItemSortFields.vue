<script setup lang="ts">
import { Plus, X } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * Edits by which fields work items are sorted, the most important one first. Each change counts at once.
 * `problems` are the positions that the API refused.
 */
const props = defineProps<{ workspaceId: string; problems?: readonly number[] }>();
const sorts = defineModel<readonly WorkItemSort[]>({ required: true });

const messages = useMessages(workItemFilterMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);
const frame = useTemplateRef("frame");
const id = useId();

/** What the rows show at once, while the model may follow later, as an address does. */
const shown = shallowRef(sorts.value);
watch(sorts, (current) => {
  shown.value = current;
});

function show(changed: readonly WorkItemSort[]): void {
  shown.value = changed;
  sorts.value = changed;
}

const sortable = computed(() => (fields.value ?? []).filter(({ canSort }) => canSort));
const unused = computed(() => sortable.value.filter(({ key }) => !isUsed(key)));

function isUsed(key: string): boolean {
  return shown.value.some(({ field }) => field === key);
}

/** The fields for one row: its own, and those that no other row has. */
function listOffered(own: string): readonly NamedQueryField[] {
  return sortable.value.filter(({ key }) => key === own || !isUsed(key));
}

function isKnown(key: string): boolean {
  return sortable.value.some((field) => field.key === key);
}

function change(index: number, changes: Partial<WorkItemSort>): void {
  show(shown.value.map((sort, at) => (at === index ? { ...sort, ...changes } : sort)));
}

async function add(): Promise<void> {
  const [field] = unused.value;
  if (!field) return;
  show([...shown.value, { field: field.key, descending: false }]);
  await focusRow(shown.value.length - 1);
}

async function remove(index: number): Promise<void> {
  show(shown.value.toSpliced(index, 1));
  await focusRow(Math.min(index, shown.value.length - 1));
}

/** Without that row, the button for a new one gets the focus. */
async function focusRow(index: number): Promise<void> {
  await nextTick();
  const row = frame.value?.querySelector<HTMLElement>(`[data-row="${index}"] select`);
  (row ?? frame.value?.querySelector<HTMLElement>("[data-add-sort]"))?.focus();
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <div v-else ref="frame" role="group" :aria-label="messages.sort.title" class="space-y-2">
    <p class="text-sm text-muted-foreground">
      {{ shown.length === 0 ? messages.sort.empty : messages.sort.hint }}
    </p>
    <div
      v-for="(sort, index) in shown"
      :key="index"
      role="group"
      :aria-label="messages.sort.row(index + 1)"
      :data-row="index"
      class="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-2 md:grid-cols-[minmax(0,11rem)_minmax(0,11rem)_auto_1fr]"
    >
      <NativeSelect
        :model-value="sort.field"
        class="w-full"
        :aria-label="messages.sort.field"
        :aria-invalid="problems?.includes(index) ? true : undefined"
        :aria-describedby="problems?.includes(index) ? `${id}-${index}` : undefined"
        @update:model-value="change(index, { field: $event })"
      >
        <option v-if="!isKnown(sort.field)" :value="sort.field" disabled>
          {{ messages.unavailableField(sort.field) }}
        </option>
        <option v-for="{ key, name } in listOffered(sort.field)" :key="key" :value="key">
          {{ name }}
        </option>
      </NativeSelect>
      <NativeSelect
        :model-value="sort.descending ? 'descending' : 'ascending'"
        class="w-full max-md:col-start-1"
        :aria-label="messages.sort.direction"
        @update:model-value="change(index, { descending: $event === 'descending' })"
      >
        <option value="ascending">{{ messages.sort.ascending }}</option>
        <option value="descending">{{ messages.sort.descending }}</option>
      </NativeSelect>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="messages.sort.remove(index + 1)"
        :title="messages.sort.remove(index + 1)"
        @click="remove(index)"
      >
        <X aria-hidden="true" />
      </Button>
      <p
        v-if="problems?.includes(index)"
        :id="`${id}-${index}`"
        class="col-span-full text-sm text-destructive"
      >
        {{ messages.problems.sort }}
      </p>
    </div>
    <Button
      v-if="shown.length < MOST_SORTS && unused.length > 0"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      data-add-sort
      @click="add"
    >
      <Plus aria-hidden="true" />{{ messages.sort.add }}
    </Button>
  </div>
</template>
