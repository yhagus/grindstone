<script setup lang="ts">
import { preferenceMessages } from "~/messages/preferences";

/** Chooses an IANA time zone. An empty text means the one of the device. */
const model = defineModel<string>({ required: true });

const messages = useMessages(preferenceMessages);

const options = computed(() => ({
  "": messages.value.timeZone.device(nameTimeZone(readDeviceTimeZone())),
  ...nameTimeZones(model.value),
}));
</script>

<template>
  <SelectField v-model="model" :name="messages.timeZone.name" :options="options" />
</template>
