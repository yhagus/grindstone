<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * Asks what a change of the saved views needs. Open it with `showDialog("saved-view")` after setting `task`.
 * `done` says that the tabs changed, so the focus belongs to the open one.
 */
const props = defineProps<{ view: OpenView; task: ViewTask }>();
const emit = defineEmits<{ focusTab: [] }>();

const messages = useMessages(workItemViewMessages);
const publicationTexts = useMessages(publicationMessages);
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
// Who can read a view is shown as it is now, so there is nothing to show once the view is gone.
watch(open, (view) => {
  if (props.task === "publish" && view?.id !== subject.value?.id) isOpen.value = false;
});

const texts = computed((): { title: string; detail?: string } => {
  const { create, rename, duplicate, unshare, arrange, delete: removal } = messages.value;
  const { name = "", owner, visibility, publication } = subject.value ?? {};
  const isPublished = publication?.isPublished ?? false;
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
      const detail = isOwn ? unshare.own : unshare.others(owner.name);
      return {
        title: unshare.title(name),
        detail: isPublished ? `${detail} ${unshare.published}` : detail,
      };
    }
    case "publish":
      return {
        title: publicationTexts.value.title(name),
        detail: publicationTexts.value.kinds.view.detail,
      };
    case "delete": {
      const detail = visibility === "shared" ? removal.shared : removal.personal;
      return {
        title: removal.title(name),
        detail: isPublished ? `${detail} ${removal.published}` : detail,
      };
    }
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
      <ViewPublication v-else-if="task === 'publish'" :view="view" />
      <WorkItemViewForm v-else :view="view" :task="task" @done="finish" />
    </DialogContent>
  </Dialog>
</template>
