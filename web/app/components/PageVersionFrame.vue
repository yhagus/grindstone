<script setup lang="ts">
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

/**
 * The frame of every page about the versions of a page. It gives way as soon as the user may not view that page
 * any more. `path` continues the address of the list, for the pages below it.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  label: string;
  path?: string;
}>();
defineSlots<{
  default(props: {
    page: ReachedNode;
    /** Whether to offer what needs the right to edit the page, or to delete it. Not in an archived project. */
    canEdit: boolean;
    canDelete: boolean;
    versionsPath: string;
  }): unknown;
}>();

const route = useRoute();
const messages = useMessages(pageVersionMessages);
/** Another page starts this one afresh. */
const pageId = String(route.params.page).toLowerCase();
const pagePath = computed(() => toNodePath(props.workspace.slug, "page", pageId));
const versionsPath = computed(() => toVersionsPath(props.workspace.slug, pageId));

useLiveWorkspace(props.workspace.id);
</script>

<template>
  <TreeNodePage
    v-slot="{ tree, node }"
    kind="page"
    :node-id="pageId"
    :workspace-slug="workspace.slug"
    :subpage="{ label, path: `/versions${path ?? ''}` }"
  >
    <div class="space-y-6">
      <p>
        <NuxtLink
          :to="path ? versionsPath : pagePath"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ path ? messages.all : messages.backToPage }}
        </NuxtLink>
      </p>
      <slot
        :page="node"
        :can-edit="isPermitted(tree, node, 'page.edit')"
        :can-delete="isPermitted(tree, node, 'page.delete')"
        :versions-path="versionsPath"
      />
    </div>
  </TreeNodePage>
</template>
