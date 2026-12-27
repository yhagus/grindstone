<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Enters a value for each custom field that the list requires and work items lack, by its key. */
const props = defineProps<{
  fields: readonly MissingField[];
  /** The destination, for the people who could be assigned there. */
  listId: string;
  /** Whether to mark what is missing. */
  wasTried: boolean;
  /** Whether the API refused the present value of a field. */
  isRefused: (key: string) => boolean;
}>();
const values = defineModel<Readonly<Record<string, CustomFieldValue>>>({ required: true });

const messages = useMessages(workItemMoveMessages);
const fieldTexts = useMessages(customFieldMessages);
const { describeInvalidValue } = useCustomFieldTexts();
const titleId = useId();

function read(field: CustomField): CustomFieldValue {
  return values.value[field.key] ?? null;
}

function enter(field: CustomField, value: CustomFieldValue): void {
  values.value = { ...values.value, [field.key]: value };
}

function findProblem(field: CustomField): string | undefined {
  if (props.isRefused(field.key)) return describeInvalidValue(field);
  return props.wasTried && read(field) === null ? fieldTexts.value.value.missing : undefined;
}
</script>

<template>
  <div role="group" :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1 text-sm">
      <h3 :id="titleId" class="font-semibold">{{ messages.values.title }}</h3>
      <p class="text-muted-foreground">{{ messages.values.detail }}</p>
    </div>
    <div v-for="{ field, items } in fields" :key="field.id" class="space-y-1">
      <DescribedFieldInput
        :model-value="read(field)"
        :field="field"
        is-required
        :list-id="listId"
        :error="findProblem(field)"
        @update:model-value="enter(field, $event)"
      />
      <p class="text-sm text-muted-foreground">
        {{ messages.values.lacking(messages.items(items)) }}
      </p>
    </div>
  </div>
</template>
