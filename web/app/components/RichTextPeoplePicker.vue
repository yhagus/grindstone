<script setup lang="ts">
import { richTextMessages } from "~/messages/richText";

/** The people whom a text can mention. They are loaded once somebody looks for one, and on a page for each query. */
const props = defineProps<{ place: MentionPlace; query: string }>();
const emit = defineEmits<{ choose: [option: RichTextOption] }>();
const activeOptionId = defineModel<string>("activeOptionId");

/** To find anybody else, the user types more of the name. */
const MOST_OPTIONS = 50;

const messages = useMessages(richTextMessages);
const picker = useTemplateRef("picker");
const { workspaceId, pageId } = props.place;
const { people, isSearching, failure } = pageId
  ? useMentionablePeople(workspaceId, pageId, () => props.query, MOST_OPTIONS)
  : {
      ...useAssignablePeople(workspaceId, () => props.place.listId),
      isSearching: computed(() => false),
    };

/** Whether the user can no longer mention anybody on the page, or see it. */
const isPageRefused = computed(() => pageId !== undefined && isAccessRefused(failure.value));

const options = computed(() => {
  // On a page, the people can still be those for less of the name.
  const query = props.query.toLocaleLowerCase();
  return (isPageRefused.value ? [] : (people.value ?? []))
    .filter(({ name, email }) => `${name} ${email}`.toLocaleLowerCase().includes(query))
    .slice(0, MOST_OPTIONS)
    .map(({ id, name, email }): RichTextOption => ({ id, name, detail: email }));
});
const notice = computed(() => {
  const { loading, none, noneOnPage, accessLost, failed } = messages.value.people;
  if (isPageRefused.value) return accessLost;
  if (people.value && !isSearching.value) return pageId ? noneOnPage : none;
  return failure.value ? failed : loading;
});

defineExpose({ handleKey: (key: string) => picker.value?.handleKey(key) ?? false });
</script>

<template>
  <RichTextPicker
    ref="picker"
    v-model:active-option-id="activeOptionId"
    :title="messages.people.title"
    :options="options"
    :notice="notice"
    @choose="emit('choose', $event)"
  />
</template>
