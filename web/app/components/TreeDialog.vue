<script setup lang="ts">
import { treeMessages } from "~/messages/tree";

/**
 * Creates, renames or moves something in the tree of the open workspace. Open it with `openTreeDialog()`.
 * When what it is about is gone, it says so in place of the form.
 */
const messages = useMessages(treeMessages);
const workspace = useOpenWorkspace();
const { tree } = useWorkspaceTree();
const { subject } = useTreeDialog();
const { nameEntry } = useTreeNames();
const { useDialogModel, closeDialog, returnFocus } = useFrameDialogs();

const isOpen = useDialogModel("tree");
/** What the last dialog did, read out once it is closed. */
const outcome = ref("");
const announcedOutcome = ref("");

const entry = computed(() => {
  const found = subject.value && tree.value?.find(subject.value.entryId);
  return found?.isPathOnly ? undefined : found;
});
const node = computed(() => (entry.value && isReachedNode(entry.value) ? entry.value : undefined));
const createdKind = computed<NodeKind | undefined>(() => {
  if (subject.value?.task === "create-folder") return "folder";
  return subject.value?.task === "create-list" ? "list" : undefined;
});

const texts = computed(() => {
  const { create, rename, move, errors } = messages.value;
  if (createdKind.value && entry.value) {
    return { title: create[createdKind.value], detail: create.detail(nameEntry(entry.value)) };
  }
  if (subject.value?.task === "rename" && node.value) {
    return { title: rename.title(node.value.name), detail: rename.detail };
  }
  if (subject.value?.task === "move" && node.value) {
    return { title: move.title(node.value.name), detail: move.access[node.value.kind] };
  }
  return { title: errors.goneTitle, detail: errors.gone };
});

function finish(text: string): void {
  outcome.value = text;
  closeDialog();
}

async function handleCreated(created: { kind: NodeKind; id: string; name: string }): Promise<void> {
  finish(messages.value.create.done(created.name));
  if (workspace.value) await navigateTo(toNodePath(workspace.value.slug, created.kind, created.id));
}

function handleMoved(name: string, destination?: string): void {
  if (destination) finish(messages.value.move.done(name, destination));
  else closeDialog();
}

function handleCloseFocus(event: Event): void {
  announcedOutcome.value = outcome.value;
  returnFocus(event);
}

watch(isOpen, (isOpening) => {
  if (!isOpening) return;
  outcome.value = "";
  announcedOutcome.value = "";
});
</script>

<template>
  <p role="status" class="sr-only">{{ announcedOutcome }}</p>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="handleCloseFocus">
      <div class="space-y-2">
        <DialogTitle class="wrap-anywhere">{{ texts.title }}</DialogTitle>
        <DialogDescription class="wrap-anywhere">{{ texts.detail }}</DialogDescription>
      </div>
      <template v-if="tree && entry">
        <TreeCreateForm
          v-if="createdKind"
          :workspace-id="tree.workspaceId"
          :kind="createdKind"
          :container="entry"
          @created="handleCreated"
        />
        <TreeRenameForm
          v-else-if="node && subject?.task === 'rename'"
          :workspace-id="tree.workspaceId"
          :node="node"
          @renamed="finish(messages.rename.done($event))"
        />
        <TreeMoveForm
          v-else-if="node && subject?.task === 'move'"
          :tree="tree"
          :node="node"
          @moved="handleMoved(node.name, $event)"
        />
      </template>
    </DialogContent>
  </Dialog>
</template>
