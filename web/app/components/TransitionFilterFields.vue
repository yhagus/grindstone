<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/** Narrows the matrix of grants to one role and to the transitions from or to one status. */
const props = defineProps<{
  roles: TransitionGrants["roles"];
  statuses: readonly WorkflowStatus[];
}>();
const filter = defineModel<TransitionFilter>({ required: true });

const messages = useMessages(transitionMessages);
const titleId = useId();

const roleOptions = computed(() => toOptions(messages.value.matrix.everyRole, props.roles));
const statusOptions = computed(() => toOptions(messages.value.matrix.everyStatus, props.statuses));

function toOptions(
  every: string,
  choices: readonly { id: string; name: string }[],
): Record<string, string> {
  return { "": every, ...Object.fromEntries(choices.map(({ id, name }) => [id, name])) };
}

function change(changed: Partial<TransitionFilter>): void {
  filter.value = { ...filter.value, ...changed };
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="max-w-3xl space-y-3">
    <h2 :id="titleId" class="font-semibold">{{ messages.matrix.filters }}</h2>
    <div class="grid gap-4 sm:grid-cols-3">
      <SelectField
        :model-value="filter.roleId"
        :name="messages.matrix.role"
        :options="roleOptions"
        @update:model-value="change({ roleId: $event })"
      />
      <SelectField
        :model-value="filter.fromStatusId"
        :name="messages.matrix.from"
        :options="statusOptions"
        @update:model-value="change({ fromStatusId: $event })"
      />
      <SelectField
        :model-value="filter.toStatusId"
        :name="messages.matrix.to"
        :options="statusOptions"
        @update:model-value="change({ toStatusId: $event })"
      />
    </div>
  </div>
</template>
