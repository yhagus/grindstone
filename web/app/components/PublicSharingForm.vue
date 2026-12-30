<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { publicSharingMessages } from "~/messages/publicSharing";

type PublicSharing = components["schemas"]["v1PublicSharing"];

/** Turns public sharing on and off. `settings` is what the API said last. */
const props = defineProps<{ settings: PublicSharing }>();
const emit = defineEmits<{ saved: [settings: PublicSharing] }>();

const { $api } = useNuxtApp();
const messages = useMessages(publicSharingMessages);
const { describeApiError } = useApiErrorMessages();
const id = useId();

/** What the user chose and has not saved. Without that, the box follows the API. */
const choice = ref<boolean>();
const isEnabled = computed({
  get: () => choice.value ?? props.settings.enabled,
  set: (chosen) => {
    choice.value = chosen;
  },
});
const isSaved = ref(false);

const effect = computed(() => {
  const { enabled, publicationCount } = props.settings;
  return messages.value[enabled ? "closes" : "opens"](publicationCount);
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSaved.value = false;
  const body = { enabled: isEnabled.value };
  emit("saved", await unwrap($api.PUT("/api/v1/settings/public-sharing", { body })));
  choice.value = undefined;
  isSaved.value = true;
});
</script>

<template>
  <form class="max-w-2xl space-y-6" @input="isSaved = false" @submit.prevent="submit">
    <Alert v-if="error" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ describeApiError(error) }}</AlertDescription>
    </Alert>

    <div class="flex items-start gap-3">
      <input
        :id="id"
        v-model="isEnabled"
        type="checkbox"
        name="public-sharing"
        :aria-describedby="`${id}-hint ${id}-effect`"
        class="mt-0.5 size-4 shrink-0 accent-primary"
      />
      <div class="space-y-2">
        <Label :for="id">{{ messages.label }}</Label>
        <p :id="`${id}-hint`" class="text-sm text-muted-foreground">{{ messages.hint }}</p>
        <p :id="`${id}-effect`" class="text-sm">{{ effect }}</p>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-4">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.saving : messages.save }}
      </Button>
      <p role="status" class="text-sm text-success">
        <template v-if="isSaved">
          {{ settings.enabled ? messages.savedOn : messages.savedOff }}
        </template>
      </p>
    </div>
  </form>
</template>
