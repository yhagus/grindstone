<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/**
 * Enters a moment in the time zone of the user. The model is a timestamp of the API, and empty for none or
 * while the date or the time is incomplete. `problemId` is the ID of a text elsewhere that says what is wrong,
 * instead of `error`.
 */
defineProps<{ label: string; error?: string; problemId?: string }>();
const model = defineModel<string>({ required: true });

const messages = useMessages(customFieldMessages);
const { preferences } = usePreferences();
const timeZone = computed(() => preferences.value.timeZone || readDeviceTimeZone());

/** What the field shows. It stays as typed while the timestamp says the same. */
const shown = ref(toLocalDateTime(model.value, timeZone.value));

watch([model, timeZone], ([timestamp, zone], [, previousZone]) => {
  const isOwnEdit = zone === previousZone && readTimestamp(shown.value) === timestamp;
  if (!isOwnEdit) shown.value = toLocalDateTime(timestamp, zone);
});

function readTimestamp(localDateTime: string): string {
  return fromLocalDateTime(localDateTime, timeZone.value) ?? "";
}

function handleInput(localDateTime: string): void {
  shown.value = localDateTime;
  model.value = readTimestamp(localDateTime);
}
</script>

<template>
  <TextField
    :model-value="shown"
    :label="label"
    type="datetime-local"
    :hint="messages.value.timeZone(nameTimeZone(timeZone))"
    :error="error"
    :problem-id="problemId"
    @update:model-value="handleInput"
  />
</template>
