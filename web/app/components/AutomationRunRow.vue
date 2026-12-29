<script setup lang="ts">
import { automationRunMessages } from "~/messages/automationRuns";

/** One run in a history: what it is about, what came of it and why, and who started it when. */
const props = defineProps<{
  workspaceSlug: string;
  run: AutomationRun;
  /** Whose history this is, which every row would only repeat. */
  subject: AutomationRunSubject["kind"];
}>();

const messages = useMessages(automationRunMessages);
const { nameRule, nameInitiator, describeOutcome } = useAutomationRunTexts();
const { formatDateTime } = useDates();

const title = computed(() =>
  props.subject === "rule" ? nameWorkItem(props.run.workItem) : nameRule(props.run.rule),
);
const outcome = computed(() => describeOutcome(props.run));
</script>

<template>
  <div class="space-y-1 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
      <NuxtLink
        :to="toRunPath(workspaceSlug, run.id)"
        class="flex touch-target min-w-0 items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
      >
        {{ title }}
      </NuxtLink>
      <AutomationMark
        :icon="outcome.icon"
        :text="outcome.label"
        :colors="outcome.colors"
        :is-in-progress="run.state === 'pending'"
      />
    </div>
    <p v-if="run.state !== 'done' && run.state !== 'pending'" class="wrap-anywhere">
      {{ run.rule.isHidden ? messages.hiddenRuleDetail : outcome.detail }}
    </p>
    <p class="wrap-anywhere text-muted-foreground">
      <time :datetime="run.happenedAt">{{ formatDateTime(run.happenedAt) }}</time>
      · {{ messages.history.startedBy(nameInitiator(run)) }}
    </p>
  </div>
</template>
