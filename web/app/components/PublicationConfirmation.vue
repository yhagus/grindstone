<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { publicationMessages } from "~/messages/publications";

/** Says what publishing or withdrawing does before `send` does it. */
const props = defineProps<{
  title: string;
  /** What happens, one sentence or two in each. */
  effects: string[];
  submitLabel: string;
  submittingLabel: string;
  /** Throws when the API refuses it. */
  send: () => Promise<void>;
}>();
const emit = defineEmits<{ done: []; cancelled: [] }>();

const messages = useMessages(publicationMessages);
const { describeApiError } = useApiErrorMessages();
const id = useId();
const heading = useTemplateRef("heading");

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  await props.send();
  emit("done");
});
const problem = computed(() => {
  if (!error.value) return undefined;
  return isRefusal(error.value, "AUTH_FORBIDDEN")
    ? messages.value.forbidden
    : describeApiError(error.value);
});

// The button that led here is gone.
onMounted(() => heading.value?.focus());
</script>

<template>
  <form class="space-y-4" :aria-labelledby="id" @submit.prevent="submit">
    <h3 :id="id" ref="heading" tabindex="-1" class="text-sm font-semibold outline-none">
      {{ title }}
    </h3>
    <ul class="list-disc space-y-2 pl-5 text-sm">
      <li v-for="effect in effects" :key="effect">{{ effect }}</li>
    </ul>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? submittingLabel : submitLabel }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('cancelled')">
        {{ messages.cancel }}
      </Button>
    </div>
  </form>
</template>
