<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { workItemMessages } from "~/messages/workItems";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(workItemMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();

const openItem = useOpenWorkItem(props.workspace.id, () => String(route.params.key));
const { item, isUnavailable, finishSaving } = openItem;
loadWorkItemDisplay(props.workspace.id);
useLiveWorkspace(props.workspace.id);

useHead({
  title: () => {
    if (isUnavailable.value) return messages.value.details.unavailable.title;
    return item.value && `${item.value.key}: ${item.value.title}`;
  },
});
announceBreadcrumbs(() =>
  item.value
    ? [{ label: item.value.key, path: toWorkItemPath(props.workspace.slug, item.value.key) }]
    : [],
);

function isSameItem(address: unknown): boolean {
  return item.value !== undefined && String(address).toUpperCase() === item.value.key;
}

/** Puts the current key in place of a former one or another spelling. The rest of the link stays. */
async function showCurrentAddress(currentKey: string): Promise<void> {
  const { name, params, query, hash } = router.currentRoute.value;
  // The user may have left for a page outside any work item.
  if (!params.key || params.key === currentKey) return;
  await router.replace({ name, params: { ...params, key: currentKey }, query, hash });
}

watch(
  [() => item.value?.key, () => route.params.key],
  ([currentKey]) => {
    if (currentKey) void showCurrentAddress(currentKey);
  },
  { immediate: true },
);
</script>

<template>
  <div>
    <WorkItemDetails :workspace="workspace" :open-item="openItem" />
    <LeaveConfirmation
      :is-edited="hasUnsavedEdits"
      :detail="common.leave.unsaved"
      :is-still-shown="(to, from) => isSamePlace(to, from) || isSameItem(to.params.key)"
      :finish-saving="finishSaving"
    />
  </div>
</template>
