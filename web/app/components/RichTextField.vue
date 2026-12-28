<script setup lang="ts">
import { richTextMessages } from "~/messages/richText";

/**
 * A form field for a description or a comment, whose model is restricted Markdown. The editor is loaded once
 * the field is on the page. Without `mentionPlace` or `files`, the text cannot refer to people or files.
 */
const props = defineProps<{
  label: string;
  /** What leads the focus here, as `name` does for other fields. */
  name: string;
  surface: RichTextSurface;
  /** The most characters that the API takes. */
  mostCharacters: number;
  error?: string;
  isLabelHidden?: boolean;
  isDisabled?: boolean;
  /** The names of the people and files in the text, as far as the user may see them. */
  mentions?: readonly RichTextName[];
  attachments?: readonly RichTextName[];
  mentionPlace?: MentionPlace;
  /** The files of the work item, which the text can refer to. */
  files?: readonly RichTextName[];
  openAttachment?: (attachmentId: string) => void;
  /** Whether the text gets the focus once the editor is there, unless the user went elsewhere meanwhile. */
  startsFocused?: boolean;
}>();
const model = defineModel<string>({ required: true });

/** The part of the limit from which on the user hears about it. */
const NEARLY_FULL = 0.9;

const messages = useMessages(richTextMessages);
const { locale } = useLocale();
const id = useId();
const labelId = `${id}-label`;
const noteId = `${id}-note`;
const field = useTemplateRef("field");
const editor = useTemplateRef("editor");
const isReady = ref(false);
const focusedAtStart = document.activeElement;
/** Whether somebody asked for the focus before the editor was there. */
let isFocusWanted = false;

const used = computed(() => countCharacters(model.value));
const isTooLong = computed(() => used.value > props.mostCharacters);
const problem = computed(() => (isTooLong.value ? describeLength() : props.error));
const note = computed(() => {
  if (problem.value) return problem.value;
  return used.value > props.mostCharacters * NEARLY_FULL ? describeLength() : undefined;
});
const announcedNote = useSettledText(() => note.value);

function describeLength(): string {
  const counts = [used.value, props.mostCharacters] as const;
  const [current, most] = counts.map((count) => count.toLocaleString(locale.value));
  const { count, tooLong } = messages.value;
  return (isTooLong.value ? tooLong : count)(current ?? "", most ?? "");
}

const attributes = computed((): Record<string, string> => ({
  name: props.name,
  "aria-labelledby": labelId,
  "aria-invalid": String(Boolean(problem.value)),
  ...(note.value ? { "aria-describedby": noteId } : {}),
}));

function focusEditor(): void {
  isFocusWanted = !isReady.value;
  field.value?.querySelector<HTMLElement>("[role=textbox]")?.focus();
}

async function handleReady(): Promise<void> {
  isReady.value = true;
  await nextTick();
  const { activeElement } = document;
  const isUndisturbed = activeElement === document.body || activeElement === focusedAtStart;
  if (isFocusWanted || (props.startsFocused && isUndisturbed)) focusEditor();
}

defineExpose({
  focus: focusEditor,
  /** Refers to a file of the work item, where the cursor is. */
  insertAttachment: (file: RichTextName): void => editor.value?.insertAttachment(file),
});
</script>

<template>
  <div ref="field" class="space-y-2">
    <!-- A label cannot be for an element that is no form control, so it leads there itself. -->
    <Label :id="labelId" as="span" :class="{ 'sr-only': isLabelHidden }" @click="focusEditor">
      {{ label }}
    </Label>
    <p
      v-if="!isReady"
      role="status"
      class="min-h-24 rounded-md border border-input p-2 text-sm text-muted-foreground"
    >
      {{ messages.loading }}
    </p>
    <LazyRichTextEditor
      ref="editor"
      v-model="model"
      :surface="surface"
      :attributes="attributes"
      :is-disabled="isDisabled"
      :mentions="mentions"
      :attachments="attachments"
      :mention-place="mentionPlace"
      :files="files"
      :open-attachment="openAttachment"
      @ready="handleReady"
    />
    <p
      v-if="note"
      :id="noteId"
      class="text-sm"
      :class="problem ? 'text-destructive' : 'text-muted-foreground'"
    >
      {{ note }}
    </p>
    <p role="status" class="sr-only">{{ announcedNote }}</p>
  </div>
</template>
