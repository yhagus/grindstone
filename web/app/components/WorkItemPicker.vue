<script setup lang="ts">
import { workItemPickerMessages } from "~/messages/workItemPicker";

/**
 * Chooses up to `most` work items, found by title or key among those that the user may view. The model
 * holds their IDs. With `most` 1, another choice replaces the one before. `projectId` limits the search to
 * one project, and `isOffered` leaves out what makes no sense to choose. `problemId` is the ID of a text
 * elsewhere that says what is wrong, instead of `error`.
 */
const props = defineProps<{
  workspaceId: string;
  label: string;
  most: number;
  projectId?: string;
  isOffered?: (item: WorkItem) => boolean;
  error?: string;
  problemId?: string;
}>();
const model = defineModel<readonly string[]>({ required: true });
/** Has more of the work item than the model does. */
const emit = defineEmits<{ chosen: [item: WorkItem] }>();

const messages = useMessages(workItemPickerMessages);
const { describeApiError } = useApiErrorMessages();
const { nameReference, remember } = useWorkItemReferences(props.workspaceId, () => model.value);
const { text, matches, isSearching, failure, searchNow } = useWorkItemSearch(
  props.workspaceId,
  () => props.projectId,
);
const frame = useTemplateRef("frame");

const isFull = computed(() => props.most > 1 && model.value.length >= props.most);
const offered = computed(
  () =>
    matches.value?.items.filter(
      (item) => !model.value.includes(item.id) && (props.isOffered?.(item) ?? true),
    ) ?? [],
);
/** What the search came to, in words. */
const outcome = computed(() => {
  if (failure.value) return describeApiError(failure.value);
  if (isSearching.value) return messages.value.searching;
  if (!matches.value) return "";
  const { items, total } = matches.value;
  if (offered.value.length === 0 && total <= items.length) return messages.value.noMatch;
  return total > items.length ? messages.value.more(items.length, total) : "";
});

/** The button that had the focus is gone after a choice. */
async function focusSearch(): Promise<void> {
  await nextTick();
  frame.value?.querySelector("input")?.focus();
}

async function choose(item: WorkItem): Promise<void> {
  remember(item);
  emit("chosen", item);
  model.value = props.most === 1 ? [item.id] : [...model.value, item.id];
  if (isFull.value) text.value = "";
  await focusSearch();
}

async function remove(itemId: string): Promise<void> {
  model.value = model.value.filter((id) => id !== itemId);
  await focusSearch();
}
</script>

<template>
  <fieldset ref="frame" class="min-w-0 space-y-3 text-sm">
    <legend class="font-medium">{{ label }}</legend>
    <ul v-if="model.length > 0" :aria-label="messages.chosen" class="divide-y border-y">
      <li v-for="id in model" :key="id" class="flex items-center justify-between gap-3 py-1">
        <span class="min-w-0 wrap-anywhere">{{ nameReference(id) }}</span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.removeNamed(nameReference(id))"
          @click="remove(id)"
        >
          {{ messages.remove }}
        </Button>
      </li>
    </ul>
    <!-- The search stays in place when it is full, so that the focus and an error have one. -->
    <TextField
      v-model="text"
      type="search"
      :label="messages.search"
      :hint="isFull ? messages.full(most) : undefined"
      :error="error"
      :problem-id="problemId"
      :readonly="isFull"
      autocomplete="off"
      autocapitalize="none"
      spellcheck="false"
      @keydown.enter.prevent="searchNow"
    />
    <template v-if="!isFull">
      <p role="status" class="text-muted-foreground">{{ outcome }}</p>
      <ul v-if="offered.length > 0" :aria-label="messages.results" class="space-y-1">
        <li v-for="item in offered" :key="item.id">
          <Button
            type="button"
            variant="outline"
            class="h-auto touch-target min-h-9 w-full justify-start text-left font-normal wrap-anywhere whitespace-normal"
            :aria-label="messages.choose(nameWorkItem(item))"
            @click="choose(item)"
          >
            {{ nameWorkItem(item) }}
          </Button>
        </li>
      </ul>
    </template>
  </fieldset>
</template>
