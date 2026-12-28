<script setup lang="ts">
import { ArrowDownUp, ListFilter } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * Two buttons that say how the work items of a list are filtered and sorted, and open the controls for that.
 * What the user did not apply yet stays while the controls are closed.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  /** What the API refused in the present filter and order. */
  problems?: QueryProblems;
  /** Whether the page puts the filter beside a condition of its own, which takes a condition and a group. */
  hasFixedCondition?: boolean;
}>();
const expression = defineModel<WorkItemExpression | undefined>("expression", { required: true });
const sorts = defineModel<readonly WorkItemSort[]>("sorts", { required: true });

type Panel = "filter" | "sort";

const messages = useMessages(workItemFilterMessages);
const id = useId();

const openPanel = ref<Panel>();
/** Nothing is loaded for controls that nobody opened. */
const wasFilterOpened = ref(false);

watch(openPanel, (panel) => {
  if (panel === "filter") wasFilterOpened.value = true;
});
watch(
  () => props.problems,
  (problems) => {
    if (problems) openPanel.value = problems.filter.length > 0 ? "filter" : "sort";
  },
);

const buttons = computed(() => {
  const conditions = countConditions(startFilter(expression.value));
  const { title, summary, sort } = messages.value;
  return [
    {
      panel: "filter",
      icon: ListFilter,
      isActive: conditions > 0,
      text: conditions > 0 ? summary(conditions) : title,
    },
    {
      panel: "sort",
      icon: ArrowDownUp,
      isActive: sorts.value.length > 0,
      text: sorts.value.length > 0 ? sort.summary(sorts.value.length) : sort.title,
    },
  ] as const;
});

function toggle(panel: Panel): void {
  openPanel.value = openPanel.value === panel ? undefined : panel;
}
</script>

<template>
  <div class="space-y-3">
    <div class="flex flex-wrap gap-1">
      <button
        v-for="{ panel, icon, isActive, text } in buttons"
        :key="panel"
        type="button"
        class="inline-flex h-6 touch-target items-center gap-1 rounded-2xl border px-[6px] text-xs font-medium"
        :class="
          isActive
            ? 'border-theme-border bg-theme-subtle text-theme-text hover:bg-theme-subtle-hover'
            : 'border-transparent text-muted-foreground hover:bg-accent hover:text-foreground'
        "
        :aria-expanded="openPanel === panel"
        :aria-controls="`${id}-${panel}`"
        @click="toggle(panel)"
      >
        <component :is="icon" class="size-4" aria-hidden="true" />{{ text }}
      </button>
    </div>
    <div v-show="openPanel === 'filter'" :id="`${id}-filter`" class="rounded-lg border p-3">
      <WorkItemFilterBuilder
        v-if="wasFilterOpened"
        v-model="expression"
        :workspace-id="workspaceId"
        :place="place"
        :problems="problems?.filter"
        :has-fixed-condition="hasFixedCondition"
      />
    </div>
    <div v-show="openPanel === 'sort'" :id="`${id}-sort`" class="rounded-lg border p-3">
      <WorkItemSortFields
        v-if="openPanel === 'sort'"
        v-model="sorts"
        :workspace-id="workspaceId"
        :problems="problems?.sorts"
      />
    </div>
  </div>
</template>
