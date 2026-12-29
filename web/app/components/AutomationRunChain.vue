<script setup lang="ts">
import { automationRunMessages } from "~/messages/automationRuns";

/** What led to a run: the change of a person, and the rules that started one another after it. */
const props = defineProps<{ workspaceSlug: string; details: AutomationRunDetails }>();

const messages = useMessages(automationRunMessages);
const { nameRuleInSentence, nameInitiator } = useAutomationRunTexts();
const titleId = useId();

/** Whether the loop check stopped this run because of that one. */
function isRepeated({ ruleId }: AutomationRunCause): boolean {
  const { run } = props.details;
  return run.reason === "loop" && ruleId === run.rule.id;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.chain.title }}</h2>
    <p v-if="details.chain.length === 0" class="text-sm wrap-anywhere">
      {{ messages.chain.byPerson(nameInitiator(details.run)) }}
    </p>
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ messages.chain.detail }}</p>
      <ol class="list-decimal space-y-2 ps-5 text-sm wrap-anywhere">
        <li>{{ messages.chain.changed(nameInitiator(details.run)) }}</li>
        <li v-for="(cause, index) in details.chain" :key="cause.runId ?? index">
          <span v-if="cause.isHidden || !cause.runId" class="text-muted-foreground">
            {{ messages.chain.hidden }}
          </span>
          <NuxtLink
            v-else
            :to="toRunPath(workspaceSlug, cause.runId)"
            class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
          >
            {{ messages.chain.ran(cause.ruleName ?? messages.hiddenRuleInSentence) }}
          </NuxtLink>
          <span v-if="isRepeated(cause)" class="block font-medium">
            {{ messages.chain.repeated }}
          </span>
        </li>
        <li aria-current="true" class="font-medium">
          {{ messages.chain.thisRun(nameRuleInSentence(details.run.rule)) }}
        </li>
      </ol>
    </template>
  </section>
</template>
