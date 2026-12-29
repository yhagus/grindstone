<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";
import { getSchema } from "@tiptap/core";
import { refDebounced } from "@vueuse/core";

import { pageTextMessages } from "~/messages/pageText";
import { hasUnknownContent, listPageExtensions, PAGE_FIELD } from "~/utils/pageExtensions";
import { isKeptFromLoading, needsAction } from "~/utils/pageStatus";

/**
 * The text of a page, which several people can write at once. It is saved by itself. The connection decides
 * who may see and edit it, so the text goes away as soon as the user may not open the page any more.
 */
const props = defineProps<{ workspaceId: string; workspaceSlug: string; pageId: string }>();

const messages = useMessages(pageTextMessages);
const { state, document, status, participants, retry, startOver, finishSaving } = usePageText(
  props.workspaceId,
  props.pageId,
);
/** The files of the text. Its edits report themselves in `state`. */
const isUploading = collectUnsavedEdits();
const titleId = useId();
const title = useTemplateRef("title");
const editor = useTemplateRef("editor");
const obstacle = useTemplateRef<HTMLElement>("obstacle");
const copyResult = ref<"copied" | "notCopied">();

const canEdit = computed(() => state.value.access === "edit" && state.value.connection !== "ended");
const detail = computed(() => {
  if (status.value === "misunderstood" && !state.value.isLoaded) return messages.value.notOpened;
  return status.value in messages.value.details
    ? messages.value.details[status.value as keyof typeof messages.value.details]
    : undefined;
});

/** A short interruption must not move the text down under the cursor. */
const DETAIL_DELAY_MS = 3_000;
const lastingStatus = refDebounced(status, DETAIL_DELAY_MS);
const isKept = computed(() => isKeptFromLoading(status.value));
const isKeptForLong = refDebounced(isKept, DETAIL_DELAY_MS);
const hasObstacle = computed(() => isKept.value && isKeptForLong.value);

const schema = getSchema(listPageExtensions());
/** Whether a later version of the application wrote something that this one would delete for everybody. */
const isOutdated = ref(false);
watch(
  [document, () => state.value.isLoaded],
  ([{ doc }, isLoaded]) => {
    isOutdated.value = isLoaded && hasUnknownContent(doc.getXmlFragment(PAGE_FIELD), schema);
  },
  { immediate: true },
);

watch(status, () => {
  copyResult.value = undefined;
});

/** Whether the attempt that the user asked for is still going on. */
const isRetrying = ref(false);
function handleRetry(): void {
  retry();
  isRetrying.value = state.value.connection === "connecting";
}
watch(
  () => state.value.connection,
  (connection) => {
    if (connection !== "connecting") isRetrying.value = false;
  },
);
// The button for another attempt goes away with a success, and the focus with it.
watch(status, async () => {
  if (!obstacle.value?.contains(window.document.activeElement)) return;
  await nextTick();
  if (!obstacle.value) title.value?.focus();
});

const leaveDetail = computed(() => {
  const { leave, leaveFiles } = messages.value;
  if (!isUploading.value) return leave;
  return state.value.hasUnsavedEdits ? `${leave} ${leaveFiles}` : leaveFiles;
});

async function copyText(): Promise<void> {
  copyResult.value = undefined;
  try {
    if (!editor.value) return;
    await editor.value.copyText();
    copyResult.value = "copied";
  } catch {
    copyResult.value = "notCopied";
  }
}

/** The button that calls this goes away, so the focus goes to where the text begins. */
function handleStartOver(): void {
  startOver();
  title.value?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3">
    <h2 :id="titleId" ref="title" tabindex="-1" class="sr-only">{{ messages.title }}</h2>

    <div v-if="state.end === 'unavailable'" class="space-y-3">
      <p class="font-semibold">{{ messages.unavailable.title }}</p>
      <p class="text-sm text-muted-foreground">{{ messages.unavailable.detail }}</p>
      <Button variant="outline" class="touch-target" @click="handleStartOver">
        {{ messages.retry }}
      </Button>
    </div>

    <template v-else>
      <div class="flex min-h-6 flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <PageStatusLine :status="status" />
        <PageParticipants :participants="participants" />
      </div>

      <Alert v-if="needsAction(status)" variant="destructive">
        <TriangleAlert aria-hidden="true" />
        <AlertDescription>
          <p>{{ detail }}</p>
          <div class="mt-2 flex flex-wrap items-center gap-2">
            <Button
              v-if="state.isLoaded && !isOutdated"
              variant="outline"
              class="touch-target"
              @click="copyText"
            >
              {{ messages.copy }}
            </Button>
            <Button variant="outline" class="touch-target" @click="handleStartOver">
              {{ state.isLoaded || state.hasUnsavedEdits ? messages.startOver : messages.retry }}
            </Button>
            <p role="status" class="text-foreground">{{ copyResult && messages[copyResult] }}</p>
          </div>
        </AlertDescription>
      </Alert>
      <div v-else-if="hasObstacle" ref="obstacle" class="min-h-64 space-y-3">
        <p class="text-sm">{{ detail }}</p>
        <Button
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isRetrying"
          @click="handleRetry"
        >
          {{ isRetrying ? messages.retrying : messages.retry }}
        </Button>
      </div>
      <p
        v-else-if="state.isLoaded && detail && lastingStatus === status"
        class="text-sm text-muted-foreground"
      >
        {{ detail }}
      </p>

      <PageOutdatedNotice v-if="isOutdated" />
      <PageTextEditor
        v-else-if="state.isLoaded"
        ref="editor"
        :key="document.doc.guid"
        :document="document"
        :can-edit="canEdit"
        :is-saved="!state.hasUnsavedEdits"
        :finish-saving="finishSaving"
        :workspace-id="workspaceId"
        :workspace-slug="workspaceSlug"
        :page-id="pageId"
        @outdated="isOutdated = true"
      />
      <p
        v-else-if="!hasObstacle && !needsAction(status)"
        role="status"
        class="min-h-64 text-sm text-muted-foreground"
      >
        {{ messages.loading }}
      </p>
    </template>

    <LeaveConfirmation
      :is-edited="state.hasUnsavedEdits || isUploading"
      :detail="leaveDetail"
      :finish-saving="finishSaving"
    />
  </section>
</template>
