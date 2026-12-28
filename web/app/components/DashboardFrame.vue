<script setup lang="ts">
import { CircleAlert, PanelLeft, Search } from "@lucide/vue";

import { commandMessages } from "~/messages/commands";
import { dashboardMessages } from "~/messages/dashboards";
import { navigationMessages } from "~/messages/navigation";

/**
 * The frame of every page of the dashboard of `identity`: the top bar, the navigation and the work
 * area. The navigation is a sidebar on a wide screen. On a narrow one it is a drawer, with the
 * frequent destinations along the bottom. `context` says in the top bar what the page is about.
 */
const props = defineProps<{ identity: DashboardIdentity }>();
defineSlots<{ default(): unknown; context?(): unknown }>();

const { isSignedIn, activeIdentity } = useNuxtApp().$session;
const { appName } = useRuntimeConfig().public;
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
const { breadcrumbs } = useNavigation(props.identity);
const { sidebar, changeSidebar, toggleSidebar } = useSidebar(props.identity);
const { showDialog } = useFrameDialogs();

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
      class="sticky top-0 z-20 flex h-14 items-center gap-2 border-b bg-background px-3 md:gap-3 md:px-4"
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
        class="hidden touch-target shrink-0 items-center rounded-sm font-semibold md:flex"
      >
        {{ appName }}
      </NuxtLink>
      <!-- A narrow bar has room for only one of them, and the context says more. -->
      <span class="text-sm text-muted-foreground" :class="{ 'max-md:hidden': $slots.context }">
        {{ dashboards[identity].name }}
      </span>
      <slot v-if="isOpen" name="context" />
      <div class="ml-auto flex shrink-0 items-center gap-3">
        <Button
          v-if="isOpen"
          variant="outline"
          size="sm"
          class="touch-target"
          aria-haspopup="dialog"
          @click="showDialog('commands')"
        >
          <Search aria-hidden="true" />
          <span class="max-lg:sr-only">{{ commands.title }}</span>
          <KeyNames
            :keys="nameModifiedPress(COMMANDS_KEY)"
            aria-hidden="true"
            class="max-lg:hidden"
          />
        </Button>
        <CreateMenu v-if="isOpen" :identity="identity" class="max-md:hidden" />
        <LanguageSwitcher class="hidden md:block" />
        <UserMenu :identity="identity" />
      </div>
    </header>

    <div class="flex flex-1">
      <DashboardSidebar
        v-if="isOpen"
        v-show="!sidebar.collapsed"
        :id="sidebarId"
        :width="sidebar.sidebarWidth"
        @resize="changeSidebar({ sidebarWidth: $event })"
      >
        <nav :aria-label="messages.sections[identity]">
          <NavigationPanel :identity="identity" />
        </nav>
      </DashboardSidebar>

      <div
        class="flex min-w-0 flex-1 flex-col gap-6 px-5 pt-4 md:px-8"
        :class="{ 'lg:mr-(--work-item-panel-width)': presentation === 'panel' }"
        :inert="presentation === 'page'"
      >
        <PageBreadcrumbs v-if="isOpen" :breadcrumbs="breadcrumbs" />
        <main id="main-content" tabindex="-1" class="flex-1 space-y-6 pb-12 outline-none">
          <Alert v-if="identityProblem" variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>{{ identityProblem }}</AlertDescription>
          </Alert>
          <slot v-if="isOpen" />
        </main>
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
