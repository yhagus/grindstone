<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Says what a move to the list `destination` means for keys, sub-items and parents, before it happens. */
const props = defineProps<{ items: readonly WorkItem[]; destination: ReachedNode }>();

const messages = useMessages(workItemMoveMessages);
const { tree } = useWorkspaceTree();
const { nameEntry } = useTreeNames();

const effects = computed((): string[] => {
  const texts = messages.value.effects;
  const { projectId } = props.destination;
  const leaving = props.items.filter((item) => item.projectId !== projectId);
  const [first] = leaving;
  if (!first) return [texts.sameProject];

  const entry = tree.value?.find(projectId);
  const project = entry ? nameEntry(entry) : "";
  const isSingle = props.items.length === 1;
  return [
    isSingle ? texts.newKey(first.key, project) : texts.newKeys(leaving.length, project),
    texts.subItems,
    ...(isSingle ? describeParent(first) : describeParents(leaving)),
  ];
});

function describeParent(item: WorkItem): string[] {
  if (!item.parent) return [];
  const parent = nameParent(item);
  const { leavesParent, leavesHiddenParent } = messages.value.effects;
  return [parent ? leavesParent(parent) : leavesHiddenParent];
}

function describeParents(leaving: readonly WorkItem[]): string[] {
  return leaving.some(({ parent }) => parent) ? [messages.value.effects.leaveParents] : [];
}
</script>

<template>
  <section class="space-y-1 text-sm">
    <h3 class="font-semibold">{{ messages.effects.title }}</h3>
    <ul class="list-disc space-y-1 pl-5 wrap-anywhere">
      <li v-for="effect in effects" :key="effect">{{ effect }}</li>
    </ul>
  </section>
</template>
