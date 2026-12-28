<script setup lang="ts">
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** Lets this browser show the notifications of the user, or stops that. Only then it asks for the permission. */
const props = defineProps<{
  /** The key of the installation for which the browser subscribes. */
  publicKey: string;
  /** Whether the user chose browser push for any event. */
  hasEvents: boolean;
}>();

const { isSupported, isBlocked, isOn, turnOn, turnOff, followKey } = useNuxtApp().$push;
const messages = useMessages(notificationSettingsMessages);
const { describeApiError } = useApiErrorMessages();
const titleId = useId();

watch(() => props.publicKey, followKey, { immediate: true });

const isBusy = ref(false);
const wasDismissed = ref(false);
const error = shallowRef<unknown>();

async function handleToggle(): Promise<void> {
  if (isBusy.value) return;
  isBusy.value = true;
  error.value = undefined;
  wasDismissed.value = false;
  try {
    if (isOn.value) await turnOff();
    else wasDismissed.value = (await turnOn(props.publicKey)) === "dismissed";
  } catch (failure) {
    error.value = failure;
  } finally {
    isBusy.value = false;
  }
}

const label = computed(() => {
  const { turnOff: off, turningOff, turnOn: on, turningOn } = messages.value.push;
  if (isOn.value) return isBusy.value ? turningOff : off;
  return isBusy.value ? turningOn : on;
});
const status = computed(() => {
  const { on, off, denied, dismissed } = messages.value.push;
  if (isOn.value) return on;
  if (isBlocked.value) return denied;
  return wasDismissed.value ? dismissed : off;
});
const problem = computed(() => {
  if (!error.value) return undefined;
  const { serviceUnreachable, unavailable } = messages.value.push;
  if (error.value instanceof PushServiceError) return serviceUnreachable;
  if (isRefusal(error.value, "PUSH_UNAVAILABLE")) return unavailable;
  return describeApiError(error.value);
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3 text-sm">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-base font-semibold">{{ messages.push.title }}</h2>
      <p class="max-w-prose text-muted-foreground">{{ messages.push.detail }}</p>
    </div>
    <p v-if="!isSupported">{{ messages.push.unsupported }}</p>
    <template v-else>
      <p role="status" class="max-w-prose">{{ status }}</p>
      <p v-if="isOn && !hasEvents" class="max-w-prose">{{ messages.push.nothingChosen }}</p>
      <p v-if="problem" role="alert" class="max-w-prose text-destructive">{{ problem }}</p>
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isBusy"
        @click="handleToggle"
      >
        {{ label }}
      </Button>
    </template>
  </section>
</template>
