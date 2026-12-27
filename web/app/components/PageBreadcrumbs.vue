<script setup lang="ts">
import { ChevronRight } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/** The way to the open page. The page itself is no link. */
defineProps<{ breadcrumbs: Breadcrumb[] }>();

const messages = useMessages(navigationMessages);
const route = useRoute();
</script>

<template>
  <nav v-if="breadcrumbs.length > 0" :aria-label="messages.breadcrumbs" class="text-sm">
    <ol class="flex flex-wrap items-center gap-x-1.5 gap-y-1">
      <li
        v-for="({ label, path, icon }, index) in breadcrumbs"
        :key="index"
        class="flex min-w-0 items-center gap-1.5 text-muted-foreground"
      >
        <ChevronRight v-if="index > 0" aria-hidden="true" class="size-3.5 shrink-0" />
        <component :is="icon" v-if="icon" aria-hidden="true" class="size-3.5 shrink-0" />
        <span v-if="path === route.path" aria-current="page" class="wrap-anywhere text-foreground">
          {{ label }}
        </span>
        <NuxtLink
          v-else-if="path"
          :to="path"
          class="rounded-sm wrap-anywhere underline-offset-4 hover:underline"
        >
          {{ label }}
        </NuxtLink>
        <span v-else class="wrap-anywhere">{{ label }}</span>
      </li>
    </ol>
  </nav>
</template>
