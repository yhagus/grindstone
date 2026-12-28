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
        class="mx-auto flex min-h-(--bar-height) w-full max-w-3xl flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-1"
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
      class="mx-auto w-full max-w-3xl flex-1 px-4 py-8 outline-none sm:py-12"
    >
      <slot />
    </main>
  </div>
</template>
