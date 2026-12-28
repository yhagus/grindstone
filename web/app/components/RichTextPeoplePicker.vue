<script setup lang="ts">
import { richTextMessages } from "~/messages/richText";

/** The people whom a text can mention. They are loaded once somebody looks for one. */
const props = defineProps<{ place: MentionPlace; query: string }>();
const emit = defineEmits<{ choose: [option: RichTextOption] }>();
const activeOptionId = defineModel<string>("activeOptionId");

/** To find anybody else, the user types more of the name. */
const MOST_OPTIONS = 50;

const messages = useMessages(richTextMessages);
const picker = useTemplateRef("picker");
const { people, failure } = useAssignablePeople(props.place.workspaceId, () => props.place.listId);

const options = computed(() => {
  const query = props.query.toLocaleLowerCase();
  return (people.value ?? [])
    .filter(({ name, email }) => `${name} ${email}`.toLocaleLowerCase().includes(query))
    .slice(0, MOST_OPTIONS)
    .map(({ id, name, email }): RichTextOption => ({ id, name, detail: email }));
});
const notice = computed(() => {
  const { loading, none, failed } = messages.value.people;
  if (people.value) return none;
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
