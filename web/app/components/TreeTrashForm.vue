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
const { moveToTrash } = useTreeTrash();
const deadline = useTrashDeadline(props.tree.workspaceId, () => messages.value.trash);

const contents = computed(() => {
  if (props.entry.kind === "list") return undefined;
  const [, ...entries] = listBranch(props.tree, props.entry);
  const {
    nothingSeen,
    contents: describeContents,
    noSubpagesSeen,
    subpages,
  } = messages.value.trash;
  // Somebody who deletes a page has to know all that goes with it. What holds it takes everything along.
  if (props.entry.kind === "page") {
    return entries.length === 0 ? noSubpagesSeen : subpages(entries.length);
  }
  if (entries.length === 0) return nothingSeen;
  const count = (counted: TreeEntryKind) => entries.filter(({ kind }) => kind === counted).length;
  return describeContents(count("folder"), count("list"), count("page"));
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
