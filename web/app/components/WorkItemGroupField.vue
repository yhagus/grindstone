<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemViewMessages } from "~/messages/workItemViews";

/** Chooses the field that groups the work items. Without `canBeNone`, the layout always has groups. */
const props = defineProps<{ workspaceId: string; canBeNone: boolean; hasProblem: boolean }>();
const groupBy = defineModel<string>({ required: true });

const messages = useMessages(workItemViewMessages);
const filterTexts = useMessages(workItemFilterMessages);
const { fields, failure, reload } = useWorkItemQueryFields(props.workspaceId);

const options = computed(() => {
  const offered = (fields.value ?? []).filter(({ canGroup }) => canGroup);
  const names: Record<string, string> = props.canBeNone ? { "": messages.value.groupBy.none } : {};
  for (const { key, name } of offered) names[key] = name;
  // What cannot be chosen any more stays until the user chooses something else.
  if (!(groupBy.value in names)) {
    names[groupBy.value] = filterTexts.value.unavailableField(groupBy.value);
  }
  return names;
});
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!fields" role="status" class="text-sm text-muted-foreground">
    {{ filterTexts.loading }}
  </p>
  <SelectField
    v-else
    v-model="groupBy"
    class="max-w-sm"
    :name="messages.groupBy.field"
    :options="options"
    :hint="messages.groupBy.hint"
    :error="hasProblem ? messages.groupBy.unavailable : undefined"
  />
</template>
