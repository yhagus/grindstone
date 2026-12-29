<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates a work item in a list, for whoever may do that there. It loads what the list offers and says why
 * when that is nothing. Unsaved input is reported to the page with `reportUnsavedEdits()`. With `parentId`,
 * the work item becomes a sub-item. `sendInTurn` is then `changeBeside()` of the open parent, which gets
 * another `updatedAt`. The slot stands above the button.
 */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  parentId?: string;
  /** The draft or template to start with. Give the form another key when it changes. */
  start?: FormStart;
  /** What the place of the form decides. It counts more than `start`, and is no input of the user. */
  given?: Partial<NewWorkItem>;
  /** The draft that ends with the creation. */
  draftId?: string;
  /** The comment or passage that becomes the work item, if one does. */
  conversion?: ConversionRequest;
  /** Why the creation was refused, when whoever holds the form knows better. Empty when they say it themselves. */
  refusalText?: string;
  sendInTurn?: OpenWorkItem["changeBeside"];
  /** Whether nothing can be sent now, because another request about the same input is on its way. */
  isLocked?: boolean;
  /** Whether the title gets the focus once the form is there. */
  startsAtTitle?: boolean;
  /** The form can be out of sight when the answer arrives, so that no event could. */
  finish: (item: WorkItem) => void;
}>();
/** What the user entered. Bind it to keep that for the form of another list. */
const entered = defineModel<Partial<NewWorkItem>>("entered", { default: () => ({}) });
/** The draft or template in `start` is gone, or the list does not offer it. */
const emit = defineEmits<{ startLost: [] }>();
defineSlots<{ default?(): unknown }>();

const messages = useMessages(workItemMessages);
const { form, failure, reload } = useWorkItemForm(props.workspaceId, props.listId, props.start);

watch(
  failure,
  (refusal) => {
    const rejected = rejectedFields(refusal);
    if (rejected.includes("draftId") || rejected.includes("templateId")) emit("startLost");
  },
  { immediate: true },
);
</script>

<template>
  <WorkItemFormFields
    v-if="form"
    v-model:entered="entered"
    :workspace-id="workspaceId"
    :list-id="listId"
    :parent-id="parentId"
    :given="given"
    :draft-id="draftId"
    :conversion="conversion"
    :refusal-text="refusalText"
    :send-in-turn="sendInTurn"
    :is-locked="isLocked"
    :starts-at-title="startsAtTitle"
    :form="form"
    :reload-form="reload"
    :finish="finish"
  >
    <slot />
  </WorkItemFormFields>
  <ListWithoutWorkflow v-else-if="isRefusal(failure, 'LIST_WITHOUT_WORKFLOW')" :list-id="listId" />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-sm text-muted-foreground">{{ messages.create.loading }}</p>
</template>
