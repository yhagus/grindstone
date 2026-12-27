<script setup lang="ts">
import { commonMessages } from "~/messages/common";

/** What every layout shares. `dashboardName` says which dashboard the page belongs to, if any. */
defineProps<{ homePath: string; dashboardName?: string }>();
/**
 * `context` stands beside the name of the dashboard. `navigation` holds the links of the layout,
 * beside the choice of language and appearance. `sidebar` goes beside the page on a wide screen and
 * above it on a narrow one.
 */
defineSlots<{
  default(): unknown;
  context?(): unknown;
  navigation?(): unknown;
  sidebar?(): unknown;
}>();

const { appName } = useRuntimeConfig().public;
const messages = useMessages(commonMessages);
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <a
      href="#main-content"
      class="sr-only rounded-md bg-primary text-sm font-medium text-primary-foreground focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:z-10 focus:px-4 focus:py-2"
    >
      {{ messages.skipToContent }}
    </a>

    <header class="border-b">
      <div
        class="mx-auto flex min-h-14 w-full flex-wrap items-center justify-between gap-x-6 gap-y-2 px-5 py-2 sm:px-8"
        :class="$slots.sidebar ? 'max-w-5xl' : 'max-w-3xl'"
      >
        <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2">
          <NuxtLink :to="homePath" class="rounded-sm font-semibold">{{ appName }}</NuxtLink>
          <span v-if="dashboardName" class="text-sm text-muted-foreground">
            {{ dashboardName }}
          </span>
          <slot name="context" />
        </div>
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm font-medium">
          <slot name="navigation" />
          <LanguageSwitcher />
          <AppearanceDialog />
        </div>
      </div>
    </header>

    <div
      class="mx-auto flex w-full flex-1 flex-col"
      :class="$slots.sidebar ? 'max-w-5xl lg:flex-row' : 'max-w-3xl'"
    >
      <slot name="sidebar" />
      <main
        id="main-content"
        tabindex="-1"
        class="w-full min-w-0 flex-1 px-5 py-12 outline-none sm:px-8 sm:py-20"
      >
        <slot />
      </main>
    </div>
  </div>
</template>
