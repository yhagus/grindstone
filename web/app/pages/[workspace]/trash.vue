<script setup lang="ts">
import type { components } from "~/generated/api";
import { trashMessages } from "~/messages/trash";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

/** How a deletion left the Trash. It is "gone" when something else took it out before the user could. */
interface TrashOutcome {
  kind: "restored" | "purged" | "gone";
  item: TrashedItem;
}

const messages = useMessages(trashMessages);
useHead({ title: () => messages.value.title });

const listTitleId = useId();
const list = useTemplateRef("list");
const notice = useTemplateRef("notice");
const { loadPage, restoreItem, purgeItem } = useTrashRequests(props.workspace.id);

const outcome = shallowRef<TrashOutcome>();
const { tree } = useWorkspaceTree();
/** The address of what was restored, as soon as the tree has it. The tree holds no work items. */
const restoredPath = computed(() => {
  if (outcome.value?.kind !== "restored") return undefined;
  const { key, resourceId } = outcome.value.item;
  if (key !== undefined) return toWorkItemPath(props.workspace.slug, key);
  const entry = tree.value?.find(resourceId);
  return entry && findEntryPath(props.workspace.slug, entry);
});

/** Waits for a change of `item`, loads the list again and says how it ended. */
async function settle(
  item: TrashedItem,
  kind: "restored" | "purged",
  change: Promise<void>,
  reload: () => Promise<void>,
): Promise<void> {
  outcome.value = undefined;
  let isGone = false;
  try {
    await change;
  } catch (failure) {
    if (!isRefusal(failure, "NOT_FOUND")) throw failure;
    isGone = true;
  }
  await reload();
  outcome.value = { kind: isGone ? "gone" : kind, item };
  // The button had the focus and is gone.
  await nextTick();
  notice.value?.focus();
}

/** Changes when something leaves the tree or returns to it, and the Trash with it. */
const treeContents = computed(
  () =>
    tree.value &&
    listEntries(tree.value)
      .map(({ id }) => id)
      .toSorted()
      .join(" "),
);
watch(treeContents, (_, previous) => {
  // The first tree says nothing new.
  if (previous !== undefined) void list.value?.checkAgain();
});
</script>

<template>
  <div class="space-y-10">
    <PageHeading :title="messages.title" :detail="messages.detail(workspace.name)" />
    <WorkspaceAccessNotice :workspace="workspace" />

    <section :aria-labelledby="listTitleId" class="space-y-4">
      <h2 :id="listTitleId" class="text-xl font-semibold">{{ messages.listTitle }}</h2>
      <p
        v-if="outcome"
        ref="notice"
        role="status"
        tabindex="-1"
        class="text-sm wrap-anywhere outline-none"
      >
        {{ messages.outcomes[outcome.kind](nameTrashedItem(outcome.item)) }}
        <NuxtLink
          v-if="restoredPath"
          :to="restoredPath"
          class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
        >
          {{ messages.outcomes.open(nameTrashedItem(outcome.item)) }}
        </NuxtLink>
      </p>
      <PagedList
        ref="list"
        v-slot="{ item, reload }"
        :name="`workspace:${workspace.id}:trash`"
        :load="loadPage"
        :empty="messages.empty"
        refresh-on-return
      >
        <TrashItem
          :item="item"
          :restore="(container) => settle(item, 'restored', restoreItem(item, container), reload)"
          :purge="() => settle(item, 'purged', purgeItem(item), reload)"
        />
      </PagedList>
    </section>

    <TrashRetention :workspace="workspace" @changed="list?.checkAgain()" />
    <PageVersionRetention :workspace="workspace" />
  </div>
</template>
