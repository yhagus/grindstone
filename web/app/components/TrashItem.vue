<script setup lang="ts">
import { trashMessages } from "~/messages/trash";
import { treeMessages } from "~/messages/tree";

/**
 * One deletion in the Trash. When it cannot return to its former place, the user chooses another one in the
 * same project. The row disappears with a successful change, so what follows is up to the page.
 */
const props = defineProps<{
  item: TrashedItem;
  /** Restores it to where it was, or into `container`. */
  restore: (container?: ReachedEntry) => Promise<void>;
  purge: () => Promise<void>;
}>();

const messages = useMessages(trashMessages);
const treeTexts = useMessages(treeMessages);
const { formatDateTime } = useDates();

const name = computed(() => nameTrashedItem(props.item));
const isWorkItem = computed(() => props.item.kind === "work_item");

const summary = useTemplateRef("summary");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, summary, (opened) => opened.focus());
/** Why it could not return to its former place. */
const refusal = shallowRef<unknown>();

const origin = computed(() => {
  const { kind, projectName } = props.item;
  if (kind === "project") return undefined;
  return projectName ? messages.value.in(projectName) : messages.value.inClosedProject;
});
const deletion = computed(() => {
  const { deletedAt, deletedBy } = props.item;
  const date = formatDateTime(deletedAt);
  return deletedBy
    ? messages.value.deleted(date, deletedBy.name)
    : messages.value.deletedByNobody(date);
});
const expiry = computed(() => {
  const { purgeAt } = props.item;
  const isOver = Date.parse(purgeAt) <= Date.now();
  return isOver ? messages.value.purgedSoon : messages.value.purgedOn(formatDateTime(purgeAt));
});

async function restoreToFormerPlace(): Promise<void> {
  try {
    await props.restore();
  } catch (failure) {
    const isAboutPlace =
      isRefusal(failure, "RESTORE_PARENT_UNAVAILABLE") ||
      isRefusal(failure, "AUTH_FORBIDDEN") ||
      isRefusal(failure, "PAGE_OWNER_EXCLUDED") ||
      // The user no longer reaches the former place.
      rejectedFields(failure).includes("parentId");
    // A project and a work item have no other place.
    if (props.item.kind === "project" || isWorkItem.value || !isAboutPlace) throw failure;
    refusal.value = failure;
    await open();
  }
}

function explainRestoration(error: unknown): string | undefined {
  if (!isWorkItem.value) return undefined;
  const { listUnavailable, workItemForbidden } = messages.value.restore;
  if (isRefusal(error, "RESTORE_PARENT_UNAVAILABLE")) return listUnavailable;
  return isRefusal(error, "AUTH_FORBIDDEN") ? workItemForbidden : undefined;
}
</script>

<template>
  <div ref="summary" tabindex="-1" class="flex items-start gap-3 outline-none">
    <component
      :is="findTreeIcon(item.kind, undefined)"
      aria-hidden="true"
      class="mt-0.5 size-5 shrink-0 text-muted-foreground"
    />
    <div class="min-w-0 space-y-1">
      <p class="font-medium wrap-anywhere">{{ name }}</p>
      <p class="text-sm wrap-anywhere text-muted-foreground">
        {{ treeTexts.kinds[item.kind] }}<template v-if="origin"> · {{ origin }}</template>
      </p>
      <p class="text-sm wrap-anywhere text-muted-foreground">{{ deletion }}</p>
      <p class="text-sm">{{ expiry }}</p>
      <p v-if="!item.canRestore" class="text-sm text-muted-foreground">
        {{ isWorkItem ? messages.notRestorableWorkItem : messages.notRestorable }}
      </p>
    </div>
  </div>

  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    tabindex="-1"
    :aria-label="messages.restore.title(name)"
    class="max-w-xl rounded-md border p-3 outline-none"
  >
    <TrashRestoreForm :item="item" :refusal="refusal" :restore="restore" @cancelled="close" />
  </div>
  <div v-else class="flex flex-wrap items-start gap-2">
    <RowAction
      v-if="item.canRestore"
      :label="messages.restore.submit"
      :subject="name"
      :run="restoreToFormerPlace"
      :explain="explainRestoration"
    />
    <RowAction
      v-if="item.canPurge"
      :label="messages.purge.submit"
      :subject="name"
      :question="messages.purge.question[item.kind](name)"
      :run="purge"
    />
  </div>
</template>
