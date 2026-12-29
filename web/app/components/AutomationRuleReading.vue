<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/** Shows a rule to somebody who cannot change it: what it does, what it may do and what it matches. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  rule: AutomationRule;
}>();

const messages = useMessages(automationMessages);
const { loadMatches } = useAutomationRequests(props.workspace.id);
const grantsId = useId();
</script>

<template>
  <div class="space-y-10">
    <div class="max-w-3xl space-y-4">
      <p>{{ rule.canEdit ? messages.rule.archived : messages.rule.readOnly }}</p>
      <AutomationDefinitionSummary :workspace-id="workspace.id" :rule="rule" />
    </div>
    <section :aria-labelledby="grantsId" class="max-w-3xl space-y-4">
      <h2 :id="grantsId" class="text-xl font-semibold">{{ messages.summary.grants }}</h2>
      <RoleGrantSummary
        :grants="rule.grants"
        :catalog="[...AUTOMATION_PERMISSIONS]"
        :empty="messages.summary.noGrants"
      />
    </section>
    <AutomationMatches
      :workspace-slug="workspace.slug"
      :basis="rule.updatedAt"
      :load="() => loadMatches(rule.id)"
    />
  </div>
</template>
