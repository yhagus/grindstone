<script setup lang="ts">
import { ArrowUpDown, Ellipsis, Plus, Users } from "@lucide/vue";

import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The tabs of a page of work items: everything first, then the saved views in the order of the user. Each is
 * a link, so that a view has an address. The open one has a menu beside the row. Dragging arranges the tabs,
 * and so does the dialog, which works with the keyboard too.
 */
const props = defineProps<{ view: OpenView }>();
const emit = defineEmits<{ ask: [task: ViewTask] }>();

const messages = useMessages(workItemViewMessages);
const { views, open, linkTo, hasChanges, isMissing, publication } = props.view;
const { state: publicationState } = publication;
const { listActions, problem, runAction } = useViewActions(props.view, (task) => emit("ask", task));

const row = useTemplateRef("row");
const isMenuOpen = ref(false);
const menuButton = useTemplateRef("menuButton");

const { draggedId, mark, startDrag, handleTouchMove, handleContextMenu } = useTabDrag(
  row,
  (tabId, place) => {
    const ids = (views.value ?? []).map(({ id }) => id);
    const others = ids.filter((id) => id !== tabId);
    const index = others.indexOf(place.tabId) + (place.side === "after" ? 1 : 0);
    const arranged = others.toSpliced(index, 0, tabId);
    if (isSameOrder(arranged, ids)) return;
    void runAction(() => props.view.arrange(arranged), messages.value.arrange.failed);
  },
);

/** The open tab can be out of sight, in a row with many of them or on a narrow screen. */
async function showOpenTab(): Promise<void> {
  await nextTick();
  row.value
    ?.querySelector("[aria-current='page']")
    ?.scrollIntoView({ block: "nearest", inline: "nearest" });
}
watch([() => open.value?.id, () => views.value !== undefined], showOpenTab, { immediate: true });

function focusOpenTab(): void {
  row.value?.querySelector<HTMLElement>("[aria-current='page']")?.focus();
}
defineExpose({ focusOpenTab });

const TAB_CLASS =
  "flex touch-target items-center gap-1 border-b-2 border-transparent px-2 text-xs font-semibold whitespace-nowrap text-muted-foreground hover:text-foreground aria-[current=page]:border-foreground aria-[current=page]:text-foreground";
</script>

<template>
  <div class="space-y-2">
    <div class="flex min-h-9 items-stretch gap-1 border-b">
      <nav :aria-label="messages.tabs" class="flex min-w-0">
        <ul
          ref="row"
          class="-mb-px flex min-w-0 [scrollbar-width:thin] overflow-x-auto"
          @touchmove="handleTouchMove"
          @contextmenu="handleContextMenu"
        >
          <li class="flex shrink-0">
            <NuxtLink
              :to="linkTo()"
              :aria-current="open || isMissing ? undefined : 'page'"
              :class="TAB_CLASS"
            >
              <component :is="LAYOUT_ICONS.list" class="size-4 text-theme" aria-hidden="true" />{{
                messages.all
              }}
            </NuxtLink>
          </li>
          <li
            v-for="{ id, name, layout, visibility, publication: audience } in views"
            :key="id"
            :data-tab-id="id"
            :data-drop="mark?.tabId === id ? mark.side : undefined"
            class="relative flex shrink-0 select-none [-webkit-touch-callout:none] before:pointer-events-none before:absolute before:inset-y-1 before:z-10 before:hidden before:w-0.5 before:bg-primary data-[drop=after]:before:-right-px data-[drop=after]:before:block data-[drop=before]:before:-left-px data-[drop=before]:before:block"
            :class="{ 'opacity-50': draggedId === id }"
            @pointerdown="startDrag($event, id)"
          >
            <NuxtLink
              :to="linkTo(id)"
              :aria-current="open?.id === id ? 'page' : undefined"
              :class="TAB_CLASS"
              draggable="false"
            >
              <component :is="LAYOUT_ICONS[layout]" class="size-4 text-theme" aria-hidden="true" />
              <span class="max-w-48 truncate" :title="name">{{ name }}</span>
              <template v-if="visibility === 'shared'">
                <Users class="size-3 shrink-0" aria-hidden="true" />
                <span class="sr-only">({{ messages.shared }})</span>
              </template>
              <PublicationMark
                v-if="audience.isPublished"
                :status="readPublicationStatus(audience)"
                is-compact
              />
              <template v-if="hasChanges(id)">
                <span class="size-1.5 shrink-0 rounded-full bg-theme" aria-hidden="true" />
                <span class="sr-only">({{ messages.changed }})</span>
              </template>
            </NuxtLink>
          </li>
        </ul>
      </nav>
      <div class="flex shrink-0 items-center">
        <!-- On a phone, the picture in the tab stays, and the menu leads there. -->
        <span class="mr-1 hidden sm:inline-flex">
          <PublicationBadge :state="publicationState" @open="emit('ask', 'publish')" />
        </span>
        <span v-if="open" ref="menuButton" class="inline-flex">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            class="touch-target"
            aria-haspopup="menu"
            :aria-expanded="isMenuOpen"
            :aria-label="messages.actions.more(open.name)"
            @click="isMenuOpen = !isMenuOpen"
          >
            <Ellipsis aria-hidden="true" />
          </Button>
        </span>
        <TreeMenu
          v-if="open"
          v-model:open="isMenuOpen"
          :label="messages.actions.more(open.name)"
          :actions="listActions()"
          :anchor="menuButton ?? undefined"
          @closed="menuButton?.querySelector('button')?.focus()"
        />
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-label="messages.actions.create"
          :title="messages.actions.create"
          aria-haspopup="dialog"
          @click="emit('ask', 'create')"
        >
          <Plus aria-hidden="true" />
        </Button>
        <Button
          v-if="(views?.length ?? 0) > 1"
          type="button"
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-label="messages.actions.arrange"
          :title="messages.actions.arrange"
          aria-haspopup="dialog"
          @click="emit('ask', 'arrange')"
        >
          <ArrowUpDown aria-hidden="true" />
        </Button>
      </div>
    </div>
    <p v-if="problem" role="alert" class="text-sm text-destructive">{{ problem }}</p>
  </div>
</template>
