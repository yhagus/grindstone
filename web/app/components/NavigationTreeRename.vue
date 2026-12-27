<script setup lang="ts">
import { treeMessages } from "~/messages/tree";

/**
 * Edits the name of a project, folder or list on its line of the tree. Enter saves. Escape and a name that
 * is still the same end it without a request. After a failure the text stays.
 */
const props = defineProps<{ workspaceId: string; entry: ReachedEntry }>();
/** `name` is absent when nothing changed. */
const emit = defineEmits<{ done: [name?: string] }>();

const messages = useMessages(treeMessages);
const { reportProblem } = useTreeNotice();
const originalName = props.entry.name;

const {
  name,
  isSubmitting,
  nameError,
  problem,
  submit: save,
} = useTreeRename(props.workspaceId, () => props.entry, {
  onRenamed: (renamed) => emit("done", renamed),
  // This field is gone together with its line.
  onGone: (error) =>
    reportProblem({ kind: "not-renamed", name: originalName, error }, props.workspaceId),
});
const explanation = computed(() => nameError.value ?? problem.value);

const errorId = useId();
const form = useTemplateRef("form");

function isUnchanged(): boolean {
  return name.value.trim() === props.entry.name;
}

async function handleSubmit(event: Event): Promise<void> {
  if (isUnchanged()) emit("done");
  else await save(event);
}

function handleEscape(event: KeyboardEvent): void {
  // Only the field closes, not the drawer around it. An input method uses the key for itself.
  if (isComposing(event)) return;
  event.preventDefault();
  event.stopPropagation();
  emit("done");
}

/** Going elsewhere drops nothing that the user typed. The field stays then. */
function handleBlur({ target }: FocusEvent): void {
  // The field keeps the focus of the page while another window is in front.
  if (target === document.activeElement || isSubmitting.value) return;
  if (isUnchanged()) emit("done");
}

onMounted(() => {
  const field = form.value?.querySelector("input");
  field?.focus();
  field?.select();
});
</script>

<template>
  <!-- The API validates the name, so the browser's own messages are turned off. -->
  <form
    ref="form"
    class="min-w-0 flex-1 space-y-1 py-0.5"
    novalidate
    @submit.prevent="handleSubmit"
  >
    <Input
      v-model="name"
      name="name"
      autocomplete="off"
      class="h-7 px-1.5"
      :aria-label="messages.rename.title(entry.name)"
      :aria-invalid="explanation ? true : undefined"
      :aria-describedby="explanation ? errorId : undefined"
      :aria-busy="isSubmitting"
      @keydown.esc="handleEscape"
      @blur="handleBlur"
    />
    <p v-if="explanation" :id="errorId" role="alert" class="text-xs wrap-anywhere text-destructive">
      {{ explanation }}
    </p>
  </form>
</template>
