<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { workItemBoardMessages } from "~/messages/workItemBoard";
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates work items in a column of a Board by their title, in the list of the page and with its defaults. It
 * is only there when a new work item can start in that column and the user may set the value. `title` outlives
 * this, so that nobody loses it with the column.
 */
const props = defineProps<{
  workspaceId: string;
  list: ReachedNode;
  columnName: string;
  /** What a work item has in this column. */
  values: Partial<NewWorkItem>;
}>();
const isOpen = defineModel<boolean>("open", { required: true });
const title = defineModel<string>("title", { required: true });

const messages = useMessages(workItemBoardMessages);
const itemTexts = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const { $api } = useNuxtApp();
const { form } = useWorkItemForm(props.workspaceId, props.list.id);
const { openCreation } = useWorkItemCreation();
const createdItem = useCreatedWorkItem();

const id = useId();
const frame = useTemplateRef("frame");
const openButton = useTemplateRef("openButton");
const isSending = ref(false);
const error = shallowRef<unknown>();
const outcome = ref("");
reportUnsavedEdits(computed(() => isOpen.value && title.value.trim() !== ""));

/** The new work item without its title. `undefined` when it would start in another column. */
const start = computed(() => {
  if (!form.value) return undefined;
  const started = startWorkItem(form.value, props.values);
  const isInColumn = listFields(props.values).every((field) =>
    isSame(started[field], props.values[field]),
  );
  return isInColumn ? started : undefined;
});
const needsMore = computed(() => isRefusal(error.value, "VALIDATION_FAILED"));
const problem = computed(() => {
  if (!error.value) return undefined;
  return needsMore.value ? messages.value.needsMore : describeApiError(error.value);
});

async function open(): Promise<void> {
  outcome.value = "";
  isOpen.value = true;
  await nextTick();
  focusTitle();
}

function focusTitle(): void {
  frame.value?.querySelector("input")?.focus();
}

async function close(): Promise<void> {
  isOpen.value = false;
  error.value = undefined;
  await nextTick();
  openButton.value?.querySelector("button")?.focus();
}

async function create(): Promise<void> {
  const entered = title.value.trim();
  if (!form.value || !start.value || !entered || isSending.value) return;
  isSending.value = true;
  error.value = undefined;
  outcome.value = "";
  try {
    const { id: listId, projectId } = props.list;
    const body = toWorkItemCreation(listId, form.value, { ...start.value, title: entered });
    const params = { path: { workspaceId: props.workspaceId } };
    const created = await unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/work-items", { params, body }),
    );
    // The user can type the next title while the request is on its way.
    if (title.value.trim() === entered) title.value = "";
    outcome.value =
      "key" in created ? messages.value.created(created.key) : messages.value.createdHidden;
    createdItem.value = { listId, projectId };
  } catch (refusal) {
    error.value = refusal;
  } finally {
    isSending.value = false;
  }
}

function openForm(): void {
  const values = { ...props.values, title: title.value.trim() };
  title.value = "";
  isOpen.value = false;
  error.value = undefined;
  openCreation({ listId: props.list.id, values });
}
</script>

<template>
  <div v-if="start" ref="frame" class="px-2 pb-2">
    <form
      v-if="isOpen"
      class="space-y-2"
      @submit.prevent="create"
      @keydown.esc.stop.prevent="close"
    >
      <Label :for="`${id}-title`" class="sr-only">{{ messages.createIn(columnName) }}</Label>
      <Input
        :id="`${id}-title`"
        v-model="title"
        autocomplete="off"
        :placeholder="itemTexts.fields.title"
        :aria-busy="isSending"
        :aria-describedby="`${id}-hint`"
      />
      <p :id="`${id}-hint`" class="text-xs text-muted-foreground">{{ messages.submitHint }}</p>
      <div v-if="problem" role="alert" class="space-y-2 text-xs text-destructive">
        <p>{{ problem }}</p>
        <Button
          v-if="needsMore"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="openForm"
        >
          {{ messages.openForm }}
        </Button>
      </div>
    </form>
    <span v-else ref="openButton">
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="touch-target w-full justify-start"
        :aria-label="messages.createIn(columnName)"
        @click="open"
      >
        <Plus aria-hidden="true" />{{ messages.create }}
      </Button>
    </span>
    <p role="status" class="text-xs text-muted-foreground empty:sr-only">{{ outcome }}</p>
  </div>
</template>
