<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";

/** Deletes the open view or ends its sharing, below a text that says what that means. */
const props = defineProps<{ view: OpenView; task: "delete" | "unshare" }>();
const emit = defineEmits<{ done: [] }>();

const messages = useMessages(workItemViewMessages);
const { describeViewError } = useViewErrors();
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (props.task === "delete") await props.view.remove();
  else await props.view.setVisibility("personal");
  emit("done");
});
const texts = computed(() => messages.value[props.task]);
</script>

<template>
  <form class="space-y-4" @submit.prevent="submit">
    <p v-if="error" role="alert" class="text-sm text-destructive">{{ describeViewError(error) }}</p>
    <Button
      type="submit"
      :variant="task === 'delete' ? 'destructive' : 'default'"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? texts.submitting : texts.submit }}
    </Button>
  </form>
</template>
