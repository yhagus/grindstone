<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationRunMessages } from "~/messages/automationRuns";

/** The rule of a run as it was at the event, with the way to what there is of it now. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  details: AutomationRunDetails;
}>();

const messages = useMessages(automationRunMessages);
const { namePlace } = useAutomationPlaces(() => props.workspace);
const titleId = useId();

const formerRule = computed(() => {
  const { run, definition, withheld } = props.details;
  const place: AutomationRulePlace = run.rule.place ?? { kind: "workspace" };
  return { place, definition, withheld };
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1 text-sm">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.definition.title }}</h2>
      <p class="text-muted-foreground">{{ messages.definition.detail }}</p>
      <p v-if="details.run.rule.place" class="wrap-anywhere">
        {{ messages.definition.place(namePlace(details.run.rule.place)) }}
      </p>
      <p v-if="details.run.rule.isDeleted" class="font-medium">{{ messages.definition.deleted }}</p>
      <NuxtLink
        :to="toRulePath(workspace.slug, details.run.rule.id)"
        class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
      >
        {{
          details.run.rule.isDeleted
            ? messages.definition.openDeleted
            : messages.definition.openRule
        }}
      </NuxtLink>
    </div>
    <AutomationDefinitionSummary :workspace-id="workspace.id" :rule="formerRule" />
  </section>
</template>
