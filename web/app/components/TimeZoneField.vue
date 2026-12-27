<script setup lang="ts">
import { preferenceMessages } from "~/messages/preferences";

/** Chooses an IANA time zone. An empty text means the one of the device. */
const model = defineModel<string>({ required: true });

const messages = useMessages(preferenceMessages);

const options = computed(() => {
  // Browsers leave UTC out of their list. Another device may know a zone that this one does not.
  const zones = new Set(["UTC", ...Intl.supportedValuesOf("timeZone"), model.value]);
  zones.delete("");
  return {
    "": messages.value.timeZone.device(describeZone(readDeviceTimeZone())),
    ...Object.fromEntries([...zones].map((zone) => [zone, describeZone(zone)])),
  };
});

function describeZone(zone: string): string {
  return zone.replaceAll("_", " ");
}
</script>

<template>
  <SelectField v-model="model" :name="messages.timeZone.name" :options="options" />
</template>
