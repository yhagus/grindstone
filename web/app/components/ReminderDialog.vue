<script setup lang="ts">
import type { components } from "~/generated/api";
import { reminderMessages } from "~/messages/reminders";

/**
 * Sets and changes reminders over any page of a workspace. Open it with `openReminder()` of `useReminderForm()`.
 * It holds the input also while another dialog is open in its place, and asks before that is lost.
 */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const router = useRouter();
const messages = useMessages(reminderMessages);
const { openDialog, showDialog, closeDialog, returnFocus } = useFrameDialogs();
const request = useReminderRequest();
const saved = useSavedReminder();
const { session, input, hasInput, isSending, problems, begin, submit, end } = useReminderSession(
  props.workspace.id,
);
const leaving = useTemplateRef("leaving");

const isActive = computed(() => session.value !== undefined);
const title = computed(() =>
  session.value?.reminder ? messages.value.changeTitle : messages.value.remindMe,
);

watch(
  request,
  (asked) => {
    if (!asked) return;
    request.value = undefined;
    begin(asked);
  },
  { flush: "sync", immediate: true },
);
watch(openDialog, (current) => {
  // What took the place of this dialog is closed.
  if (!current && isActive.value) showDialog("reminder");
});
watch(isActive, (isStillActive) => {
  if (!isStillActive && openDialog.value === "reminder") closeDialog();
});

async function close(): Promise<void> {
  // Without the answer, nobody knows whether the input is still needed.
  if (isSending.value) return;
  if (hasInput.value) await leaving.value?.ask();
  else end();
}

// It opened over a page that is gone now. With input, the user has decided about that already.
onScopeDispose(
  router.afterEach((to, from, failure) => {
    if (!failure && to.path !== from.path && !hasInput.value && !isSending.value) end();
  }),
);
onBeforeUnmount(() => {
  saved.value = undefined;
  if (openDialog.value === "reminder") closeDialog();
});
</script>

<template>
  <div>
    <Dialog :open="isActive && openDialog === 'reminder'" @update:open="close">
      <DialogContent @close-auto-focus="returnFocus">
        <div class="space-y-2 pr-8">
          <DialogTitle>{{ title }}</DialogTitle>
          <DialogDescription>{{ messages.private }}</DialogDescription>
        </div>
        <ReminderForm
          v-if="session"
          v-model:note="input.note"
          v-model:local-time="input.localTime"
          :session="session"
          :problems="problems"
          :is-sending="isSending"
          @submit="submit"
          @close="close"
        />
      </DialogContent>
    </Dialog>
    <ReminderNotice
      :reminder="isActive ? undefined : saved"
      :workspace-slug="workspace.slug"
      @dismiss="saved = undefined"
    />
    <LeaveConfirmation
      ref="leaving"
      :is-edited="hasInput"
      :detail="messages.unsaved"
      :submit="messages.discard"
      @left="end"
    />
  </div>
</template>
