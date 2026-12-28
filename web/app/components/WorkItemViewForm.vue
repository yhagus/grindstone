<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";

/** Asks for the name of a new view, of a copy or of the open one. What was entered stays after a refusal. */
const props = defineProps<{ view: OpenView; task: "create" | "rename" | "duplicate" }>();
const emit = defineEmits<{ done: [] }>();

const messages = useMessages(workItemViewMessages);
const { describeNameError, describeViewError } = useViewErrors();
const { open } = props.view;

const name = ref(startName());
const visibility = ref<ViewVisibility>("personal");
/** The name that the API saw last, which its answer is about. */
const sentName = ref("");

function startName(): string {
  if (props.task === "create" || !open.value) return "";
  if (props.task === "rename") return open.value.name;
  return [...messages.value.duplicate.copyOf(open.value.name)].slice(0, LONGEST_VIEW_NAME).join("");
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  sentName.value = name.value.trim();
  if (props.task === "create") await props.view.saveAs(sentName.value, visibility.value);
  else if (props.task === "rename") await props.view.rename(sentName.value);
  else await props.view.duplicate(sentName.value);
  emit("done");
});

const texts = computed(() => messages.value[props.task]);
const nameError = computed(() => describeNameError(error.value, sentName.value));
const problem = computed(() => {
  if (!error.value || nameError.value) return undefined;
  const { refusals } = messages.value;
  const isRenamed =
    props.task === "rename" && isRefusal(error.value, "SAVED_VIEW_CHANGED") && open.value;
  const now = isRenamed ? refusals.storedName(isRenamed.name) : undefined;
  return [describeViewError(error.value), now].filter(Boolean).join(" ");
});
</script>

<template>
  <!-- The API validates the name, so the browser's own messages are turned off. -->
  <form class="space-y-4" novalidate @submit.prevent="submit">
    <p v-if="problem" role="alert" class="text-sm wrap-anywhere text-destructive">{{ problem }}</p>
    <TextField
      v-model="name"
      :label="messages.name"
      name="view-name"
      autocomplete="off"
      :error="nameError"
    />
    <ChoiceGroup
      v-if="task === 'create' && view.canShare"
      v-model="visibility"
      :name="messages.visibility.label"
      :options="{
        personal: messages.visibility.personal,
        shared: messages.visibility.shared,
      }"
      :hint="messages.sharedHint"
    />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? texts.submitting : texts.submit }}
    </Button>
  </form>
</template>
