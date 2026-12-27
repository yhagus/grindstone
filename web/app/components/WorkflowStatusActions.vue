<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { workflowImpactMessages } from "~/messages/workflowImpact";
import { workflowMessages } from "~/messages/workflows";

/** Edits one status of the open workflow, in the place of its buttons, or starts its removal. */
defineProps<{
  workspaceId: string;
  status: WorkflowStatus;
  categories: readonly StatusCategory[];
  change: ChangeWorkflow;
}>();
const emit = defineEmits<{ saved: [name: string]; retire: [] }>();

const messages = useMessages(workflowMessages);
const impactMessages = useMessages(workflowImpactMessages);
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
  <div v-else class="flex flex-wrap gap-2">
    <button
      ref="trigger"
      type="button"
      :aria-label="`${messages.status.edit}: ${status.name}`"
      :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
      @click="open"
    >
      {{ messages.status.edit }}
    </button>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      :aria-label="`${impactMessages.retirement.remove}: ${status.name}`"
      @click="emit('retire')"
    >
      {{ impactMessages.retirement.remove }}
    </Button>
  </div>
</template>
