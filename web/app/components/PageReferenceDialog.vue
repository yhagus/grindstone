<script setup lang="ts">
import { pageContentMessages } from "~/messages/pageContent";
import { pageMessages } from "~/messages/pages";

/** Finds a page or work item to link to in the text of a page. Everything on offer is what the user may view. */
const props = defineProps<{ workspaceId: string; kind: "page" | "workItem" | undefined }>();
const emit = defineEmits<{
  choose: [reference: Omit<PageReference, "available">];
  close: [];
  /** The dialog is gone, so the focus can go back to the text. */
  closed: [];
}>();

const messages = useMessages(pageContentMessages);
const pageTexts = useMessages(pageMessages);
const { tree } = useWorkspaceTree();

/** While the dialog closes, it keeps saying what it was about. */
const shownKind = ref<"page" | "workItem">("page");
watch(
  () => props.kind,
  (kind) => {
    if (kind) shownKind.value = kind;
  },
  { immediate: true },
);
const texts = computed(() => messages.value.references[shownKind.value]);
const pages = computed(() => (tree.value ? listOpenPages(tree.value) : []));

function choosePage(pageId: string): void {
  const page = tree.value?.find(pageId);
  if (page && !page.isPathOnly) emit("choose", { kind: "page", id: page.id, name: page.name });
}

function chooseWorkItem({ id, key, title }: WorkItem): void {
  emit("choose", { kind: "work_item", id, key, name: title });
}

function handleCloseFocus(event: Event): void {
  event.preventDefault();
  emit("closed");
}
</script>

<template>
  <Dialog :open="kind !== undefined" @update:open="emit('close')">
    <DialogContent @close-auto-focus="handleCloseFocus">
      <div class="space-y-2">
        <DialogTitle>{{ texts.title }}</DialogTitle>
        <DialogDescription>{{ texts.detail }}</DialogDescription>
      </div>
      <WorkItemPicker
        v-if="shownKind === 'workItem'"
        :model-value="[]"
        :workspace-id="workspaceId"
        :label="texts.label"
        :most="1"
        @chosen="chooseWorkItem"
      />
      <PagePlacePicker
        v-else-if="tree"
        model-value=""
        :tree="tree"
        :label="texts.label"
        :places="pages"
        :texts="pageTexts.choice"
        @update:model-value="choosePage"
      />
    </DialogContent>
  </Dialog>
</template>
