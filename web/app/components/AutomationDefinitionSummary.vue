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
const {
  describeAction,
  failure: peopleFailure,
  reload: reloadPeople,
} = useAutomationActionTexts(props.workspaceId);

const actions = computed(() => props.rule.definition?.actions ?? []);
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
      <dd v-else-if="rule.definition?.trigger">
        <AutomationEventSummary
          :workspace-id="workspaceId"
          :place="rule.place"
          :event="rule.definition.trigger"
        />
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
          <li v-for="(action, index) in actions" :key="index" class="wrap-anywhere">
            {{ describeAction(action) }}
            <LazyRichText
              v-if="action.text"
              :text="action.text"
              surface="comment"
              class="mt-1 border-s ps-3"
            />
          </li>
        </ol>
        <LoadFailure
          v-if="peopleFailure && actions.some(namesPeople)"
          :error="peopleFailure"
          class="mt-2"
          @retry="reloadPeople"
        />
      </dd>
    </div>
    <div v-if="rule.definition?.timeZone" class="space-y-1">
      <dt>{{ messages.summary.timeZone }}</dt>
      <dd>{{ nameTimeZone(rule.definition.timeZone) }}</dd>
    </div>
  </dl>
</template>
