<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Says what came of the last move, and reads it out. Keep it on the page also without an `outcome`. */
const props = defineProps<{ outcome?: MoveOutcome }>();

const messages = useMessages(workItemMoveMessages);
const { tree } = useWorkspaceTree();
const { namePlace } = useTreeNames();

const text = computed(() => {
  if (!props.outcome) return "";
  const { subItemCount } = props.outcome;
  const { subItems } = messages.value.done;
  const result = describeItems(props.outcome);
  return subItemCount > 0 ? `${result} ${subItems(subItemCount)}` : result;
});

function describeItems({ listId, single, itemCount }: MoveOutcome): string {
  const { one, renamed, hidden, many, unnamedList } = messages.value.done;
  const list = tree.value?.find(listId);
  const place = tree.value && list ? namePlace(tree.value, list) : unnamedList;
  if (!single) return many(itemCount, place);
  const { formerKey, key } = single;
  if (key === undefined) return hidden(formerKey);
  return key === formerKey ? one(key, place) : renamed(formerKey, key, place);
}
</script>

<template>
  <p role="status" class="text-sm wrap-anywhere" :class="{ 'sr-only': !text }">{{ text }}</p>
</template>
