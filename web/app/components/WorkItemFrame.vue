<script setup lang="ts">
import {
  AppWindow,
  ArrowLeft,
  ChevronDown,
  ChevronUp,
  Maximize2,
  PanelRight,
  X,
} from "@lucide/vue";
import type { RouteLocationNormalized } from "vue-router";

import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemView";

/**
 * Shows the work item with `itemKey` over the page of a list: beside it, as a dialog, in place of it or, on
 * a narrow screen, over everything. These are only styles of the same elements, so that another
 * presentation keeps what the user typed. `<DashboardFrame>` keeps the focus out of what is covered.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  itemKey: string;
  presentation: ShownPresentation;
  navigation: WorkItemNavigation;
}>();
const emit = defineEmits<{
  /** The work item is in another state, also when somebody else changed it. */
  changed: [item: WorkItem];
  /** It went to the Trash, or the user lost access to it. */
  gone: [itemId: string];
}>();

const PRESENTATION_ICONS = { panel: PanelRight, modal: AppWindow, page: Maximize2 };

const router = useRouter();
const messages = useMessages(workItemViewMessages);
const itemTexts = useMessages(workItemMessages);
const { sidebar } = useSidebar("staff");
const frame = useTemplateRef("frame");
const content = useTemplateRef("content");
const hasUnsavedEdits = collectUnsavedEdits();
const openItem = useOpenWorkItem(props.workspace.id, () => props.itemKey);
const { item, isUnavailable, finishSaving } = openItem;
/** For changes of several work items in the list, which can include this one. */
defineExpose({ openItem, hasUnsavedEdits });

const name = computed(() => {
  if (item.value) return nameWorkItem(item.value);
  const { unavailable, loading } = itemTexts.value.details;
  return isUnavailable.value ? unavailable.title : loading;
});
const isDialog = computed(() => ["modal", "screen"].includes(props.presentation));
const coversList = computed(() => ["page", "screen"].includes(props.presentation));
/** The full page leaves the sidebar in sight. */
const position = computed(() =>
  props.presentation === "page"
    ? { left: sidebar.value.collapsed ? "0" : `${sidebar.value.sidebarWidth + 6}px` }
    : undefined,
);

useHead({
  title: () => (item.value || isUnavailable.value ? name.value : undefined),
  // The page behind keeps its place while only the work item scrolls.
  htmlAttrs: { class: () => (props.presentation === "panel" ? "" : "overflow-hidden") },
});

function isStillShown(to: RouteLocationNormalized, from: RouteLocationNormalized): boolean {
  return isSamePlace(to, from) && String(to.query.item ?? "").toUpperCase() === item.value?.key;
}

/** Puts the current key in place of a former one or another spelling. The rest of the link stays. */
async function showCurrentKey(currentKey: string): Promise<void> {
  const { query } = router.currentRoute.value;
  // The user may have gone on already.
  if (query.item !== props.itemKey || props.itemKey === currentKey) return;
  await router.replace({ query: { ...query, item: currentKey } });
}

watch(
  [() => item.value?.key, () => props.itemKey],
  ([currentKey]) => {
    if (currentKey) void showCurrentKey(currentKey);
  },
  { immediate: true },
);

watch(item, (current, before) => {
  if (!before) return;
  if (isUnavailable.value) emit("gone", before.id);
  else if (current?.id === before.id && current.updatedAt !== before.updatedAt) {
    emit("changed", current);
  }
});

onMounted(() => frame.value?.focus());
watch(
  () => props.itemKey,
  async (key) => {
    // The same work item under its current key.
    if (item.value?.key === key) return;
    await nextTick();
    if (content.value) content.value.scrollTop = 0;
    // What had the focus belonged to the previous work item.
    frame.value?.focus();
  },
);

watch(
  () => props.presentation,
  async () => {
    if (!content.value) return;
    const returnToPlace = holdPlace(content.value);
    await nextTick();
    returnToPlace();
  },
);
</script>

<template>
  <Teleport to="body">
    <div
      v-if="presentation === 'modal'"
      class="fixed inset-0 z-50 bg-black/60"
      @click="navigation.close?.()"
    />
    <div
      :id="OPEN_WORK_ITEM_ID"
      ref="frame"
      :role="isDialog ? 'dialog' : 'region'"
      :aria-modal="isDialog || undefined"
      :aria-label="name"
      data-keeps-shortcuts
      tabindex="-1"
      class="workspace fixed flex flex-col bg-background text-foreground outline-none"
      :class="{
        'top-(--bar-height) right-0 bottom-0 z-10 w-(--work-item-panel-width) border-l':
          presentation === 'panel',
        'inset-x-4 inset-y-[5dvh] z-50 mx-auto max-w-4xl overflow-hidden rounded-2xl shadow-menu':
          presentation === 'modal',
        'top-(--bar-height) right-0 bottom-0 z-10': presentation === 'page',
        'inset-0 z-30 pb-[env(safe-area-inset-bottom)]': presentation === 'screen',
      }"
      :style="position"
    >
      <div class="flex flex-wrap items-center gap-1 border-b px-3 py-2">
        <Button
          type="button"
          variant="ghost"
          :size="coversList ? 'sm' : 'icon-sm'"
          class="touch-target"
          :aria-label="coversList ? undefined : messages.close"
          @click="navigation.close?.()"
        >
          <template v-if="coversList">
            <ArrowLeft aria-hidden="true" />
            {{ messages.backToList }}
          </template>
          <X v-else aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-label="messages.previous"
          :aria-disabled="!navigation.previous"
          @click="navigation.previous?.()"
        >
          <ChevronUp aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-label="messages.next"
          :aria-disabled="!navigation.next"
          @click="navigation.next?.()"
        >
          <ChevronDown aria-hidden="true" />
        </Button>
        <div
          v-if="navigation.present"
          role="group"
          :aria-label="messages.presentation"
          class="ml-auto flex gap-1"
        >
          <Button
            v-for="choice in WORK_ITEM_PRESENTATIONS"
            :key="choice"
            type="button"
            variant="ghost"
            size="icon-sm"
            class="touch-target aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
            :aria-label="messages.presentations[choice]"
            :title="messages.presentations[choice]"
            :aria-pressed="presentation === choice"
            @click="navigation.present?.(choice)"
          >
            <component :is="PRESENTATION_ICONS[choice]" aria-hidden="true" />
          </Button>
        </div>
      </div>
      <div ref="content" class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-5">
        <div class="mx-auto max-w-6xl space-y-5">
          <!-- The one of the page is behind the dialog. -->
          <UnsavedNotice v-if="presentation === 'modal'" is-inline />
          <LiveNotice v-if="presentation === 'modal'" is-inline />
          <WorkItemDetails :workspace="workspace" :open-item="openItem" />
        </div>
      </div>
    </div>
  </Teleport>
  <LeaveConfirmation
    :is-edited="hasUnsavedEdits"
    :detail="messages.unsaved(item?.key ?? itemKey)"
    :submit="messages.leave"
    :is-still-shown="isStillShown"
    :finish-saving="finishSaving"
  />
</template>
