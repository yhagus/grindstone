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
/** Somebody wrote on the page after the comparison. The user can restore all the same, whatever is there. */
const hasChanged = ref(false);
const lookAgainButton = useTemplateRef("lookAgainButton");
const { isSubmitting, error, submit } = useFormSubmission(async () => {
  try {
    await restore(props.versionId, hasChanged.value ? undefined : props.revision);
  } catch (failure) {
    if (isRefusal(failure, "PAGE_CHANGED")) await offerChoice();
    throw failure;
  }
  isOpen.value = false;
  emit("restored", props.name);
});

/** The button that was pressed means something else then, so another press must not follow by accident. */
async function offerChoice(): Promise<void> {
  hasChanged.value = true;
  await nextTick();
  lookAgainButton.value?.querySelector("button")?.focus();
}

const problem = computed(
  () => error.value && (explainRefusal(error.value) ?? describeApiError(error.value)),
);

watch(isOpen, (isOpening) => {
  if (!isOpening) return;
  error.value = undefined;
  hasChanged.value = false;
});

const submitLabel = computed(() => {
  const { submitting, anyway, submit: asCompared } = messages.value.restore;
  if (isSubmitting.value) return submitting;
  return hasChanged.value ? anyway : asCompared;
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
          <span v-if="hasChanged" ref="lookAgainButton">
            <Button type="button" class="touch-target" @click="lookAgain">
              {{ messages.restore.reload }}
            </Button>
          </span>
          <Button
            type="submit"
            :variant="hasChanged ? 'outline' : 'default'"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSubmitting"
          >
            {{ submitLabel }}
          </Button>
          <Button type="button" variant="outline" class="touch-target" @click="isOpen = false">
            {{ messages.restore.cancel }}
          </Button>
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>
