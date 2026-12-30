<script setup lang="ts">
import { useDropZone } from "@vueuse/core";

import { publicFormMessages } from "~/messages/publicForms";

/** The files for a request through a published form. The user chooses them before anything is sent. */
const props = defineProps<{
  form: PublicIntakeForm;
  files: readonly PublicIntakeFile[];
  /** Whether nothing can be changed now, because the request is on its way or nobody knows what became of it. */
  isLocked: boolean;
  /** Checks files and keeps them. Returns the names of those for which there is no place. */
  add: (chosen: readonly File[]) => string[];
}>();
const emit = defineEmits<{ remove: [file: PublicIntakeFile]; retry: [file: PublicIntakeFile] }>();

const messages = useMessages(publicFormMessages);
const frame = useTemplateRef("frame");
const titleId = useId();
const limits = computed(() => props.form.fileLimits);

const hint = computed(() => {
  const { optional, required, withoutStorage, unusable } = messages.value.files;
  const isRequired = props.form.attachments === "required";
  if (!limits.value) return isRequired ? unusable : withoutStorage;
  return (isRequired ? required : optional)(limits.value.maxFiles);
});

/** The names of the files that were too many. */
const withoutPlace = ref<readonly string[]>([]);
function handleChoice(chosen: readonly File[]): void {
  if (!props.isLocked) withoutPlace.value = props.add(chosen);
}

const { isOverDropZone } = useDropZone(frame, {
  checkValidity: (items) =>
    limits.value !== undefined &&
    !props.isLocked &&
    [...items].every(({ kind }) => kind === "file"),
  onDrop: (dropped) => handleChoice(dropped ?? []),
});

async function handleRemove(file: PublicIntakeFile): Promise<void> {
  withoutPlace.value = [];
  emit("remove", file);
  // The button is gone.
  await nextTick();
  frame.value?.focus({ preventScroll: true });
}

/** What members read about these would speak of the workspace. */
function explain(error: unknown): string | undefined {
  const { noRoom, limit, rateLimited } = messages.value.files;
  if (isRefusal(error, "ATTACHMENT_QUOTA_EXCEEDED")) return noRoom;
  if (isRefusal(error, "ATTACHMENT_LIMIT")) return limit;
  return isRefusal(error, "RATE_LIMITED") ? rateLimited : undefined;
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    tabindex="-1"
    :aria-labelledby="titleId"
    class="space-y-3 text-sm outline-none"
  >
    <h2 :id="titleId" class="font-medium">{{ messages.files.title }}</h2>
    <p>{{ hint }}</p>
    <ul v-if="files.length > 0" :aria-labelledby="titleId" class="divide-y border-y">
      <li v-for="file in files" :key="file.id">
        <div v-if="file.isAttached" class="space-y-1 py-2">
          <p class="font-medium wrap-anywhere">{{ file.file.name }}</p>
          <p class="text-muted-foreground">{{ messages.files.attached }}</p>
        </div>
        <WorkItemAttachmentUpload
          v-else
          :upload="file"
          :waiting-text="isLocked ? undefined : messages.files.waiting"
          :cancel-label="messages.files.remove"
          :is-fixed="isLocked"
          :explain="explain"
          @cancel="handleRemove(file)"
          @retry="emit('retry', file)"
        />
      </li>
    </ul>
    <p v-if="withoutPlace.length > 0" role="alert" class="wrap-anywhere text-destructive">
      {{ messages.files.noPlace(limits?.maxFiles ?? 0, withoutPlace.join(", ")) }}
    </p>
    <WorkItemAttachmentChoice
      v-if="limits && !isLocked"
      :limits="limits"
      :is-drop-target="isOverDropZone"
      @choose="handleChoice"
    />
  </div>
</template>
