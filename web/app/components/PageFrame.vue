<script setup lang="ts">
/** The frame of the pages outside the dashboards. `navigation` holds the links in the header. */
defineSlots<{ default(): unknown; navigation?(): unknown }>();

const { appName } = useRuntimeConfig().public;
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <SkipLink />

    <header class="border-b">
      <div
        class="mx-auto flex min-h-14 w-full max-w-3xl flex-wrap items-center justify-between gap-x-6 gap-y-2 px-5 py-2 sm:px-8"
      >
        <NuxtLink to="/" class="rounded-sm font-semibold">{{ appName }}</NuxtLink>
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm font-medium">
          <slot name="navigation" />
          <LanguageSwitcher />
          <PreferencesDialog />
        </div>
      </div>
    </header>

    <main
      id="main-content"
      tabindex="-1"
      class="mx-auto w-full max-w-3xl flex-1 px-5 py-12 outline-none sm:px-8 sm:py-20"
    >
      <slot />
    </main>
  </div>
</template>
