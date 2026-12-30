<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/** Offers the custom fields of a list for which an intake form does not ask yet. */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  usedFieldIds: readonly string[];
}>();
const emit = defineEmits<{ add: [field: CustomField] }>();

const messages = useMessages(intakeMessages);
const { configuration, failure, reload } = useFieldConfiguration(props.workspaceId, () => ({
  kind: "list",
  id: props.listId,
}));

const offered = computed(() =>
  configuration.value
    ? listFormFields(configuration.value)
        .map(({ field }) => field)
        .filter((field) => isAskable(field) && !props.usedFieldIds.includes(field.id))
    : undefined,
);
const fieldNames = computed(() =>
  Object.fromEntries((offered.value ?? []).map(({ id, name }) => [id, name])),
);
const enteredId = ref("");
/** The first one until the user chooses, and when the chosen one is used or gone. */
const chosenId = computed({
  get: () =>
    enteredId.value in fieldNames.value ? enteredId.value : (offered.value?.[0]?.id ?? ""),
  set: (id) => {
    enteredId.value = id;
  },
});

function handleAdd(): void {
  const field = offered.value?.find(({ id }) => id === chosenId.value);
  if (field) emit("add", field);
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="offered?.length === 0" class="text-sm text-muted-foreground">
    {{ messages.questions.noFields }}
  </p>
  <div v-else-if="offered" class="flex min-w-0 flex-wrap items-end gap-3">
    <SelectField
      v-model="chosenId"
      class="min-w-0"
      :name="messages.questions.field"
      :options="fieldNames"
    />
    <Button type="button" variant="outline" class="touch-target" @click="handleAdd">
      <Plus aria-hidden="true" />{{ messages.questions.addField }}
    </Button>
  </div>
</template>
