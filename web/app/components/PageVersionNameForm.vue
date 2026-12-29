<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { pageVersionMessages } from "~/messages/pageVersions";

/** Asks for the name of a version. `send` saves it. The slot holds further buttons. */
const props = defineProps<{
  label: string;
  hint?: string;
  submitText: string;
  /** What the version is called now. */
  name?: string;
  send: (name: string) => Promise<void>;
}>();
defineSlots<{ default?(): unknown }>();

const messages = useMessages(pageVersionMessages);
const { describeApiError } = useApiErrorMessages();
const { explainRefusal } = usePageVersionTexts();

const typed = ref(props.name ?? "");
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const name = typed.value.trim();
  if (name === "" || name.length > LONGEST_VERSION_NAME)
    throw new RangeError("Not a possible name");
  await props.send(name);
  typed.value = props.name ?? "";
});

const nameError = computed(() => {
  const isInvalid =
    error.value instanceof RangeError || rejectedFields(error.value).includes("name");
  return isInvalid ? messages.value.naming.invalid(LONGEST_VERSION_NAME) : undefined;
});
const problem = computed(() => {
  if (!error.value || nameError.value) return undefined;
  return explainRefusal(error.value) ?? describeApiError(error.value);
});
</script>

<template>
  <!-- The form validates the field, so the browser's own messages are turned off. -->
  <form class="max-w-sm space-y-3" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TextField
      v-model="typed"
      :label="label"
      :hint="hint"
      :error="nameError"
      name="version-name"
      autocomplete="off"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.naming.submitting : submitText }}
      </Button>
      <slot />
    </div>
  </form>
</template>
