<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { pageVersionMessages } from "~/messages/pageVersions";

/** Shows what was on the page in one version. It belongs to that version, so give it the ID of that as `key`. */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  pageId: string;
  versionId: string;
  versionsPath: string;
  canEdit: boolean;
}>();

const messages = useMessages(pageVersionMessages);
const { nameVersion } = usePageVersionTexts();
const { read } = usePageVersions(props.workspaceId, props.pageId);
const titleId = useId();
const files = usePageAttachments(props.workspaceId, props.pageId, () => false);

const { answer, failure, reload } = useSharedAnswer(
  `workspace:${props.workspaceId}:page:${props.pageId}:version:${props.versionId}`,
  () => read(props.versionId),
);
</script>

<template>
  <PageVersionGone v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!answer" role="status" class="text-muted-foreground">
    {{ messages.reading.loading }}
  </p>
  <section v-else :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-2">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <h2 :id="titleId" class="min-w-0 text-xl font-semibold wrap-anywhere">
          {{ nameVersion(answer.version) }}
        </h2>
        <PageVersionKind :kind="answer.version.kind" />
      </div>
      <PageVersionFacts :version="answer.version" />
    </div>
    <NuxtLink
      :to="toComparisonPath(versionsPath, { from: versionId })"
      :class="buttonVariants({ variant: 'outline', class: 'touch-target' })"
    >
      {{ messages.choice[canEdit ? "withNowToRestore" : "withNow"] }}
    </NuxtLink>
    <LazyPageReading
      :content="answer.content"
      :references="answer.references"
      :files="files"
      :workspace-slug="workspaceSlug"
      :label="messages.reading.field"
      :empty="messages.reading.empty"
    />
  </section>
</template>
