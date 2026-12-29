<script setup lang="ts">
import { automationRunMessages } from "~/messages/automationRuns";

/** What became of each action of a run, in their order. */
const props = defineProps<{ workspaceId: string; details: AutomationRunDetails }>();

const messages = useMessages(automationRunMessages);
const { describeAction, failure, reload } = useAutomationActionTexts(props.workspaceId);
const { describeResult } = useAutomationRunTexts();
const { formatDateTime } = useDates();
const titleId = useId();

const isAnyoneNamed = computed(() => props.details.definition?.actions?.some(namesPeople) ?? false);
const results = computed(() => {
  const { actions, definition, run } = props.details;
  return actions.map((result, index) => {
    const action = definition?.actions?.[index];
    return {
      ...describeResult(result, run),
      // The rule can name what the user may not view in its actions, which leaves only their results.
      name: action ? describeAction(action) : messages.value.actions.unnamed(index + 1),
      attempt: result.attempt,
      finishedAt: result.finishedAt,
    };
  });
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.actions.title }}</h2>
    <LoadFailure v-if="failure && isAnyoneNamed" :error="failure" @retry="reload" />
    <ol class="divide-y border-y text-sm">
      <li
        v-for="({ name, icon, label, colors, detail, attempt, finishedAt }, index) in results"
        :key="index"
        class="flex gap-2 py-3"
      >
        <span class="shrink-0 text-muted-foreground" aria-hidden="true">{{ index + 1 }}.</span>
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
            <span class="min-w-0 font-medium wrap-anywhere">{{ name }}</span>
            <AutomationMark :icon="icon" :text="label" :colors="colors" />
          </div>
          <p v-if="detail">{{ detail }}</p>
          <p v-if="attempt && finishedAt" class="text-muted-foreground">
            {{ messages.actions.inAttempt(attempt, formatDateTime(finishedAt)) }}
          </p>
        </div>
      </li>
    </ol>
  </section>
</template>
