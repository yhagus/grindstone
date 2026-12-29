<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { pageVersionMessages } from "~/messages/pageVersions";

/** The versions of a page, the latest first. The address holds which part of them is open. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  pageId: string;
  versionsPath: string;
  canEdit: boolean;
  canDelete: boolean;
}>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(pageVersionMessages);
const titleId = useId();
const title = useTemplateRef("title");
const list = useTemplateRef("list");
const noticeLine = useTemplateRef("noticeLine");
const { can } = useWorkspacePermissions(() => props.workspace);
const { loadPage } = usePageVersions(props.workspace.id, props.pageId);
const { settings } = usePageVersionSettings(props.workspace.id);
const { nameVersion } = usePageVersionTexts();

const listPage = computed({
  get: () => Math.max(1, Math.trunc(Number(route.query.page)) || 1),
  set: (page) => {
    void router.push({ query: { ...route.query, page: page === 1 ? undefined : String(page) } });
  },
});

/** What the user wants to compare with another version. It stays while they look through the list. */
const chosen = shallowRef<PageVersion>();
const choice = useTemplateRef("choice");

async function choose(version: PageVersion): Promise<void> {
  chosen.value = version;
  await nextTick();
  choice.value?.focus();
}

function cancelChoice(): void {
  chosen.value = undefined;
  title.value?.focus();
}

const notice = ref("");

/** The button that led here can be gone, so the focus goes to what became of it. */
async function showNotice(text: string): Promise<void> {
  notice.value = text;
  await nextTick();
  noticeLine.value?.focus();
}

async function handleNamed(name: string): Promise<void> {
  await list.value?.showFirstPage();
  await showNotice(messages.value.naming.done(name));
}

async function handleChanged(text: string, version: PageVersion): Promise<void> {
  if (chosen.value?.id === version.id) chosen.value = undefined;
  await list.value?.checkAgain();
  await showNotice(text);
}

useLiveReload(props.workspace.id, async () => list.value?.checkAgain(), {
  alsoAfter: "pages",
  isReadOnReturn: true,
});
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-6">
    <div class="max-w-2xl space-y-1">
      <h2 :id="titleId" ref="title" tabindex="-1" class="text-xl font-semibold outline-none">
        {{ messages.title }}
      </h2>
      <p class="text-muted-foreground">{{ messages.detail }}</p>
      <p v-if="settings" class="text-muted-foreground">
        {{ messages.kept(settings.retentionDays) }}
        <NuxtLink
          v-if="can('workspace.update')"
          :to="`/${workspace.slug}/trash`"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ messages.changeKept }}
        </NuxtLink>
      </p>
    </div>

    <PageVersionNaming
      v-if="canEdit"
      :workspace-id="workspace.id"
      :page-id="pageId"
      @named="handleNamed"
    />

    <p
      v-if="notice"
      ref="noticeLine"
      role="status"
      tabindex="-1"
      class="text-sm wrap-anywhere outline-none"
    >
      {{ notice }}
    </p>

    <div
      v-if="chosen"
      ref="choice"
      role="group"
      tabindex="-1"
      :aria-label="messages.choice.start"
      class="sticky top-(--bar-height) z-5 space-y-2 rounded-md border bg-background p-3 text-sm outline-none"
    >
      <p class="wrap-anywhere">{{ messages.choice.chosen(nameVersion(chosen)) }}</p>
      <div class="flex flex-wrap gap-2">
        <NuxtLink
          :to="toComparisonPath(versionsPath, { from: chosen.id })"
          :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
        >
          {{ messages.choice.withNow }}
        </NuxtLink>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="cancelChoice"
        >
          {{ messages.choice.cancel }}
        </Button>
      </div>
    </div>

    <PagedList
      ref="list"
      v-slot="{ item }"
      v-model:page="listPage"
      :name="`workspace:${workspace.id}:page:${pageId}:versions`"
      :load="loadPage"
      :empty="messages.empty"
    >
      <PageVersionItem
        :workspace-id="workspace.id"
        :page-id="pageId"
        :version="item"
        :versions-path="versionsPath"
        :can-edit="canEdit"
        :can-delete="canDelete"
        :chosen="chosen"
        @choose="choose(item)"
        @changed="handleChanged($event, item)"
      />
    </PagedList>
  </section>
</template>
