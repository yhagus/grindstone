<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Adds a schedule. The address can name the list to offer first, as in `?list=<list ID>`. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
}>();

const route = useRoute();
const messages = useMessages(recurringWorkItemMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
useHead({ title: () => messages.value.create.title });
announceBreadcrumbs(() => [{ label: messages.value.create.title, path: route.path }]);

const lists = computed(() => listSchedulableLists(props.tree));
const offeredListId = lists.value.find(({ id }) => id === route.query.list)?.id ?? "";
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.create.title" :detail="messages.create.detail(workspace.name)" />
    <p v-if="lists.length === 0 && !hasUnsavedEdits">{{ messages.noList }}</p>
    <RecurringWorkItemCreation
      v-else
      :workspace="workspace"
      :tree="tree"
      :list-id="offeredListId"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
