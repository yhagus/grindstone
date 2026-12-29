<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { pageTemplateMessages } from "~/messages/pageTemplates";

/** Saves the text of `page` as a template, in the places where the user manages those. */
const props = defineProps<{
  workspaceId: string;
  page: ReachedNode;
  places: readonly PageTemplatePlace[];
}>();
const emit = defineEmits<{ created: [name: string] }>();

const messages = useMessages(pageTemplateMessages);
const createTemplate = usePageTemplateCreation(props.workspaceId);

const content = shallowRef<PageTemplateContent>({
  name: props.page.name,
  description: "",
  pageId: props.page.id,
});
const chosenPlace = ref<PageTemplatePlace>("project");
/** The user can lose the right to one of them while the form is open. */
const place = computed({
  get: () =>
    props.places.includes(chosenPlace.value) ? chosenPlace.value : (props.places[0] ?? "project"),
  set: (chosen) => {
    chosenPlace.value = chosen;
  },
});
const options = computed(() =>
  keepFields(messages.value.save.places, (key) => props.places.includes(key)),
);
const texts = computed(() => messages.value[place.value].texts);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const projectId = place.value === "project" ? props.page.projectId : "";
  const { name } = await createTemplate(projectId, content.value);
  emit("created", name);
});
const { fields: errors, problem } = useCatalogErrors(error, {
  refusals: { changed: "PAGE_TEMPLATE_CHANGED" },
  readTexts: () => texts.value,
  explain(refusal) {
    if (rejectedFields(refusal).includes("pageId")) return messages.value.source.gone;
    return isRefusal(refusal, "AUTH_FORBIDDEN") ? messages.value.save.notPermitted : undefined;
  },
});
/** The API reports on the name too that there is no room for another template. */
const shownErrors = computed(() => {
  const isUsable = content.value.name.trim() !== "" && [...content.value.name].length <= 100;
  return errors.value.name && isUsable
    ? { ...errors.value, name: messages.value.save.full }
    : errors.value;
});

function change(edits: Partial<PageTemplateContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <CatalogFields :content="content" :texts="texts" :errors="shownErrors" @change="change" />
    <ChoiceGroup
      v-if="places.length > 1"
      v-model="place"
      :name="messages.save.place"
      :options="options"
    />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? texts.create.submitting : texts.create.submit }}
    </Button>
  </form>
</template>
