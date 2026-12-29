<script setup lang="ts">
import { useDropZone } from "@vueuse/core";

import { attachmentMessages } from "~/messages/attachments";
import { workItemMessages } from "~/messages/workItems";

/** The files of the open work item, and those that the user is sending to it. */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const messages = useMessages(attachmentMessages);
const itemTexts = useMessages(workItemMessages);
const { formatDateTime } = useDates();
const { formatSize } = useFileSizes();
const frame = useTemplateRef("frame");
const uploadList = useTemplateRef("uploadList");

const attachments = useWorkItemAttachments(props.workspaceId, props.openItem, props.item.id);
const { files, failure, reload, canAdd, limits } = attachments;
// What the user may view can change without another revision, so each answer of the API counts.
watch(
  () => props.item,
  () => void reload(),
);

type Outcome =
  | { kind: "attached"; names: string[] }
  | { kind: "cancelled" | "started"; name: string };
const { outcome, problem, announce, runForButton } = useSectionOutcome<Outcome>(
  frame,
  explainDownload,
);
const notice = computed(() => {
  const current = outcome.value;
  if (!current) return "";
  const { outcome: texts, download } = messages.value;
  if (current.kind === "attached") return texts.attached(current.names.join(", "));
  return current.kind === "started"
    ? download.started(current.name)
    : texts.cancelled(current.name);
});

/** Several files can arrive shortly after each other, and each has to be read out. */
function handleAttached({ name }: RichTextName): void {
  const earlier = outcome.value?.kind === "attached" ? outcome.value.names : [];
  announce({ kind: "attached", names: [...earlier, name] });
}

const { uploads, remainingLimits, add, retry, cancel } = useAttachmentUploads(
  attachments,
  () => props.openItem.reload(),
  handleAttached,
);

function handleChoice(chosen: readonly File[]): void {
  announce(undefined);
  add(chosen);
}

const { isOverDropZone } = useDropZone(frame, {
  checkValidity: (items) =>
    limits.value !== undefined && [...items].every(({ kind }) => kind === "file"),
  onDrop: (dropped) => handleChoice(dropped ?? []),
});

async function handleCancel(upload: AttachmentUpload): Promise<void> {
  announce(undefined);
  const result = await cancel(upload);
  if (result === "cancelled") announce({ kind: "cancelled", name: upload.file.name });
}

// An upload can go, or change its buttons, while one of them has the focus.
watch(
  () => uploads.value.map(({ id, state }) => `${id} ${state.step}`).join(),
  async () => {
    if (!uploadList.value?.contains(document.activeElement)) return;
    await nextTick();
    if (document.activeElement === document.body) frame.value?.focus({ preventScroll: true });
  },
);

async function startDownloading({ id, name }: Attachment): Promise<Outcome> {
  try {
    await attachments.download(id);
    return { kind: "started", name };
  } catch (error) {
    // The user may no longer view the work item.
    if (isRefusal(error, "NOT_FOUND")) await props.openItem.reload();
    throw error;
  }
}

function handleDownload(file: Attachment): Promise<void> {
  return runForButton(
    () => startDownloading(file),
    () => Boolean(files.value?.some(({ id }) => id === file.id)),
  );
}

function explainDownload(error: unknown): string | undefined {
  if (isRefusal(error, "NOT_FOUND")) return messages.value.download.gone;
  return isRefusal(error, "SERVICE_UNAVAILABLE")
    ? messages.value.failed.storageUnavailable
    : undefined;
}
</script>

<template>
  <WorkItemSection :workspace-id="workspaceId" name="attachments" :title="messages.title">
    <div
      ref="frame"
      role="group"
      :aria-label="messages.title"
      tabindex="-1"
      class="space-y-4 text-sm outline-none"
    >
      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!files" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
      <p v-else-if="files.length === 0" class="text-muted-foreground">{{ messages.none }}</p>
      <ul v-else :aria-label="messages.title" class="divide-y border-y">
        <li
          v-for="file in files"
          :key="file.id"
          class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 py-2"
        >
          <div class="min-w-0 flex-1 basis-48 space-y-1">
            <p class="font-medium wrap-anywhere">{{ file.name }}</p>
            <p class="wrap-anywhere text-muted-foreground">
              {{ formatSize(file.sizeBytes) }}&nbsp;·
              {{
                messages.attachedBy(file.createdBy?.name ?? itemTexts.details.deletedUser)
              }}&nbsp;·
              <time :datetime="file.createdAt">{{ formatDateTime(file.createdAt) }}</time>
            </p>
          </div>
          <RowAction
            :label="messages.download.submit"
            :subject="file.name"
            :run="() => handleDownload(file)"
            :explain="explainDownload"
          />
        </li>
      </ul>

      <!-- They stay without the right to add files, so that no upload ends without a word. -->
      <ul
        v-if="uploads.length > 0"
        ref="uploadList"
        :aria-label="messages.upload.title"
        class="divide-y border-y"
      >
        <li v-for="upload in uploads" :key="upload.id">
          <WorkItemAttachmentUpload
            :upload="upload"
            @cancel="handleCancel(upload)"
            @retry="retry(upload)"
          />
        </li>
      </ul>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>

      <WorkItemAttachmentChoice
        v-if="remainingLimits"
        :limits="remainingLimits"
        :is-drop-target="isOverDropZone"
        @choose="handleChoice"
      />
      <p v-else-if="canAdd" class="text-muted-foreground">{{ messages.add.withoutStorage }}</p>
    </div>
  </WorkItemSection>
</template>
