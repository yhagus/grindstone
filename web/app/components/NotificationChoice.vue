<script setup lang="ts">
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** Chooses how the user hears of one group of events, over the channels that the installation offers. */
defineProps<{ channels: NotificationChannels }>();
const delivery = defineModel<Delivery>({ required: true });

const messages = useMessages(notificationSettingsMessages);
const id = useId();

const isPushed = computed({
  get: () => delivery.value.push === "immediate",
  set: (isOn) => {
    delivery.value = { ...delivery.value, push: isOn ? "immediate" : "off" };
  },
});
</script>

<template>
  <div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
    <div class="flex items-center gap-2">
      <Checkbox
        :id="`${id}-inbox`"
        :model-value="delivery.inbox"
        @update:model-value="delivery = { ...delivery, inbox: $event }"
      />
      <Label :for="`${id}-inbox`" class="touch-target font-normal">
        {{ messages.channels.inbox }}
      </Label>
    </div>
    <div v-if="channels.push" class="flex items-center gap-2">
      <Checkbox :id="`${id}-push`" v-model="isPushed" :disabled="!delivery.inbox" />
      <Label :for="`${id}-push`" class="touch-target font-normal">
        {{ messages.channels.push }}
      </Label>
    </div>
    <div v-if="channels.email" class="flex items-center gap-2">
      <Label :for="`${id}-email`" class="font-normal">{{ messages.channels.email }}</Label>
      <NativeSelect
        :id="`${id}-email`"
        :model-value="delivery.email"
        :disabled="!delivery.inbox"
        @update:model-value="delivery = { ...delivery, email: $event }"
      >
        <option v-for="(text, pace) in messages.channels.emailOptions" :key="pace" :value="pace">
          {{ text }}
        </option>
      </NativeSelect>
    </div>
  </div>
</template>
