<script setup lang="ts">
import { pageMessages } from "~/messages/pages";

/**
 * Who can open the page, for those who may share it. It follows the tree, so it gives way at once when the
 * user loses that right.
 */
const props = defineProps<{ tree: WorkspaceTree; page: ReachedNode }>();
const emit = defineEmits<{ saved: [] }>();

const { $api } = useNuxtApp();
const messages = useMessages(pageMessages);
const canShare = computed(() => canSharePage(props.tree, props.page));

const { workspaceId } = props.tree;
const pageId = props.page.id;
const {
  answer: sharing,
  failure: sharingFailure,
  reload,
} = useSharedAnswer(`workspace:${workspaceId}:page:${pageId}:sharing`, () => {
  const params = { path: { workspaceId, pageId } };
  return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}/sharing", { params }));
});
const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(workspaceId);

const failure = computed(() =>
  sharing.value && members.value ? undefined : (sharingFailure.value ?? membersError.value?.cause),
);

async function retry(): Promise<void> {
  await Promise.all([reload(), refreshMembers()]);
}

watch(
  () => props.page.updatedAt,
  () => {
    if (canShare.value) void reload();
  },
);
</script>

<template>
  <p v-if="!canShare" role="alert" class="text-sm">{{ messages.sharing.notPermitted }}</p>
  <LoadFailure v-else-if="failure" :error="failure" @retry="retry" />
  <p v-else-if="!sharing || !members" role="status" class="text-sm text-muted-foreground">
    {{ messages.sharing.loading }}
  </p>
  <PageSharingForm
    v-else
    :tree="tree"
    :page="page"
    :sharing="sharing"
    :members="members"
    :reload="reload"
    @saved="emit('saved')"
  />
</template>
