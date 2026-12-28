<script setup lang="ts">
/** What the buttons and notes below an edit say. */
interface EditTexts {
  submit: string;
  submitting: string;
  discard: string;
  unsaved: string;
  /** Leave it out where the form itself says that the edit was saved. */
  saved?: string;
}

/** Saves or discards the edits of the form around it, and says whether there are any. */
const props = defineProps<{
  texts: EditTexts;
  isEdited: boolean;
  /** Whether the last edit was saved. It shows until the user edits something again. */
  wasSaved?: boolean;
  isSubmitting: boolean;
  /** Whether the edits cannot be saved as they are. The form explains why. */
  isBlocked?: boolean;
  /** Whether another button is the primary one of the page. */
  isSecondary?: boolean;
}>();
const emit = defineEmits<{ discard: [] }>();

function handleDiscard(): void {
  if (!props.isSubmitting) emit("discard");
}
</script>

<template>
  <div class="flex flex-wrap items-center gap-3 text-sm">
    <Button
      type="submit"
      :variant="isSecondary ? 'outline' : 'default'"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting || !isEdited || isBlocked"
    >
      {{ isSubmitting ? texts.submitting : texts.submit }}
    </Button>
    <Button
      v-if="isEdited"
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
      @click="handleDiscard"
    >
      {{ texts.discard }}
    </Button>
    <p v-if="isEdited">{{ texts.unsaved }}</p>
    <p v-else-if="wasSaved && texts.saved" role="status">{{ texts.saved }}</p>
  </div>
</template>
