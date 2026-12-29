<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/**
 * Shows when a rule acts and what it does, in words, also as it was at a former time. A part that the API
 * withholds is explained.
 */
const props = defineProps<{
  workspaceId: string;
  rule: Pick<AutomationRule, "place" | "definition" | "withheld">;
}>();

const messages = useMessages(automationMessages);
const { describeEvent } = useAutomationTexts(props.workspaceId);
const { statuses } = useAutomationStatuses(props.workspaceId, props.rule.place);
const { describeAction } = useAutomationActionTexts(props.workspaceId);

const filter = computed(() => startFilter(props.rule.definition?.filter));

function isWithheld(part: "trigger" | "filter" | "actions"): boolean {
  return props.rule.withheld.includes(`definition.${part}`);
}
</script>

<template>
  <dl class="space-y-4 text-sm [&_dt]:font-semibold">
    <div class="space-y-1">
      <dt>{{ messages.summary.trigger }}</dt>
      <dd v-if="isWithheld('trigger')" class="text-muted-foreground">
        {{ messages.summary.hiddenPart }}
      </dd>
      <dd v-else-if="rule.definition?.trigger" class="wrap-anywhere">
        {{ describeEvent(rule.definition.trigger, statuses) }}
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.summary.filter }}</dt>
      <dd v-if="isWithheld('filter')" class="text-muted-foreground">
        {{ messages.summary.hiddenPart }}
      </dd>
      <dd v-else-if="filter.nodes.length === 0">{{ messages.summary.everyItem }}</dd>
      <dd v-else>
        <WorkItemFilterSummary
          :workspace-id="workspaceId"
          :place="toBranch(rule.place)"
          :filter="filter"
        />
      </dd>
    </div>
    <div class="space-y-1">
      <dt>{{ messages.summary.actions }}</dt>
      <dd v-if="isWithheld('actions')" class="text-muted-foreground">
        {{ messages.summary.hiddenPart }}
      </dd>
      <dd v-else>
        <ol class="list-decimal space-y-1 ps-5">
          <li
            v-for="(action, index) in rule.definition?.actions ?? []"
            :key="index"
            class="wrap-anywhere"
          >
            {{ describeAction(action) }}
            <LazyRichText
              v-if="action.text"
              :text="action.text"
              surface="comment"
              class="mt-1 border-s ps-3"
            />
          </li>
        </ol>
      </dd>
    </div>
    <div v-if="rule.definition?.timeZone" class="space-y-1">
      <dt>{{ messages.summary.timeZone }}</dt>
      <dd>{{ nameTimeZone(rule.definition.timeZone) }}</dd>
    </div>
  </dl>
</template>
