<script setup lang="ts">
import { CircleAlert, X } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { preferenceMessages } from "~/messages/preferences";

/**
 * Says that the last choices of the user did not reach their account and offers to try again, or to drop
 * them when the account got another value meanwhile. It floats over the page. A dialog covers that, so it holds one of its own with `isInline`.
 */
const { isInline = false } = defineProps<{ isInline?: boolean }>();

const { accountSettings } = useNuxtApp().$settings;
const common = useMessages(commonMessages);
const messages = useMessages(preferenceMessages);

const unsaved = computed(() => accountSettings.value.filter(({ hasProblem }) => hasProblem.value));
const hasProblem = computed(() => unsaved.value.length > 0);
const contested = computed(() => unsaved.value.filter(({ isContested }) => isContested.value));
const isContested = computed(() => contested.value.length > 0);
const isDismissed = ref(false);
const isSaving = ref(false);

watch([hasProblem, isContested], () => {
  isDismissed.value = false;
});

async function handleRetry(): Promise<void> {
  if (isSaving.value) return;
  isSaving.value = true;
  await Promise.all(unsaved.value.map((settings) => settings.retry()));
  isSaving.value = false;
}

function handleRevert(): void {
  if (isSaving.value) return;
  for (const settings of contested.value) settings.revert();
}
</script>

<template>
  <Alert
    v-if="hasProblem && !isDismissed"
    :class="
      isInline
        ? undefined
        : 'fixed right-4 bottom-20 z-40 w-[calc(100%-2rem)] max-w-sm border-input pr-14 shadow-md md:bottom-4'
    "
  >
    <CircleAlert aria-hidden="true" />
    <AlertDescription class="text-foreground">
      <p>{{ messages.unsaved }}</p>
      <p v-if="isContested" class="mt-1">{{ messages.changedElsewhere }}</p>
      <div class="mt-2 flex flex-wrap gap-2">
        <Button
          variant="outline"
          size="sm"
          class="h-auto touch-target py-1.5 whitespace-normal aria-disabled:opacity-50"
          :aria-disabled="isSaving"
          @click="handleRetry"
        >
          {{ common.tryAgain }}
        </Button>
        <Button
          v-if="isContested"
          variant="outline"
          size="sm"
          class="h-auto touch-target py-1.5 whitespace-normal aria-disabled:opacity-50"
          :aria-disabled="isSaving"
          @click="handleRevert"
        >
          {{ messages.useSaved }}
        </Button>
      </div>
    </AlertDescription>
    <Button
      v-if="!isInline"
      variant="ghost"
      size="icon-sm"
      class="absolute top-2 right-2 touch-target"
      :aria-label="common.close"
      @click="isDismissed = true"
    >
      <X aria-hidden="true" />
    </Button>
  </Alert>
</template>
