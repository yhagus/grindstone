<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { projectMessages } from "~/messages/projects";
import { treeMessages } from "~/messages/tree";

/**
 * The page of the folder, list or page `nodeId`: its name, the breadcrumbs, what the user can do with it, and in
 * the slot what it holds. It gives way at once when the tree no longer contains it. `subpage` names a
 * further page about it, whose address continues with `path`.
 */
const props = defineProps<{
  workspaceSlug: string;
  kind: NodeKind;
  nodeId: string;
  subpage?: { label: string; path: string };
}>();
defineSlots<{
  default(props: { tree: WorkspaceTree; node: ReachedNode }): unknown;
  /** Stands beside what the node is, above its name. */
  badge?(props: { node: ReachedNode }): unknown;
  /** More buttons behind those that the tree offers too. */
  actions?(props: { node: ReachedNode }): unknown;
}>();

const messages = useMessages(treeMessages);
const projects = useMessages(projectMessages);
const { tree, isLoading, failure, reload } = useWorkspaceTree();
const { nameEntry } = useTreeNames();

const node = computed(() => {
  const found = tree.value?.find(props.nodeId.toLowerCase());
  return found?.kind === props.kind && isReachedNode(found) ? found : undefined;
});
const archivedProject = computed(() =>
  tree.value && node.value ? findArchivedProject(tree.value, node.value) : undefined,
);
/** Somebody may have added it since the tree was loaded, so an answer on its way still counts. */
const isUnavailable = computed(() => tree.value !== undefined && !node.value && !isLoading.value);

useHead({
  title: () => {
    if (isUnavailable.value) return messages.value.unavailable[props.kind];
    if (!node.value) return undefined;
    return props.subpage ? `${props.subpage.label}: ${node.value.name}` : node.value.name;
  },
});

announceBreadcrumbs(() => {
  if (!tree.value || !node.value) return [];
  const { id, kind } = node.value;
  const way = [...tree.value.ancestorsOf(id), node.value];
  const further = props.subpage
    ? [
        {
          label: props.subpage.label,
          path: `${toNodePath(props.workspaceSlug, kind, id)}${props.subpage.path}`,
        },
      ]
    : [];
  return [
    { label: projects.value.list.title, path: `/${props.workspaceSlug}/projects` },
    ...way.map((entry) => ({
      label: nameEntry(entry),
      path: findEntryPath(props.workspaceSlug, entry),
      icon: findEntryIcon(entry),
    })),
    ...further,
  ];
});
</script>

<template>
  <div v-if="tree && node" class="space-y-8">
    <ArchivedNotice
      v-if="archivedProject?.archivedAt"
      :project-id="archivedProject.id"
      :archived-at="archivedProject.archivedAt"
    />
    <div class="space-y-4">
      <div class="space-y-1">
        <div class="flex flex-wrap items-center gap-x-3">
          <p class="text-sm text-muted-foreground">{{ messages.kinds[kind] }}</p>
          <slot name="badge" :node="node" />
        </div>
        <h1 class="flex items-start gap-3 text-3xl font-semibold tracking-tight">
          <component
            :is="findEntryIcon(node)"
            aria-hidden="true"
            class="mt-1 size-7 shrink-0 text-muted-foreground"
          />
          <span class="min-w-0 wrap-anywhere">{{ node.name }}</span>
          <RestrictedMark :entry="node" class="mt-2 size-5" />
        </h1>
      </div>
      <div class="flex flex-wrap items-start gap-2 empty:hidden">
        <TreeActions :entry="node" />
        <slot name="actions" :node="node" />
      </div>
    </div>
    <slot :tree="tree" :node="node" />
  </div>

  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.unavailable[kind] }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.unavailable.detail }}</p>
    <NuxtLink
      :to="`/${workspaceSlug}/projects`"
      :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })"
    >
      {{ messages.unavailable.backToProjects }}
    </NuxtLink>
  </div>

  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.loading }}</p>
</template>
