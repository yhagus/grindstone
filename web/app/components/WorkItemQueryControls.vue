<script setup lang="ts">
import { ArrowDownUp, CircleAlert, Eye, Group, ListFilter, Waypoints } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemGanttMessages } from "~/messages/workItemGantt";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * Buttons that say how the work items of a list are filtered, sorted and grouped and what is visible of them,
 * and open the controls for that. What the user did not apply yet stays while the controls are closed.
 */
const props = defineProps<{
  workspaceId: string;
  place: QueryPlace;
  /** What the API refused in the present filter, order and groups. */
  problems?: QueryProblems;
  layout: ViewLayout;
  /** The keys of visible properties that the user cannot use. */
  brokenProperties: readonly string[];
  /** The IDs of the kinds that a Gantt should draw and that are gone. */
  brokenLinks: readonly string[];
}>();
const expression = defineModel<WorkItemExpression | undefined>("expression", { required: true });
const sorts = defineModel<readonly WorkItemSort[]>("sorts", { required: true });
/** Empty when nobody chose a field. The layout then decides. */
const groupBy = defineModel<string>("groupBy", { required: true });
const properties = defineModel<readonly string[] | undefined>("properties", { required: true });

/** Which relationships a Gantt draws. */
const links = defineModel<readonly DrawnLink[] | undefined>("links", { required: true });

type Panel = "filter" | "sort" | "group" | "properties" | "links";

const messages = useMessages(workItemFilterMessages);
const viewTexts = useMessages(workItemViewMessages);
const ganttTexts = useMessages(workItemGanttMessages);
const { fields } = useWorkItemQueryFields(props.workspaceId);
const id = useId();

const openPanel = ref<Panel>();
/** Whether the user opened it or is busy in it. Another one that needs a repair then stays closed. */
const isPanelInUse = ref(false);
const brokenPanels = computed(() => {
  const { filter = [], sorts: brokenSorts = [], groupBy: isGroupBroken } = props.problems ?? {};
  const panels: Panel[] = [];
  if (filter.length > 0) panels.push("filter");
  if (brokenSorts.length > 0) panels.push("sort");
  if (isGroupBroken) panels.push("group");
  if (props.brokenProperties.length > 0) panels.push("properties");
  if (props.brokenLinks.length > 0) panels.push("links");
  return panels;
});
/** Nothing is loaded for controls that nobody opened. */
const wasFilterOpened = ref(false);

watch(openPanel, (panel) => {
  if (panel === "filter") wasFilterOpened.value = true;
});
watch(
  [
    () => props.problems,
    () => props.brokenProperties.length > 0,
    () => props.brokenLinks.length > 0,
  ],
  () => {
    const [first] = brokenPanels.value;
    if (first && !isPanelInUse.value) openPanel.value = first;
  },
  { immediate: true },
);

/** On a Board, the statuses are the columns until somebody chooses another field. */
const group = computed({
  get: () => groupBy.value || (props.layout === "board" ? DEFAULT_BOARD_GROUP : ""),
  set: (key) => {
    groupBy.value = key;
  },
});
const standardProperties = computed(() =>
  listStandardProperties(props.layout, groupBy.value, props.place.listId !== undefined),
);

const buttons = computed(() => {
  const conditions = countConditions(startFilter(expression.value));
  const { title, summary, sort } = messages.value;
  const texts = viewTexts.value;
  const field = fields.value?.find(({ key }) => key === group.value)?.name ?? group.value;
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
    {
      panel: "group",
      icon: Group,
      isActive: groupBy.value !== "",
      text: group.value ? texts.groupBy.summary(field) : texts.groupBy.title,
    },
    {
      panel: "properties",
      icon: Eye,
      isActive: properties.value !== undefined,
      text: properties.value
        ? texts.properties.summary(properties.value.length)
        : texts.properties.title,
    },
    {
      panel: "links",
      icon: Waypoints,
      isActive: links.value !== undefined,
      text: links.value
        ? ganttTexts.value.links.summary(links.value.length)
        : ganttTexts.value.links.title,
    },
  ] as const;
});
const offeredButtons = computed(() =>
  buttons.value.filter(({ panel }) => {
    // A Calendar has its days in place of groups.
    if (panel === "group") return props.layout !== "calendar";
    return panel !== "links" || props.layout === "gantt";
  }),
);

function toggle(panel: Panel): void {
  isPanelInUse.value = openPanel.value !== panel;
  openPanel.value = openPanel.value === panel ? undefined : panel;
}
</script>

<template>
  <div class="space-y-3" @focusin="isPanelInUse = openPanel !== undefined">
    <div class="flex flex-wrap gap-1">
      <button
        v-for="{ panel, icon, isActive, text } in offeredButtons"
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
        <CircleAlert
          v-if="brokenPanels.includes(panel)"
          class="size-4 text-destructive"
          aria-hidden="true"
        />
      </button>
    </div>
    <div v-show="openPanel === 'filter'" :id="`${id}-filter`" class="rounded-lg border p-3">
      <WorkItemFilterBuilder
        v-if="wasFilterOpened"
        v-model="expression"
        :workspace-id="workspaceId"
        :place="place"
        :problems="problems?.filter"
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
    <div v-show="openPanel === 'group'" :id="`${id}-group`" class="rounded-lg border p-3">
      <WorkItemGroupField
        v-if="openPanel === 'group'"
        v-model="group"
        :workspace-id="workspaceId"
        :can-be-none="layout !== 'board'"
        :has-problem="problems?.groupBy ?? false"
      />
    </div>
    <div v-show="openPanel === 'properties'" :id="`${id}-properties`" class="rounded-lg border p-3">
      <WorkItemPropertyFields
        v-if="openPanel === 'properties'"
        v-model="properties"
        :workspace-id="workspaceId"
        :standard="standardProperties"
        :broken-keys="brokenProperties"
      />
    </div>
    <div
      v-if="layout === 'gantt'"
      v-show="openPanel === 'links'"
      :id="`${id}-links`"
      class="rounded-lg border p-3"
    >
      <WorkItemDrawnLinks
        v-if="openPanel === 'links'"
        v-model="links"
        :workspace-id="workspaceId"
      />
    </div>
  </div>
</template>
