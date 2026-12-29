<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationRunMessages } from "~/messages/automationRuns";

/**
 * The history of a rule, on its page. With `is-gone` the rule itself is not there: a deleted one keeps its
 * history, and for any other nothing appears, because the user may not know of it.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  ruleId: string;
  isGone?: boolean;
}>();

const messages = useMessages(automationRunMessages);
const history = useAutomationRuns(props.workspace.id, { kind: "rule", id: props.ruleId });
const { runs } = history;
const titleId = useId();
</script>

<template>
  <section v-if="!isGone || runs" :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.history.title }}</h2>
      <p class="text-sm text-muted-foreground">
        {{ isGone ? messages.history.ofDeletedRule : messages.history.ofRule }}
      </p>
    </div>
    <AutomationRunList :workspace-slug="workspace.slug" :history="history" subject="rule" />
  </section>
</template>
