<script setup lang="ts">
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/**
 * The names of a kind of relationship. With `isExisting`, nobody can change any more whether it has one or
 * two. `stored` holds what the API has now for each edited name that somebody else changed too, and
 * `refusal` is why it refused the form last.
 */
const props = defineProps<{
  content: RelationshipKindContent;
  errors: Partial<Record<string, string>>;
  refusal: unknown;
  stored?: Partial<RelationshipKindContent>;
  isExisting: boolean;
}>();
const emit = defineEmits<{ change: [edits: Partial<RelationshipKindContent>] }>();

const settingsTexts = useMessages(workItemSettingsMessages);
const messages = computed(() => settingsTexts.value.relationships);

const inverseNameHint = computed(() => {
  const name = props.stored?.inverseName;
  return name === undefined
    ? messages.value.inverseNameHint
    : messages.value.texts.edit.storedNow(name);
});
const inverseNameError = computed(() =>
  rejectedFields(props.refusal).includes("inverseName")
    ? messages.value.inverseNameInvalid
    : undefined,
);
</script>

<template>
  <div class="space-y-5">
    <p v-if="isExisting" class="text-sm text-muted-foreground">
      {{ content.isDirectional ? messages.directions.two : messages.directions.one }}.
      {{ messages.directionFixed }}
    </p>
    <ChoiceGroup
      v-else
      :model-value="content.isDirectional ? 'two' : 'one'"
      :name="messages.direction"
      :options="messages.directions"
      :hint="messages.directionHint"
      @update:model-value="emit('change', { isDirectional: $event === 'two' })"
    />
    <CatalogFields
      :content="content"
      :texts="messages.texts"
      :errors="errors"
      :stored="stored"
      @change="emit('change', $event)"
    />
    <TextField
      v-if="content.isDirectional"
      :model-value="content.inverseName"
      :label="messages.inverseName"
      name="entry-inverse-name"
      autocomplete="off"
      :hint="inverseNameHint"
      :error="inverseNameError"
      @update:model-value="emit('change', { inverseName: $event })"
    />
  </div>
</template>
