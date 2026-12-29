<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/**
 * Moves a folder, list or page without dragging. A page can go to many places, so those are searched. The
 * choices always follow the tree, so whatever is gone from it
 * can no longer be chosen.
 */
const props = defineProps<{ tree: WorkspaceTree; node: ReachedNode }>();
/** `destination` is absent when the user kept everything as it is. */
const emit = defineEmits<{ moved: [destination?: string] }>();

/** Positions other than directly before something, which is named by its ID. */
const KEEP = "keep";
const END = "end";

const messages = useMessages(treeMessages);
const { nameDestination } = useTreeNames();
const { moveTo } = useTreeMoves();

const destinations = computed(() => listDestinations(props.tree, props.node));
const destinationNames = computed<Record<string, string>>(() =>
  Object.fromEntries(
    destinations.value.map((entry) => [entry.id, nameDestination(props.tree, entry)]),
  ),
);
const chosenDestinationId = ref(props.node.containerId);
const destinationId = computed({
  get: () =>
    chosenDestinationId.value in destinationNames.value
      ? chosenDestinationId.value
      : props.node.containerId,
  set: (id) => {
    chosenDestinationId.value = id;
  },
});

const positionNames = computed<Record<string, string>>(() => {
  const { keep, before: beforeTexts, end } = messages.value.move;
  const { before, hasEnd } = listOpenPlaces(props.tree, props.node, destinationId.value);
  const isHere = destinationId.value === props.node.containerId;
  return {
    ...(isHere ? { [KEEP]: keep } : {}),
    ...Object.fromEntries(
      before.flatMap(({ id, kind, name }) =>
        kind === "project" ? [] : [[id, beforeTexts[kind](name)]],
      ),
    ),
    ...(hasEnd ? { [END]: end } : {}),
  };
});
const chosenPosition = ref(KEEP);
const position = computed({
  get: () => {
    if (chosenPosition.value in positionNames.value) return chosenPosition.value;
    return KEEP in positionNames.value ? KEEP : END;
  },
  set: (chosen) => {
    chosenPosition.value = chosen;
  },
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const destination = destinations.value.find(({ id }) => id === destinationId.value);
  if (!destination || position.value === KEEP) {
    emit("moved");
    return;
  }
  const beforeId = position.value === END ? undefined : position.value;
  const name = nameDestination(props.tree, destination);
  await moveTo(props.node, destination, beforeId);
  emit("moved", name);
});
const { destination: destinationError, problem } = useTreeErrors(
  error,
  () => messages.value.move.changedMeanwhile,
  () => true,
);
</script>

<template>
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <PagePlacePicker
      v-if="node.kind === 'page'"
      v-model="destinationId"
      :tree="tree"
      :label="messages.move.destination"
      :places="destinations"
      :error="destinationError"
    />
    <SelectField
      v-else
      v-model="destinationId"
      :name="messages.move.destination"
      :options="destinationNames"
      :error="destinationError"
    />
    <SelectField v-model="position" :name="messages.move.position" :options="positionNames" />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.move.submitting : messages.move.submit }}
    </Button>
  </form>
</template>
