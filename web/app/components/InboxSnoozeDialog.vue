<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** Asks until when to set notifications aside. Open it with `showDialog("snooze")`. */
const props = defineProps<{ send: (until: string) => Promise<void> }>();
/** After the focus went back, which can be to the page when the entry is gone. */
const emit = defineEmits<{ closed: [] }>();

const messages = useMessages(inboxMessages);
const { describeApiError } = useApiErrorMessages();
const { useDialogModel, returnFocus } = useFrameDialogs();
const isOpen = useDialogModel("snooze");

const until = ref("");
const isInvalid = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isInvalid.value = !(Date.parse(until.value) > Date.now());
  if (isInvalid.value) return;
  try {
    await props.send(until.value);
    isOpen.value = false;
  } catch (failure) {
    // The clock of the API can be ahead.
    isInvalid.value = isRefusal(failure, "VALIDATION_FAILED");
    if (!isInvalid.value) throw failure;
  }
});

async function handleSubmit(event: Event): Promise<void> {
  const { currentTarget: form } = event;
  await submit(event);
  await nextTick();
  if (isInvalid.value && form instanceof HTMLFormElement) focusFirstInvalidField(form);
}

watch(isOpen, (isOpening) => {
  if (!isOpening) return;
  until.value = "";
  isInvalid.value = false;
  error.value = undefined;
});

function handleCloseFocus(event: Event): void {
  returnFocus(event);
  emit("closed");
}

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="handleCloseFocus">
      <div class="space-y-2">
        <DialogTitle>{{ messages.snooze.title }}</DialogTitle>
        <DialogDescription>{{ messages.snooze.detail }}</DialogDescription>
      </div>
      <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
        <p v-if="error" role="alert" class="text-sm text-destructive">
          {{ describeApiError(error) }}
        </p>
        <CustomFieldDateTime
          v-model="until"
          :label="messages.snooze.moment"
          :error="isInvalid ? messages.snooze.invalid : undefined"
        />
        <div class="flex flex-wrap gap-2">
          <Button
            type="submit"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSubmitting"
          >
            {{ messages.snooze.submit }}
          </Button>
          <Button type="button" variant="outline" class="touch-target" @click="isOpen = false">
            {{ messages.snooze.cancel }}
          </Button>
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>
