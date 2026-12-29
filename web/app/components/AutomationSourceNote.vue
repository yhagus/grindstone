<script setup lang="ts">
import { Zap } from "@lucide/vue";

import { automationRunMessages } from "~/messages/automationRuns";

/**
 * Says below something that a rule made who started the rule, which is named there already. The way to the run is
 * only for those who may see it.
 */
defineProps<{ workspaceSlug: string; source: AutomationSource; canOpen: boolean }>();

const messages = useMessages(automationRunMessages);
const { nameInitiator } = useAutomationRunTexts();
</script>

<template>
  <p class="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
    <span class="inline-flex min-w-0 items-center gap-1">
      <Zap aria-hidden="true" class="size-4 shrink-0" />
      <span class="min-w-0 wrap-anywhere">
        {{ messages.source.startedBy(nameInitiator(source)) }}
      </span>
    </span>
    <NuxtLink
      v-if="canOpen"
      :to="toRunPath(workspaceSlug, source.runId)"
      class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
    >
      {{ messages.source.open }}
      <span class="sr-only">{{
        messages.source.ofRule(source.ruleName ?? messages.hiddenRuleInSentence)
      }}</span>
    </NuxtLink>
  </p>
</template>
