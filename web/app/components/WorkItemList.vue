<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/**
 * The work items that the user may view, the newest first, with a search that the address keeps: those of
 * a list, of a project or of the whole workspace.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place?: { projectId: string } | { listId: string };
}>();

const { $api } = useNuxtApp();
const route = useRoute();
const router = useRouter();
const messages = useMessages(workItemMessages);
const { tree } = useWorkspaceTree();
const { entries: types } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);

const names = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map(({ id, name }) => [id, name]));
});

const search = computed<string>({
  get: () => (typeof route.query.search === "string" ? route.query.search : ""),
  set: (text) => {
    void router.replace({ query: { ...route.query, search: text || undefined } });
  },
});
const listKey = `workspace:${props.workspace.id}:work-items:${Object.values(props.place ?? {}).join()}`;
const load = computed(() => {
  const filter = { ...props.place, query: search.value || undefined };
  return (page: number) => {
    const params = { path: { workspaceId: props.workspace.id }, query: { ...filter, page } };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-items", { params }));
  };
});

function findListName(listId: string): string | undefined {
  if (props.place && "listId" in props.place) return undefined;
  const list = tree.value?.find(listId);
  return list?.isPathOnly === false ? list.name : undefined;
}

const pages = useTemplateRef("pages");
defineExpose({
  /** Loads the list again from the start, where a new work item appears. */
  async showNewest(): Promise<void> {
    await pages.value?.showFirstPage();
  },
});
</script>

<template>
  <div class="space-y-5">
    <SearchForm
      v-model="search"
      :label="messages.list.search.label"
      :submit="messages.list.search.submit"
    />
    <PagedList
      ref="pages"
      :name="listKey"
      :load="load"
      :empty="search ? messages.list.noMatch : messages.list.empty"
      refresh-on-return
    >
      <template #summary="{ total }">
        <p v-if="total > 0" role="status" class="text-sm text-muted-foreground">
          {{ messages.list.total(total) }}
        </p>
      </template>
      <template #default="{ item }">
        <WorkItemRow
          :workspace-slug="workspace.slug"
          :item="item"
          :names="names"
          :list-name="findListName(item.listId)"
        />
      </template>
    </PagedList>
  </div>
</template>
