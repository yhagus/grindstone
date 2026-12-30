<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationRunMessages } from "~/messages/automationRuns";

/** What a run is about: the work item, the event, both who started it and who acted, and when. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  run: AutomationRun;
}>();

const messages = useMessages(automationRunMessages);
const { nameRule, nameInitiator } = useAutomationRunTexts();
const place = computed((): AutomationRulePlace => props.run.rule.place ?? { kind: "workspace" });
const { formatDateTime } = useDates();
</script>

<template>
  <dl class="grid gap-x-8 gap-y-4 text-sm sm:grid-cols-2 [&_dt]:font-semibold">
    <div class="space-y-1">
      <dt>{{ messages.run.item }}</dt>
      <dd>
        <NuxtLink
          :to="toWorkItemPath(workspace.slug, run.workItem.key)"
          class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
        >
          {{ nameWorkItem(run.workItem) }}
        </NuxtLink>
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.run.event }}</dt>
      <dd v-if="!run.trigger">{{ messages.run.eventHidden }}</dd>
      <dd v-else>
        <AutomationEventSummary :workspace-id="workspace.id" :place="place" :event="run.trigger" />
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.run.initiator }}</dt>
      <dd class="wrap-anywhere">
        {{ nameInitiator(run) }}
        <code v-if="run.incomingEventId" class="block">{{ run.incomingEventId }}</code>
        <span v-else class="block text-muted-foreground">{{ messages.run.initiatorHint }}</span>
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.run.identity }}</dt>
      <dd class="wrap-anywhere">
        {{ nameRule(run.rule) }}
        <span class="block text-muted-foreground">{{ messages.run.identityHint }}</span>
        <span v-if="run.identityId" class="block text-xs text-muted-foreground">
          {{ messages.run.identityId }}: {{ run.identityId }}
        </span>
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.run.happenedAt }}</dt>
      <dd>
        <time :datetime="run.happenedAt">{{ formatDateTime(run.happenedAt) }}</time>
      </dd>
    </div>
    <div v-if="run.finishedAt || run.state === 'pending'" class="space-y-1">
      <dt>{{ messages.run.finishedAt }}</dt>
      <dd>
        <time v-if="run.finishedAt" :datetime="run.finishedAt">
          {{ formatDateTime(run.finishedAt) }}
        </time>
        <template v-else>{{ messages.run.notFinished }}</template>
      </dd>
    </div>
  </dl>
</template>
