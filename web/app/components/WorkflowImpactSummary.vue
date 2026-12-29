<script setup lang="ts">
import { workflowImpactMessages } from "~/messages/workflowImpact";

/**
 * What a change touches, before it is saved: projects, lists, statuses with their work items, transitions
 * with the roles that lose them, and the automation rules that then need a repair.
 */
const props = withDefaults(
  defineProps<{
    impact: WorkflowImpact;
    /** Statuses that do not go, for the names of the transitions that end at them. */
    staying?: readonly WorkflowStatus[];
    /** Whether the API names the roles to the user. Otherwise it leaves them out. */
    canSeeRoles: boolean;
    /** Whether the statuses are gone afterwards, and not only for the lists that are affected. */
    isRetirement?: boolean;
  }>(),
  { staying: () => [] },
);

const messages = useMessages(workflowImpactMessages);
const titleId = useId();

const projectCount = computed(() => props.impact.projects.length + props.impact.hiddenProjects);
const listCount = computed(() => props.impact.lists.length + props.impact.hiddenLists);
const ruleCount = computed(
  () => props.impact.automationRules.length + props.impact.hiddenAutomationRules,
);
const transitions = computed(() => nameImpactedTransitions(props.impact, props.staying));
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-3 text-sm">
    <p :id="titleId" class="font-semibold">{{ messages.impact.title }}</p>

    <WorkflowImpactGroup
      v-if="projectCount > 0"
      :title="messages.impact.projects(projectCount)"
      :count="impact.projects.length"
    >
      <li v-for="project in impact.projects" :key="project.id" class="py-2 wrap-anywhere">
        {{ project.name }}
      </li>
      <li v-if="impact.hiddenProjects > 0" class="py-2 text-muted-foreground">
        {{ messages.impact.hidden(impact.hiddenProjects) }}
      </li>
    </WorkflowImpactGroup>

    <WorkflowImpactGroup
      v-if="listCount > 0"
      :title="messages.impact.lists(listCount)"
      :count="impact.lists.length"
    >
      <li v-for="list in impact.lists" :key="list.id" class="py-2 wrap-anywhere">
        {{ list.name }}
      </li>
      <li v-if="impact.hiddenLists > 0" class="py-2 text-muted-foreground">
        {{ messages.impact.hidden(impact.hiddenLists) }}
      </li>
    </WorkflowImpactGroup>
    <p v-else>{{ messages.impact.noLists }}</p>

    <template v-if="impact.statuses.length > 0">
      <WorkflowImpactGroup
        :title="messages.impact.statuses(impact.statuses.length)"
        :count="impact.statuses.length"
      >
        <li
          v-for="status in impact.statuses"
          :key="status.statusId"
          class="flex flex-wrap justify-between gap-x-4 py-2"
        >
          <span class="min-w-0 wrap-anywhere">{{ status.name }}</span>
          <span class="text-muted-foreground">{{ messages.impact.items(status.items) }}</span>
        </li>
      </WorkflowImpactGroup>
      <p class="text-muted-foreground">{{ messages.impact.itemsEverywhere }}</p>

      <WorkflowImpactGroup
        v-if="transitions.length > 0"
        :title="messages.impact.transitions(transitions.length)"
        :count="transitions.length"
      >
        <li v-for="transition in transitions" :key="transition.id" class="py-2 wrap-anywhere">
          {{ transition.name }}
          <span v-if="canSeeRoles" class="block text-muted-foreground">
            {{
              transition.roles.length > 0
                ? messages.impact.losingRoles(transition.roles.join(", "))
                : messages.impact.noRole
            }}
          </span>
        </li>
      </WorkflowImpactGroup>
      <p v-else>{{ messages.impact.noTransitions }}</p>
      <p v-if="transitions.length > 0 && !canSeeRoles" class="text-muted-foreground">
        {{ messages.impact.rolesHidden }}
      </p>
    </template>

    <template v-if="ruleCount > 0">
      <WorkflowImpactGroup
        :title="messages.impact.automationRules(ruleCount)"
        :count="impact.automationRules.length"
      >
        <li v-for="rule in impact.automationRules" :key="rule.id" class="py-2 wrap-anywhere">
          {{ rule.name }}
        </li>
        <li v-if="impact.hiddenAutomationRules > 0" class="py-2 text-muted-foreground">
          {{ messages.impact.hiddenAutomationRules(impact.hiddenAutomationRules) }}
        </li>
      </WorkflowImpactGroup>
      <p class="text-muted-foreground">
        {{
          isRetirement ? messages.impact.automationRulesStop : messages.impact.automationRulesMiss
        }}
      </p>
    </template>
  </div>
</template>
