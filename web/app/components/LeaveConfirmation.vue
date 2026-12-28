<script setup lang="ts">
import { useEventListener } from "@vueuse/core";
import type { RouteLocationNormalized } from "vue-router";

import { commonMessages } from "~/messages/common";

/**
 * Asks before the user leaves a page whose edits are not saved, for another page and when the tab
 * closes. `detail` says what is lost. It asks nobody whom the session no longer lets see the page. Another dialog of the frame can
 * take the place of the question. The user then stays. `isSamePlace` tells whether another address still
 * shows what the page is about, for something whose address can change. `isLeftOn` tells whether an address
 * of the same page no longer shows it, for something that only the query names. `finishSaving` saves what a page
 * without a button for that still can, so that it asks only about the rest. `save` is one more answer, which keeps the edits elsewhere and then leaves.
 */
const props = defineProps<{
  isEdited: boolean;
  detail: string;
  /** Replaces the text of the button that leaves. */
  submit?: string;
  isSamePlace?: (to: RouteLocationNormalized) => boolean;
  isLeftOn?: (to: RouteLocationNormalized) => boolean;
  finishSaving?: () => Promise<void>;
  save?: { label: string; run: () => Promise<void>; explain: (error: unknown) => string };
}>();
/** The user chose to go. What was not saved is given up. */
const emit = defineEmits<{ left: [] }>();

const { isSignedIn, activeIdentity, isReloading } = useNuxtApp().$session;
const messages = useMessages(commonMessages);
const { openDialog, showDialog, closeDialog, returnFocus } = useFrameDialogs();
/** A page can hold several of these, for example one more for the open work item. Only one asks. */
const isWaiting = ref(false);
const isAsking = computed(() => isWaiting.value && openDialog.value === "leave");
/** Continues or cancels the navigation that waits for the user. */
let answerPending: ((mayLeave: boolean) => void) | undefined;

function answer(mayLeave: boolean): void {
  if (mayLeave && isWaiting.value) emit("left");
  answerPending?.(mayLeave);
  answerPending = undefined;
  if (isAsking.value) closeDialog();
  isWaiting.value = false;
}

watch(isAsking, (isStillAsking) => {
  if (!isStillAsking) answer(false);
});

async function confirmLeaving(from: RouteLocationNormalized): Promise<boolean> {
  // The route guard closes the page then.
  const isIdentityChanged =
    activeIdentity.value !== undefined && activeIdentity.value !== from.meta.dashboard;
  if (!props.isEdited || !isSignedIn.value || isIdentityChanged) return true;

  if (props.finishSaving) {
    await props.finishSaving();
    // The page tells this component what is left only then.
    await nextTick();
    if (!props.isEdited) return true;
  }

  return ask();
}

/** Asks also without a navigation, for something that the user closes. Returns whether they may go. */
function ask(): Promise<boolean> {
  // A second navigation takes the place of the one that waits.
  answer(false);
  savingError.value = undefined;
  isWaiting.value = true;
  showDialog("leave");
  return new Promise((resolve) => {
    answerPending = resolve;
  });
}

/** Without the answer to `save`, nobody knows whether anything is lost. */
function leave(): void {
  if (!isSaving.value) answer(true);
}

defineExpose({ ask });

const {
  isSubmitting: isSaving,
  error: savingError,
  submit: saveAndLeave,
} = useFormSubmission(async () => {
  await props.save?.run();
  if (isAsking.value) answer(true);
});

/** What the page is about within its workspace, such as one role. */
function readItem({ params }: RouteLocationNormalized): Record<string, unknown> {
  return { ...params, workspace: undefined };
}

onBeforeRouteLeave((_to, from) => confirmLeaving(from));
// The page also stays open when its workspace moves to another address, which loses nothing.
onBeforeRouteUpdate((to, from) => {
  const isStaying = isSame(readItem(to), readItem(from))
    ? !props.isLeftOn?.(to)
    : props.isSamePlace?.(to);
  return isStaying || confirmLeaving(from);
});
// Without the form, there is nothing left to lose.
onBeforeUnmount(() => answer(true));

// A page that listens to this opens more slowly on Back, so it does so only while there are edits.
useEventListener(
  () => (props.isEdited ? window : undefined),
  "beforeunload",
  (event) => {
    if (!isReloading.value) event.preventDefault();
  },
);
</script>

<template>
  <Dialog :open="isAsking" @update:open="answer(false)">
    <DialogContent @close-auto-focus="returnFocus">
      <div class="space-y-2 pr-8">
        <DialogTitle>{{ messages.leave.question }}</DialogTitle>
        <DialogDescription>{{ detail }}</DialogDescription>
      </div>
      <p v-if="save && savingError" role="alert" class="text-sm text-destructive">
        {{ save.explain(savingError) }}
      </p>
      <div class="flex flex-wrap gap-2">
        <Button class="touch-target" @click="answer(false)">{{ messages.leave.stay }}</Button>
        <Button
          v-if="save"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSaving"
          @click="saveAndLeave"
        >
          {{ save.label }}
        </Button>
        <Button
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSaving"
          @click="leave"
        >
          {{ submit ?? messages.leave.submit }}
        </Button>
      </div>
    </DialogContent>
  </Dialog>
</template>
