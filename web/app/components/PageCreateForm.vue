<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { pageMessages } from "~/messages/pages";
import { treeMessages } from "~/messages/tree";

/** Adds a page of the user. It goes into `container` unless they choose another place. */
const props = defineProps<{ tree: WorkspaceTree; container: ReachedEntry }>();
const emit = defineEmits<{ created: [page: components["schemas"]["v1PageView"]] }>();

const messages = useMessages(pageMessages);
const treeTexts = useMessages(treeMessages);
const { createPage } = useTreeRequests(props.tree.workspaceId);

const name = ref("");
const visibility = ref<NewPage["visibility"]>("inherited");
const places = computed(() => listPagePlaces(props.tree));
const chosenPlaceId = ref(props.container.id);
/** Empty when the chosen place is gone, so that the page goes nowhere that the user did not see. */
const placeId = computed({
  get: () => (places.value.some(({ id }) => id === chosenPlaceId.value) ? chosenPlaceId.value : ""),
  set: (id) => {
    chosenPlaceId.value = id;
  },
});
const isPlaceMissing = ref(false);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const place = places.value.find(({ id }) => id === placeId.value);
  isPlaceMissing.value = !place;
  if (!place) return;
  const page = { title: name.value, visibility: visibility.value };
  emit("created", await createPage(place, page));
});
const {
  name: nameError,
  destination: refusedPlace,
  problem,
} = useTreeErrors(error, () => treeTexts.value.errors.containerGone);
const placeError = computed(() => {
  if (refusedPlace.value) return treeTexts.value.errors.containerGone;
  return isPlaceMissing.value && !placeId.value ? messages.value.place.missing : undefined;
});
</script>

<template>
  <!-- The API validates the name, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TextField
      v-model="name"
      :label="treeTexts.name"
      name="name"
      autocomplete="off"
      :error="nameError"
    />
    <PagePlacePicker
      v-model="placeId"
      :tree="tree"
      :label="messages.place.title"
      :places="places"
      :error="placeError"
    />
    <ChoiceGroup
      v-model="visibility"
      :name="messages.sharing.visibility"
      :options="messages.create.audiences"
    />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? treeTexts.create.submitting : treeTexts.create.submit }}
    </Button>
  </form>
</template>
