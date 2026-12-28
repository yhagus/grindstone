<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * Asks what a change of the saved views needs. Open it with `showDialog("saved-view")` after setting `task`.
 * `done` says that the tabs changed, so the focus belongs to the open one.
 */
const props = defineProps<{ view: OpenView; task: ViewTask }>();
const emit = defineEmits<{ focusTab: [] }>();

const messages = useMessages(workItemViewMessages);
const profile = useLoadedProfile();
const { useDialogModel, returnFocus } = useFrameDialogs();
const isOpen = useDialogModel("saved-view");
const { open } = props.view;

/** The open view as it was when the dialog opened, because a change can take it away. */
const subject = shallowRef<SavedView>();
let isDone = false;
watch(
  isOpen,
  (isOpening) => {
    if (!isOpening) return;
    isDone = false;
    subject.value = open.value;
  },
  { immediate: true },
);

const texts = computed((): { title: string; detail?: string } => {
  const { create, rename, duplicate, unshare, arrange, delete: removal } = messages.value;
  const { name = "", owner, visibility } = subject.value ?? {};
  switch (props.task) {
    case "create":
      return create;
    case "rename":
      return rename;
    case "duplicate":
      return duplicate;
    case "arrange":
      return arrange;
    case "unshare": {
      const isOwn = !owner || owner.id === profile.value?.id;
      return {
        title: unshare.title(name),
        detail: isOwn ? unshare.own : unshare.others(owner.name),
      };
    }
    case "delete":
      return {
        title: removal.title(name),
        detail: visibility === "shared" ? removal.shared : removal.personal,
      };
  }
});

function finish(): void {
  isDone = true;
  isOpen.value = false;
}

function handleCloseFocus(event: Event): void {
  returnFocus(event);
  // The button that opened it can be about another view now, or gone.
  if (isDone) emit("focusTab");
}

onBeforeUnmount(() => {
  isOpen.value = false;
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="handleCloseFocus">
      <div class="space-y-2 pr-8">
        <DialogTitle class="wrap-anywhere">{{ texts.title }}</DialogTitle>
        <DialogDescription v-if="texts.detail">{{ texts.detail }}</DialogDescription>
      </div>
      <WorkItemViewArrangement v-if="task === 'arrange'" :view="view" @opened="finish" />
      <WorkItemViewConfirmation
        v-else-if="task === 'delete' || task === 'unshare'"
        :view="view"
        :task="task"
        @done="finish"
      />
      <WorkItemViewForm v-else :view="view" :task="task" @done="finish" />
    </DialogContent>
  </Dialog>
</template>
