<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * The conditions of a filter, without a form of their own: `<WorkItemFilterBuilder>` applies them, and a larger
 * form can hold them beside other fields. The model changes with every edit. `problems` are the paths that the
 * API refused in `refused`. Each marks its condition until that is edited. The slot holds what makes sense
 * only once the fields are loaded.
 */
const props = defineProps<{
  workspaceId: string;
  allowedFields?: readonly string[];
  place?: QueryPlace;
  /** The filter that the API answered about. Every edit makes new objects, so an old one shows what was refused. */
  refused: FilterGroup;
  problems?: readonly string[];
  /** See `<WorkItemFilterBuilder>`. */
  hasFixedCondition?: boolean;
}>();
const filter = defineModel<FilterGroup>({ required: true });
defineSlots<{ default?(): unknown }>();

const messages = useMessages(workItemFilterMessages);
const { fields: availableFields, failure, reload } = useWorkItemQueryFields(props.workspaceId);
const fields = computed(() => {
  const allowed = props.allowedFields;
  return allowed
    ? availableFields.value?.filter(({ key }) => allowed.includes(key))
    : availableFields.value;
});
const mostConditions = computed(() => MOST_CONDITIONS - (props.hasFixedCondition ? 1 : 0));

const openProblems = computed(() =>
  (props.problems ?? [])
    .map((path) => locateProblem(props.refused, path))
    .filter(
      ({ nodeId }) =>
        findFilterNode(filter.value, nodeId) === findFilterNode(props.refused, nodeId),
    ),
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <div v-else class="space-y-3">
    <WorkItemFilterGroup
      v-model="filter"
      :workspace-id="workspaceId"
      :place="place ?? {}"
      :fields="fields"
      :problems="openProblems"
      :depth="hasFixedCondition ? 2 : 1"
      :most="mostConditions"
      :is-full="countConditions(filter) >= mostConditions"
    />
    <slot />
  </div>
</template>
