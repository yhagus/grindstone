<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { pageVersionMessages } from "~/messages/pageVersions";

/** Restores a version after saying what that does. `revision` is that of the page that the user saw. */
const props = defineProps<{
  workspaceId: string;
  pageId: string;
  versionId: string;
  name: string;
  revision: number;
}>();
const emit = defineEmits<{
  restored: [name: string];
  /** The user wants to see what the page has become since. */
  outdated: [];
}>();

const messages = useMessages(pageVersionMessages);
const { describeApiError } = useApiErrorMessages();
const { explainRefusal } = usePageVersionTexts();
const { restore } = usePageVersions(props.workspaceId, props.pageId);

const isOpen = ref(false);
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  await restore(props.versionId, props.revision);
  isOpen.value = false;
  emit("restored", props.name);
});
const problem = computed(
  () => error.value && (explainRefusal(error.value) ?? describeApiError(error.value)),
);
const isOutdated = computed(() => isRefusal(error.value, "PAGE_CHANGED"));

watch(isOpen, (isOpening) => {
  if (isOpening) error.value = undefined;
});

let isLookingAgain = false;
function lookAgain(): void {
  isLookingAgain = true;
  isOpen.value = false;
}

/** The comparison takes the focus once it is there. */
function handleCloseFocus(event: Event): void {
  if (!isLookingAgain) return;
  isLookingAgain = false;
  event.preventDefault();
  emit("outdated");
}
</script>

<template>
  <Button type="button" class="touch-target" aria-haspopup="dialog" @click="isOpen = true">
    {{ messages.restore.open }}
  </Button>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="handleCloseFocus">
      <DialogTitle class="pr-10 wrap-anywhere">{{ messages.restore.title(name) }}</DialogTitle>
      <DialogDescription as-child>
        <ul class="list-disc space-y-1 pl-5 text-sm">
          <li v-for="effect in messages.restore.effects" :key="effect">{{ effect }}</li>
        </ul>
      </DialogDescription>
      <form class="space-y-4" @submit.prevent="submit">
        <Alert v-if="problem" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <div class="flex flex-wrap gap-2">
          <Button v-if="isOutdated" type="button" class="touch-target" @click="lookAgain">
            {{ messages.restore.reload }}
          </Button>
          <Button
            v-else
            type="submit"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSubmitting"
          >
            {{ isSubmitting ? messages.restore.submitting : messages.restore.submit }}
          </Button>
          <Button type="button" variant="outline" class="touch-target" @click="isOpen = false">
            {{ messages.restore.cancel }}
          </Button>
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>
