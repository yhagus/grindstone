<script setup lang="ts">
import { pageVersionMessages } from "~/messages/pageVersions";

/**
 * Shows what changed from one version to another, or to the page as it is now, and restores the former one. It
 * belongs to what it compares, so give it both IDs as `key`.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  pageId: string;
  compared: ComparedVersions;
  versionsPath: string;
  canEdit: boolean;
}>();

const messages = useMessages(pageVersionMessages);
const { locale } = useLocale();
const { nameVersion } = usePageVersionTexts();
const { announce } = useTreeNotice();
const { compare } = usePageVersions(props.workspaceId, props.pageId);
const titleId = useId();
const title = useTemplateRef("title");

const { answer, failure, reload } = useSharedAnswer(
  `workspace:${props.workspaceId}:page:${props.pageId}:comparison:${props.compared.from}:${props.compared.to ?? "now"}`,
  () => compare(props.compared),
);
/** Each answer starts the text afresh. */
const answers = ref(0);
watch(answer, () => (answers.value += 1));

const isWithNow = computed(() => props.compared.to === undefined);
const isSame = computed(() => answer.value?.blocks.every(({ change }) => change === "unchanged"));

const reloadResult = ref<"reloaded" | "notReloaded">();
async function compareAgain(): Promise<void> {
  reloadResult.value = undefined;
  const former = answer.value;
  await reload();
  // The former answer stays when the API gives none.
  reloadResult.value = answer.value === former ? "notReloaded" : "reloaded";
  title.value?.focus();
}

async function handleRestored(name: string): Promise<void> {
  announce(messages.value.restore.done(name));
  await navigateTo(toNodePath(props.workspaceSlug, "page", props.pageId));
}
</script>

<template>
  <PageVersionGone v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!answer" role="status" class="text-muted-foreground">
    {{ messages.comparison.loading }}
  </p>
  <section v-else :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" ref="title" tabindex="-1" class="text-xl font-semibold outline-none">
      {{ messages.comparison.title }}
    </h2>
    <dl class="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-3 gap-y-1">
      <dt class="text-muted-foreground">{{ messages.comparison.earlier }}</dt>
      <dd class="wrap-anywhere">
        <NuxtLink
          :to="`${versionsPath}/${answer.from.id}`"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ nameVersion(answer.from) }}
        </NuxtLink>
      </dd>
      <dt class="text-muted-foreground">{{ messages.comparison.later }}</dt>
      <dd class="wrap-anywhere">
        <NuxtLink
          v-if="answer.to"
          :to="`${versionsPath}/${answer.to.id}`"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ nameVersion(answer.to) }}
        </NuxtLink>
        <template v-else>{{ messages.now }}</template>
      </dd>
    </dl>

    <div v-if="isWithNow" class="flex flex-wrap gap-2">
      <PageVersionRestore
        v-if="canEdit && !isSame"
        :workspace-id="workspaceId"
        :page-id="pageId"
        :version-id="answer.from.id"
        :name="nameVersion(answer.from)"
        :revision="answer.toRevision"
        @restored="handleRestored"
        @outdated="compareAgain"
      />
      <Button type="button" variant="outline" class="touch-target" @click="compareAgain">
        {{ messages.restore.reload }}
      </Button>
    </div>
    <p role="status" class="text-sm empty:hidden">
      {{ reloadResult && messages.restore[reloadResult] }}
    </p>

    <p v-if="isSame">{{ messages.comparison[isWithNow ? "noneNow" : "none"] }}</p>
    <Alert v-else-if="answer.simplified" role="note">
      <AlertDescription>{{ messages.comparison.simplified }}</AlertDescription>
    </Alert>
    <LazyPageComparisonText
      :key="`${answers}:${locale}`"
      :blocks="answer.blocks"
      :references="answer.references"
      :workspace-id="workspaceId"
      :workspace-slug="workspaceSlug"
      :page-id="pageId"
    />
  </section>
</template>
