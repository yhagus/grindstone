<script setup lang="ts">
import { automationRunMessages } from "~/messages/automationRuns";

/** The runs that `useAutomationRuns()` holds, for the section of a rule as for that of a work item. */
const props = defineProps<{
  workspaceSlug: string;
  history: AutomationRuns;
  subject: AutomationRunSubject["kind"];
}>();

const messages = useMessages(automationRunMessages);
const { runs, failure, hasEarlier, loadEarlier, reload } = props.history;
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!runs" role="status" class="text-sm text-muted-foreground">
    {{ messages.history.loading }}
  </p>
  <p v-else-if="runs.length === 0" class="text-sm text-muted-foreground">
    {{ subject === "rule" ? messages.history.noneOfRule : messages.history.noneOfItem }}
  </p>
  <div v-else class="space-y-4">
    <ol class="divide-y border-y">
      <li v-for="run in runs" :key="run.id" class="py-3">
        <AutomationRunRow :workspace-slug="workspaceSlug" :run="run" :subject="subject" />
      </li>
    </ol>
    <LoadMoreButton v-if="hasEarlier" :label="messages.history.earlier" :load="loadEarlier" />
  </div>
</template>
