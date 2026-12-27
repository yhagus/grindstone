<script setup lang="ts">
import { CircleAlert, PanelLeft } from "@lucide/vue";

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
const sidebarId = useId();
const identityProblem = ref<string>();

// Hides the page at once when the session leaves its identity, however long the next one takes to load.
const isOpen = computed(
  () => isSignedIn.value && (!activeIdentity.value || activeIdentity.value === props.identity),
);

loadProfileForEachPage(props.identity);
const { sections, breadcrumbs, currentSectionId } = useNavigation(props.identity);

const openWorkspace = useOpenWorkspace();
const isOpeningWorkspace = useIsOpeningWorkspace();
const sidebarScope = computed<SidebarScope | undefined>(() => {
  if (props.identity === "administrator") return props.identity;
  return openWorkspace.value?.id ?? (isOpeningWorkspace.value ? undefined : props.identity);
});
const { sidebar, changeSidebar, toggleGroup } = useSidebar(sidebarScope);

// The open screen is always in sight in the navigation.
watch(
  currentSectionId,
  (id) => {
    if (id && !sidebar.value.expandedGroups.includes(id)) toggleGroup(id);
  },
  { immediate: true },
);
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />

    <header
      class="sticky top-0 z-20 flex h-14 items-center gap-2 border-b bg-background px-3 md:gap-3 md:px-4"
    >
      <template v-if="isOpen">
        <NavigationDrawer
          :title="messages.sections[identity]"
          :home-path="HOME_PATHS[identity]"
          class="md:hidden"
        >
          <NavigationSections
            :sections="sections"
            :expanded-groups="sidebar.expandedGroups"
            @toggle="toggleGroup"
          />
        </NavigationDrawer>
        <Button
          variant="ghost"
          size="icon-sm"
          class="hidden touch-target md:inline-flex"
          :aria-label="messages.sidebar"
          :aria-expanded="!sidebar.isCollapsed"
          :aria-controls="sidebarId"
          @click="changeSidebar({ isCollapsed: !sidebar.isCollapsed })"
        >
          <PanelLeft aria-hidden="true" />
        </Button>
      </template>
      <NuxtLink :to="HOME_PATHS[identity]" class="hidden rounded-sm font-semibold md:block">
        {{ appName }}
      </NuxtLink>
      <!-- A narrow bar has room for only one of them, and the context says more. -->
      <span class="text-sm text-muted-foreground" :class="{ 'max-md:hidden': $slots.context }">
        {{ dashboards[identity].name }}
      </span>
      <slot v-if="isOpen" name="context" />
      <div class="ml-auto flex shrink-0 items-center gap-3">
        <LanguageSwitcher class="hidden md:block" />
        <UserMenu :identity="identity" @problem="identityProblem = $event" />
      </div>
    </header>

    <div class="flex flex-1">
      <DashboardSidebar
        v-if="isOpen"
        v-show="!sidebar.isCollapsed"
        :id="sidebarId"
        :width="sidebar.width"
        @resize="changeSidebar({ width: $event })"
      >
        <nav :aria-label="messages.sections[identity]">
          <NavigationSections
            :sections="sections"
            :expanded-groups="sidebar.expandedGroups"
            @toggle="toggleGroup"
          />
        </nav>
      </DashboardSidebar>

      <div class="flex min-w-0 flex-1 flex-col gap-6 px-5 pt-4 md:px-8">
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

    <BottomNavigation v-if="isOpen" :sections="sections" />
  </div>
</template>
