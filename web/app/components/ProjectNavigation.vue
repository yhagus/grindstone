<script setup lang="ts">
import { projectMessages } from "~/messages/projects";

/** Links between the pages of one project. Absent when there is only one. */
defineProps<{ links: { path: string; label: string }[] }>();

const messages = useMessages(projectMessages);
</script>

<template>
  <nav v-if="links.length > 1" :aria-label="messages.navigation" class="border-b text-sm">
    <ul class="flex flex-wrap gap-x-5">
      <li v-for="{ path, label } in links" :key="path">
        <NuxtLink
          :to="path"
          class="-mb-px inline-flex touch-target items-center border-b-2 border-transparent py-2 font-medium text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground"
        >
          {{ label }}
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
