<script setup lang="ts">
import { pageExportMessages } from "~/messages/pageExport";
import { pageMessages } from "~/messages/pages";
import { pageTemplateMessages } from "~/messages/pageTemplates";
import { publicationMessages } from "~/messages/publications";
import { treeMessages } from "~/messages/tree";

/**
 * Changes something in the tree of the open workspace. Open it with `openTreeDialog()`.
 * When what it is about is gone, it says so in place of the form.
 */
const messages = useMessages(treeMessages);
const pageTexts = useMessages(pageMessages);
const exportTexts = useMessages(pageExportMessages);
const publications = useMessages(publicationMessages);
const templateTexts = useMessages(pageTemplateMessages);
const { tree } = useWorkspaceTree();
const workspace = useOpenWorkspace();
const { subject, openTreeDialog } = useTreeDialog();
const { nameEntry } = useTreeNames();
const { revealContainer } = useTreeBranches();
const { announce } = useTreeNotice();
const { useDialogModel, closeDialog, returnFocus } = useFrameDialogs();

const listTemplatePlaces = usePageTemplatePlaces();

const isOpen = useDialogModel("tree");
/** What the last dialog did, read out once it is closed. */
const outcome = ref("");

const entry = computed(() => {
  const found = subject.value && tree.value?.find(subject.value.entryId);
  return found?.isPathOnly ? undefined : found;
});
const node = computed(() => (entry.value && isReachedNode(entry.value) ? entry.value : undefined));
const createdKind = computed<"folder" | "list" | undefined>(() => {
  if (subject.value?.task === "create-folder") return "folder";
  return subject.value?.task === "create-list" ? "list" : undefined;
});
const archiveTask = computed(() => {
  const task = subject.value?.task;
  return task === "archive" || task === "unarchive" ? task : undefined;
});

const texts = computed(() => {
  const { create, rename, icon, workflow, move, share, restrict, unrestrict, trash, errors } =
    messages.value;
  if (createdKind.value && entry.value) {
    return { title: create[createdKind.value], detail: create.detail(nameEntry(entry.value)) };
  }
  if (subject.value?.task === "create-page" && entry.value) {
    const { title, detail } = pageTexts.value.create;
    return { title, detail };
  }
  if (subject.value?.task === "save-template" && entry.value) {
    const { title, detail } = templateTexts.value.save;
    return { title: title(entry.value.name), detail };
  }
  if (subject.value?.task === "export" && entry.value) {
    const { title, detail } = exportTexts.value;
    return { title: title(entry.value.name), detail };
  }
  if (subject.value?.task === "rename" && entry.value) {
    return { title: rename.title(entry.value.name), detail: rename.detail };
  }
  if (subject.value?.task === "change-icon" && entry.value) {
    return { title: icon.title(entry.value.name), detail: icon.detail };
  }
  if (subject.value?.task === "choose-workflow" && node.value) {
    return { title: workflow.title(node.value.name), detail: workflow.detail };
  }
  if (subject.value?.task === "move" && node.value) {
    return { title: move.title(node.value.name), detail: move.access[node.value.kind] };
  }
  if (subject.value?.task === "share" && node.value) {
    const { detail } = node.value.kind === "page" ? pageTexts.value.sharing : share;
    return { title: share.title(node.value.name), detail };
  }
  if (subject.value?.task === "publish" && node.value) {
    const { title, kinds } = publications.value;
    return { title: title(node.value.name), detail: kinds.page.detail };
  }
  if (subject.value?.task === "restrict" && node.value) {
    return { title: restrict.title(node.value.name), detail: restrict.detail };
  }
  if (subject.value?.task === "unrestrict" && node.value) {
    return { title: unrestrict.title(node.value.name), detail: unrestrict.detail };
  }
  if (archiveTask.value && entry.value) {
    const { title, detail } = messages.value[archiveTask.value];
    return { title: title(entry.value.name), detail };
  }
  if (subject.value?.task === "trash" && entry.value) {
    return { title: trash.title(entry.value.name), detail: trash.detail[entry.value.kind] };
  }
  return { title: errors.goneTitle, detail: errors.gone };
});

function finish(text: string): void {
  // The user closed it or left the workspace while the request was on its way.
  if (!isOpen.value) return;
  outcome.value = text;
  closeDialog();
}

/** The open page stays. The tree shows what is new. */
function handleCreated(container: ReachedEntry, name: string): void {
  if (tree.value) revealContainer(tree.value, container);
  finish(messages.value.create.done(name));
}

/** Whoever adds a page goes on with it, so it opens. */
async function handlePageCreated(id: string, name: string): Promise<void> {
  const wasOpen = isOpen.value;
  finish(messages.value.create.done(name));
  if (wasOpen && workspace.value) await navigateTo(toNodePath(workspace.value.slug, "page", id));
}

function handleMoved(name: string, destination?: string): void {
  if (destination) finish(messages.value.move.done(name, destination));
  else closeDialog();
}

function handleCloseFocus(event: Event): void {
  if (outcome.value) announce(outcome.value);
  returnFocus(event);
}

// It is about something in the workspace that the user has left.
watch(
  () => workspace.value?.id,
  () => {
    if (isOpen.value) closeDialog();
  },
);

watch(isOpen, (isOpening) => {
  if (isOpening) outcome.value = "";
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent
      :class="{ 'max-w-2xl': subject?.task === 'share' || subject?.task === 'publish' }"
      @close-auto-focus="handleCloseFocus"
    >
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
          @created="handleCreated(entry, $event.name)"
        />
        <PageCreateForm
          v-else-if="subject?.task === 'create-page'"
          :tree="tree"
          :container="entry"
          @created="handlePageCreated($event.id, $event.title)"
        />
        <PageTemplateForm
          v-else-if="node && subject?.task === 'save-template'"
          :key="node.id"
          :workspace-id="tree.workspaceId"
          :page="node"
          :places="listTemplatePlaces(node)"
          @created="finish(templateTexts.save.done($event))"
        />
        <PageExportForm
          v-else-if="node?.kind === 'page' && subject?.task === 'export'"
          :key="node.id"
          :workspace-id="tree.workspaceId"
          :page="node"
          @exported="finish(exportTexts.done($event))"
        />
        <TreeRenameForm
          v-else-if="subject?.task === 'rename'"
          :workspace-id="tree.workspaceId"
          :entry="entry"
          @renamed="finish(messages.rename.done($event))"
        />
        <TreeIconForm
          v-else-if="subject?.task === 'change-icon'"
          :workspace-id="tree.workspaceId"
          :entry="entry"
          @changed="finish(messages.icon.done(entry.name))"
        />
        <TreeWorkflowForm
          v-else-if="node && subject?.task === 'choose-workflow'"
          :key="node.id"
          :tree="tree"
          :list="node"
          @changed="finish(messages.workflow.done(node.name))"
        />
        <TreeMoveForm
          v-else-if="node && subject?.task === 'move'"
          :tree="tree"
          :node="node"
          @moved="handleMoved(node.name, $event)"
        />
        <PageSharing
          v-else-if="node?.kind === 'page' && subject?.task === 'share'"
          :key="node.id"
          :tree="tree"
          :page="node"
          @saved="finish(pageTexts.sharing.done(node.name))"
          @public-access-chosen="openTreeDialog('publish', node.id)"
        />
        <PagePublication
          v-else-if="node?.kind === 'page' && subject?.task === 'publish'"
          :key="`${node.id}-publication`"
          :tree="tree"
          :page="node"
        />
        <FolderSharing
          v-else-if="workspace && node && subject?.task === 'share'"
          :key="node.id"
          :workspace="workspace"
          :folder="node"
          @left="closeDialog"
        />
        <TreeRestrictForm
          v-else-if="node && (subject?.task === 'restrict' || subject?.task === 'unrestrict')"
          :key="subject.task"
          :workspace-id="tree.workspaceId"
          :folder="node"
          :task="subject.task"
          @changed="finish(messages[subject.task].done(node.name))"
        />
        <TreeArchiveForm
          v-else-if="archiveTask"
          :key="archiveTask"
          :workspace-id="tree.workspaceId"
          :project="entry"
          :task="archiveTask"
          @changed="finish(messages[archiveTask].done(entry.name))"
        />
        <!-- The entry is gone before the request ends, and this form with it, so no event could arrive. -->
        <TreeTrashForm
          v-else-if="subject?.task === 'trash'"
          :key="entry.id"
          :tree="tree"
          :entry="entry"
          :finish="(name) => finish(messages.trash.done(name))"
        />
      </template>
    </DialogContent>
  </Dialog>
</template>
