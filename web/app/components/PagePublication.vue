<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** Who can read the page without an account, and what the user can do about it. */
const props = defineProps<{ tree: WorkspaceTree; page: ReachedNode }>();

const messages = useMessages(publicationMessages);
const publication = usePagePublication(props.tree.workspaceId, props.page.id);

/** Why the user may not publish the page. `undefined` when they may. */
const obstacle = computed((): string | undefined => {
  const { tree, page } = props;
  const texts = messages.value.kinds.page.obstacles;
  if (findArchivedProject(tree, page)) return texts.archived;
  if (publication.state.value?.canPublish !== false) return undefined;

  const place = tree.ancestorsOf(page.id).findLast(({ kind }) => kind !== "page");
  if (!place?.permissions.includes("page.publish")) return texts.noPermission;
  if (page.isRestricted) return texts.notOwnerOfThis;
  const audiencePage = findAudiencePage(tree, tree.find(page.containerId));
  if (!audiencePage) return texts.noPermission;
  return audiencePage.isPathOnly ? texts.notOwnerOfClosed : texts.notOwner(audiencePage.name);
});
</script>

<template>
  <PublicationPanel
    :publication="publication"
    kind="page"
    :obstacles="obstacle ? [obstacle] : []"
  />
</template>
