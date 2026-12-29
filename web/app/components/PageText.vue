<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";
import { getSchema } from "@tiptap/core";
import { refDebounced } from "@vueuse/core";

import { pageTextMessages } from "~/messages/pageText";
import { hasUnknownContent, listPageExtensions, PAGE_FIELD } from "~/utils/pageExtensions";
import { needsAction } from "~/utils/pageStatus";

/**
 * The text of a page, which several people can write at once. It is saved by itself. The connection decides
 * who may see and edit it, so the text goes away as soon as the user may not open the page any more.
 */
const props = defineProps<{ workspaceId: string; workspaceSlug: string; pageId: string }>();

const messages = useMessages(pageTextMessages);
const { state, document, status, participants, startOver, finishSaving } = usePageText(
  props.workspaceId,
  props.pageId,
);
const titleId = useId();
const title = useTemplateRef("title");
const editor = useTemplateRef("editor");
const copyResult = ref<"copied" | "notCopied">();

const canEdit = computed(() => state.value.access === "edit" && state.value.connection !== "ended");
const detail = computed(() =>
  status.value in messages.value.details
    ? messages.value.details[status.value as keyof typeof messages.value.details]
    : undefined,
);

/** A short interruption must not move the text down under the cursor. */
const DETAIL_DELAY_MS = 3_000;
const lastingStatus = refDebounced(status, DETAIL_DELAY_MS);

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

function reloadApplication(): void {
  window.location.reload();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-3">
    <h2 :id="titleId" ref="title" tabindex="-1" class="sr-only">{{ messages.title }}</h2>

    <div v-if="state.end === 'unavailable'" class="space-y-3">
      <p class="font-semibold">{{ messages.unavailable.title }}</p>
      <p class="text-sm text-muted-foreground">{{ messages.unavailable.detail }}</p>
      <Button variant="outline" class="touch-target" @click="handleStartOver">
        {{ messages.unavailable.retry }}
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
            <Button v-if="!isOutdated" variant="outline" class="touch-target" @click="copyText">
              {{ messages.copy }}
            </Button>
            <Button variant="outline" class="touch-target" @click="handleStartOver">
              {{ messages.startOver }}
            </Button>
            <p role="status" class="text-foreground">{{ copyResult && messages[copyResult] }}</p>
          </div>
        </AlertDescription>
      </Alert>
      <p v-else-if="detail && lastingStatus === status" class="text-sm text-muted-foreground">
        {{ detail }}
      </p>

      <Alert v-if="isOutdated" variant="warning">
        <TriangleAlert aria-hidden="true" />
        <AlertTitle>{{ messages.outdated.title }}</AlertTitle>
        <AlertDescription>
          <p>{{ messages.outdated.detail }}</p>
          <Button variant="outline" class="mt-2 touch-target" @click="reloadApplication">
            {{ messages.outdated.reload }}
          </Button>
        </AlertDescription>
      </Alert>
      <PageTextEditor
        v-else-if="state.isLoaded"
        ref="editor"
        :key="document.doc.guid"
        :document="document"
        :can-edit="canEdit"
        :is-saved="!state.hasUnsavedEdits"
        :workspace-id="workspaceId"
        :workspace-slug="workspaceSlug"
        :page-id="pageId"
        @outdated="isOutdated = true"
      />
      <p v-else role="status" class="min-h-64 text-sm text-muted-foreground">
        {{ messages.loading }}
      </p>
    </template>

    <LeaveConfirmation
      :is-edited="state.hasUnsavedEdits"
      :detail="messages.leave"
      :finish-saving="finishSaving"
    />
  </section>
</template>
