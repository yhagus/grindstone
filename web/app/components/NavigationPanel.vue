<script setup lang="ts">
import { Search } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/**
 * What the sidebar and the drawer of `identity` hold: a search, the favorites, the sections and, in a
 * workspace, the tree of its projects. The search covers everything that the user can open: the screens,
 * also in hidden sections, and the projects, folders, lists and pages.
 */
const props = defineProps<{ identity: DashboardIdentity }>();

const FAVORITES_ID = "favorites";
const RECENT_PAGES_ID = "recent-pages";

const route = useRoute();
const messages = useMessages(navigationMessages);
const workspace = useOpenWorkspace();
const { sections, currentSectionId } = useNavigation(props.identity);
const { sidebar, changeSidebar, isPersonal } = useSidebar(props.identity);
const { shown, favorites, toggleFavorite } = useSidebarSections(props.identity);
const { links: recentPages } = useRecentPages();

const searchId = useId();
const query = ref("");
const search = computed(() => query.value.trim().toLocaleLowerCase());
const { links: treeLinks } = useTreeLinks();
const links = computed(() => sections.value.flatMap((section) => section.links));
const results = computed(() =>
  [...links.value, ...treeLinks.value].filter(({ label }) =>
    label.toLocaleLowerCase().includes(search.value),
  ),
);

const favoriteIds = computed(() =>
  isPersonal.value ? sidebar.value.favorites.map(({ id }) => id) : undefined,
);
/** The sections without a title are always at the top. The favorites and the recent pages follow, then the tree. */
const sectionsBeforeTree = computed(() => {
  const untitled = shown.value.filter(({ title }) => !title);
  const personal = [
    { id: FAVORITES_ID, title: messages.value.favorites.title, links: favorites.value },
    { id: RECENT_PAGES_ID, title: messages.value.recentPages, links: recentPages.value },
  ];
  return [...untitled, ...personal.filter((section) => section.links.length > 0)];
});
const sectionsAfterTree = computed(() => shown.value.filter(({ title }) => title));

/** The section of the page that opened last. It stays in sight until the user folds it. */
const openedSectionId = ref<string>();
const collapsedGroups = computed(() =>
  sidebar.value.collapsedGroups.filter((id) => id !== openedSectionId.value),
);

function toggleSection(id: string): void {
  const isCollapsed = collapsedGroups.value.includes(id);
  const others = sidebar.value.collapsedGroups.filter((other) => other !== id);
  if (id === openedSectionId.value) openedSectionId.value = undefined;
  changeSidebar({ collapsedGroups: isCollapsed ? others : [...others, id] });
}

async function handleToggleFavorite(id: string): Promise<void> {
  toggleFavorite(id);
  await nextTick();
  // The star had the focus and is gone with its row of the favorites.
  if (document.activeElement === document.body) document.getElementById(searchId)?.focus();
}

async function openFirstResult(): Promise<void> {
  const first = results.value[0];
  if (search.value && first) await navigateTo(first.path);
}

/** Only an empty search leaves Escape to the drawer. */
function handleEscape(event: KeyboardEvent): void {
  if (!query.value) return;
  event.stopPropagation();
  query.value = "";
}

watch(
  currentSectionId,
  (id) => {
    openedSectionId.value = id;
  },
  { immediate: true },
);
watch(
  () => route.path,
  () => {
    query.value = "";
  },
);
</script>

<template>
  <div class="space-y-4 text-sm">
    <!-- A single link needs no search. -->
    <div v-if="links.length > 1" class="relative">
      <Search
        class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
        aria-hidden="true"
      /><Input
        :id="searchId"
        v-model="query"
        type="search"
        autocomplete="off"
        class="h-7 touch-target rounded-full border-[color:var(--sidebar-input,var(--input))] bg-background pl-8 shadow-rest"
        :aria-label="messages.search.label"
        :placeholder="messages.search.placeholder"
        @keydown.enter="openFirstResult"
        @keydown.esc="handleEscape"
      />
    </div>

    <template v-if="search">
      <p role="status" :class="results.length > 0 ? 'sr-only' : 'px-2 text-muted-foreground'">
        {{
          results.length > 0
            ? messages.search.found(results.length)
            : messages.search.nothing(query.trim())
        }}
      </p>
      <NavigationLinks
        v-if="results.length > 0"
        :aria-label="messages.search.results"
        :links="results"
        :favorite-ids="favoriteIds"
        @toggle-favorite="handleToggleFavorite"
      />
    </template>
    <!-- Hidden and not removed, so that the tree is as it was after a search. -->
    <div v-show="!search" class="space-y-4">
      <NavigationSections
        :sections="sectionsBeforeTree"
        :collapsed-groups="collapsedGroups"
        :favorite-ids="favoriteIds"
        @toggle="toggleSection"
        @toggle-favorite="handleToggleFavorite"
      />
      <NavigationTree v-if="identity === 'staff' && workspace" />
      <NavigationSections
        :sections="sectionsAfterTree"
        :collapsed-groups="collapsedGroups"
        :favorite-ids="favoriteIds"
        @toggle="toggleSection"
        @toggle-favorite="handleToggleFavorite"
      />
    </div>

    <SidebarSettings v-if="isPersonal" :identity="identity" />
  </div>
</template>
