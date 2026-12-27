<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { workflowMessages } from "~/messages/workflows";

/** Edits one status of the open workflow, in the place of its button. */
defineProps<{
  workspaceId: string;
  status: WorkflowStatus;
  categories: readonly StatusCategory[];
  change: ChangeWorkflow;
}>();
const emit = defineEmits<{ saved: [name: string] }>();

const messages = useMessages(workflowMessages);
const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, trigger, (opened) =>
  opened.querySelector("input")?.select(),
);
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    :aria-label="messages.status.editTitle(status.name)"
    class="max-w-lg rounded-md border p-3"
  >
    <WorkflowStatusForm
      :workspace-id="workspaceId"
      :status="status"
      :categories="categories"
      :change="change"
      @saved="emit('saved', $event)"
      @close="close"
    />
  </div>
  <button
    v-else
    ref="trigger"
    type="button"
    :aria-label="`${messages.status.edit}: ${status.name}`"
    :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
    @click="open"
  >
    {{ messages.status.edit }}
  </button>
</template>
