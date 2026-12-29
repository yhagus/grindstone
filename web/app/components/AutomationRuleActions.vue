<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/** Enables, disables and deletes a rule at once. */
const props = defineProps<{ workspaceId: string; rule: AutomationRule }>();
const emit = defineEmits<{
  /** `done` says what the user did, and is absent when only somebody else's change came to light. */
  changed: [rule: AutomationRule, done?: string];
  deleted: [done: string];
}>();

const messages = useMessages(automationMessages);
const { changeRule, loadRule, deleteRule } = useAutomationRequests(props.workspaceId);

async function toggle(): Promise<void> {
  const enabled = !props.rule.enabled;
  try {
    const changed = await changeRule(props.rule, { enabled });
    const { done } = messages.value.actions;
    emit("changed", changed, (enabled ? done.enabled : done.disabled)(changed.name));
  } catch (failure) {
    if (isRefusal(failure, "AUTOMATION_RULE_CHANGED"))
      emit("changed", await loadRule(props.rule.id));
    throw failure;
  }
}

async function remove(): Promise<void> {
  const { id, name } = props.rule;
  await deleteRule(id);
  emit("deleted", messages.value.actions.done.deleted(name));
}

function explain(error: unknown): string | undefined {
  const { changedMeanwhile, notEnabled } = messages.value.actions;
  if (isRefusal(error, "AUTOMATION_RULE_CHANGED")) return changedMeanwhile;
  return isRefusal(error, "VALIDATION_FAILED") ? notEnabled : undefined;
}
</script>

<template>
  <div class="flex flex-wrap items-start gap-2">
    <RowAction
      :label="rule.enabled ? messages.actions.disable : messages.actions.enable"
      :subject="rule.name"
      :run="toggle"
      :explain="explain"
    />
    <RowAction
      :label="messages.actions.delete"
      :subject="rule.name"
      :question="messages.actions.deleteQuestion(rule.name)"
      :run="remove"
      :explain="explain"
    />
  </div>
</template>
