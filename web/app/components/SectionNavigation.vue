<script setup lang="ts">
/** Links between the pages of one thing, such as a project. Absent when there is only one. */
defineProps<{ label: string; links: { path: string; label: string }[] }>();
</script>

<template>
  <nav v-if="links.length > 1" :aria-label="label" class="border-b text-sm">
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
