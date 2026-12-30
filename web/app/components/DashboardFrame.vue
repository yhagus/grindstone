<script setup lang="ts">
import { CircleAlert, House, Keyboard, Layers, Palette, PanelLeft, Search } from "@lucide/vue";

import { commandMessages } from "~/messages/commands";
import { commonMessages } from "~/messages/common";
import { dashboardMessages } from "~/messages/dashboards";
import { navigationMessages } from "~/messages/navigation";
import { preferenceMessages } from "~/messages/preferences";

/**
 * The frame of every page of the dashboard of `identity`: the top bar, the navigation and the work
 * area. The navigation is a sidebar on a wide screen. On a narrow one it is a drawer, with the
 * frequent destinations along the bottom. `context` says in the top bar what the page is about.
 */
const props = defineProps<{ identity: DashboardIdentity }>();
defineSlots<{ default(): unknown; context?(): unknown }>();

const { isSignedIn, activeIdentity } = useNuxtApp().$session;
const { appName } = useRuntimeConfig().public;
const common = useMessages(commonMessages);
const preferences = useMessages(preferenceMessages);
const dashboards = useMessages(dashboardMessages);
const messages = useMessages(navigationMessages);
const commands = useMessages(commandMessages);
const sidebarId = useId();
const { problem: identityProblem } = useIdentitySelection();

// Hides the page at once when the session leaves its identity, however long the next one takes to load.
const isOpen = computed(
  () => isSignedIn.value && (!activeIdentity.value || activeIdentity.value === props.identity),
);

loadProfileForEachPage(props.identity);
loadSidebar(props.identity);
if (props.identity === "staff") followInboxCounts();
const { breadcrumbs } = useNavigation(props.identity);
const { sidebar, changeSidebar, toggleSidebar } = useSidebar(props.identity);
const { showDialog } = useFrameDialogs();
const openWorkspace = useOpenWorkspace();

/** How the open work item covers the frame. The keyboard and screen readers skip what is behind it. */
const workItems = useWorkItemNavigation();
const presentation = computed(() => workItems.value?.presentation);
const isCovered = computed(() => presentation.value === "modal" || presentation.value === "screen");
</script>

<template>
  <div class="flex min-h-dvh flex-col" :inert="isCovered">
    <!-- The full page of a work item covers the content of the page behind it. -->
    <SkipLink :target="presentation === 'page' ? OPEN_WORK_ITEM_ID : undefined" />

    <header
      class="sticky top-0 z-20 flex h-(--bar-height) items-center gap-2 bg-background px-3 md:gap-3 md:px-4"
    >
      <template v-if="isOpen">
        <NavigationDrawer
          v-slot="{ close }"
          :title="messages.sections[identity]"
          :home-path="HOME_PATHS[identity]"
          class="md:hidden"
        >
          <CreateSection :identity="identity" @leave="close" />
          <NavigationPanel :identity="identity" />
        </NavigationDrawer>
        <Button
          variant="ghost"
          size="icon-sm"
          class="hidden touch-target md:inline-flex"
          :aria-label="messages.sidebar"
          :aria-expanded="!sidebar.collapsed"
          :aria-controls="sidebarId"
          @click="toggleSidebar"
        >
          <PanelLeft aria-hidden="true" />
        </Button>
      </template>
      <NuxtLink
        :to="HOME_PATHS[identity]"
        class="hidden touch-target shrink-0 items-center gap-2 rounded-sm text-sm font-semibold md:flex"
      >
        <span class="grid size-7 place-items-center rounded-lg bg-primary text-primary-foreground"
          ><Layers class="size-4" aria-hidden="true" /></span
        >{{ appName }}
      </NuxtLink>
      <!-- A narrow bar has room for only one of them, and the context says more. -->
      <span
        class="text-sm text-muted-foreground md:sr-only"
        :class="{ 'max-md:hidden': $slots.context }"
      >
        {{ dashboards[identity].name }}
      </span>
      <slot v-if="isOpen" name="context" />
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <Button
          v-if="isOpen"
          variant="outline"
          size="sm"
          class="touch-target rounded-full border-0 text-muted-foreground shadow-rest duration-0 xl:absolute xl:left-1/2 xl:w-[24vw] xl:-translate-x-1/2 xl:justify-start"
          aria-haspopup="dialog"
          @click="showDialog('commands')"
        >
          <Search aria-hidden="true" />
          <span class="max-lg:sr-only">{{ commands.title }}</span>
          <KeyNames
            :keys="nameModifiedPress(COMMANDS_KEY)"
            aria-hidden="true"
            class="ml-auto max-lg:hidden"
          />
        </Button>
        <OpenTimersMenu
          v-if="isOpen && identity === 'staff' && openWorkspace"
          :key="openWorkspace.id"
          :workspace-id="openWorkspace.id"
          :workspace-slug="openWorkspace.slug"
        />
        <CreateMenu v-if="isOpen" :identity="identity" class="max-md:hidden" />
        <LanguageSwitcher class="hidden md:block" />
        <UserMenu :identity="identity" />
      </div>
    </header>

    <div class="flex flex-1 border-t md:mx-[6px] md:mb-[6px] md:gap-[8px] md:border-0">
      <div
        v-if="isOpen && !sidebar.collapsed"
        class="sticky top-(--bar-height) hidden h-[calc(100dvh-var(--bar-height)-6px)] w-[52px] shrink-0 flex-col items-center gap-2 overflow-y-auto rounded-lg bg-rail py-2 text-white md:flex"
      >
        <NuxtLink
          :to="HOME_PATHS[identity]"
          :aria-label="common.dashboard"
          :title="common.dashboard"
          class="grid size-8 touch-target shrink-0 place-items-center rounded-lg hover:bg-white/15 focus-visible:-outline-offset-2 focus-visible:outline-white aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground"
        >
          <House class="size-5" aria-hidden="true" />
        </NuxtLink>
        <button
          type="button"
          class="grid size-8 touch-target shrink-0 place-items-center rounded-lg hover:bg-white/15 focus-visible:-outline-offset-2 focus-visible:outline-white"
          :title="messages.quickActions"
          :aria-label="messages.quickActions"
          aria-haspopup="dialog"
          @click="showDialog('commands')"
        >
          <Search class="size-5" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="mt-auto grid size-8 touch-target shrink-0 place-items-center rounded-lg hover:bg-white/15 focus-visible:-outline-offset-2 focus-visible:outline-white"
          :title="commands.shortcuts.title"
          :aria-label="messages.keys"
          aria-haspopup="dialog"
          @click="showDialog('shortcuts')"
        >
          <Keyboard class="size-5" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="grid size-8 touch-target shrink-0 place-items-center rounded-lg hover:bg-white/15 focus-visible:-outline-offset-2 focus-visible:outline-white"
          :title="preferences.appearance"
          :aria-label="preferences.appearance"
          aria-haspopup="dialog"
          @click="showDialog('preferences')"
        >
          <Palette class="size-5" aria-hidden="true" />
        </button>
      </div>
      <div class="flex min-w-0 flex-1 md:rounded-xl md:ring-1 md:ring-border">
        <DashboardSidebar
          v-if="isOpen"
          v-show="!sidebar.collapsed"
          :id="sidebarId"
          :width="sidebar.sidebarWidth"
          @resize="changeSidebar({ sidebarWidth: $event })"
        >
          <nav :aria-label="messages.sections[identity]">
            <p class="mb-2 px-2 pt-1 text-base font-semibold">{{ dashboards[identity].name }}</p>
            <NavigationPanel :identity="identity" />
          </nav>
        </DashboardSidebar>

        <div
          class="flex min-w-0 flex-1 flex-col gap-3 px-4"
          :class="{ 'lg:mr-(--work-item-panel-width)': presentation === 'panel' }"
          :inert="presentation === 'page'"
        >
          <PageBreadcrumbs
            v-if="isOpen"
            :breadcrumbs="breadcrumbs"
            class="-mx-4 flex min-h-[38px] items-center border-b px-4 py-1"
          />
          <main
            id="main-content"
            tabindex="-1"
            class="workspace flex-1 space-y-4 pb-8 outline-none"
          >
            <Alert v-if="identityProblem" variant="destructive">
              <CircleAlert aria-hidden="true" />
              <AlertDescription>{{ identityProblem }}</AlertDescription>
            </Alert>
            <slot v-if="isOpen" />
          </main>
        </div>
      </div>
    </div>

    <BottomNavigation v-if="isOpen" :identity="identity" />
    <CommandCenter v-if="isOpen" :identity="identity" />
    <template v-if="isOpen && identity === 'staff'">
      <TreeDialog />
      <TreeNotice />
    </template>
  </div>
</template>
