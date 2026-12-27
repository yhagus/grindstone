<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/** Deletes the open workflow and returns to the list. The API refuses that while something uses it. */
const props = defineProps<{ workspace: { id: string; slug: string }; workflow: Workflow }>();
/** Comes before the page is left, so that nothing in it is worth a question any more. */
const emit = defineEmits<{ removed: [] }>();

const messages = useMessages(workflowMessages);
const titleId = useId();
const { deleteWorkflow } = useWorkflowRequests(props.workspace.id);
const { announce } = useTreeNotice();
const openFromHere = useNavigationFromHere();

async function remove(): Promise<void> {
  const { id, name } = props.workflow;
  try {
    await deleteWorkflow(id);
  } catch (error) {
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  emit("removed");
  await nextTick();
  await openFromHere(`/${props.workspace.slug}/workflows`);
  announce(messages.value.remove.done(name));
}

function explainRemoval(error: unknown): string | undefined {
  return isRefusal(error, "WORKFLOW_IN_USE") ? messages.value.remove.inUse : undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.remove.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.remove.detail }}</p>
    </div>
    <RowAction
      :label="messages.remove.submit"
      :subject="workflow.name"
      :question="messages.remove.question(workflow.name)"
      :run="remove"
      :explain="explainRemoval"
    />
  </section>
</template>
