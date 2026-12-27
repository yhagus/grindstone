<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/** Confirms that `entry` goes to the Trash. Says what goes along and until when it can come back. */
const props = defineProps<{
  tree: WorkspaceTree;
  entry: ReachedEntry;
  /** Called with the name of the entry once it is in the Trash. */
  finish: (name: string) => void;
}>();

const messages = useMessages(treeMessages);
const { formatDate } = useDates();
const { moveToTrash } = useTreeTrash();
const { data: settings, error: settingsError } = useTrashSettings(props.tree.workspaceId);

const contents = computed(() => {
  if (props.entry.kind === "list") return undefined;
  const [, ...entries] = listBranch(props.tree, props.entry);
  if (entries.length === 0) return messages.value.trash.nothingSeen;
  const folderCount = entries.filter(({ kind }) => kind === "folder").length;
  return messages.value.trash.contents(folderCount, entries.length - folderCount);
});
const deadline = computed(() => {
  const { until, untilLoading, untilUnknown } = messages.value.trash;
  if (settings.value) return until(formatDate(findPurgeDate(settings.value.retentionDays)));
  return settingsError.value ? untilUnknown : untilLoading;
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const { name } = props.entry;
  const nextPath = await moveToTrash(props.entry);
  props.finish(name);
  if (nextPath) await navigateTo(nextPath);
});
const { problem } = useTreeErrors(error, () => messages.value.errors.gone);
</script>

<template>
  <form class="space-y-5" @submit.prevent="submit">
    <div class="space-y-2 text-sm">
      <p v-if="contents">{{ contents }}</p>
      <p>{{ deadline }}</p>
    </div>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      type="submit"
      variant="destructive"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.trash.submitting : messages.trash.submit }}
    </Button>
  </form>
</template>
