<script setup lang="ts">
/** Links between the pages of one thing, such as a project. Absent when there is only one. */
const props = defineProps<{ label: string; links: { path: string; label: string }[] }>();

const route = useRoute();

/**
 * Whether the open page belongs to the one at `path`, such as a cycle to the cycles. The first page of a
 * thing, such as the overview of a project, has the addresses of the others below it, so it holds nothing.
 */
function isOpenBelow(path: string): boolean {
  const start = `${path}/`;
  return route.path.startsWith(start) && !props.links.some((link) => link.path.startsWith(start));
}
</script>

<template>
  <nav v-if="links.length > 1" :aria-label="label" class="border-b text-sm">
    <ul class="flex flex-wrap gap-x-5">
      <li v-for="{ path, label: name } in links" :key="path">
        <!-- The link itself says "page" when its own page is open, which an attribute here would replace. -->
        <NuxtLink
          :to="path"
          v-bind="isOpenBelow(path) ? { 'aria-current': 'true' } : {}"
          class="-mb-px inline-flex touch-target items-center border-b-2 border-transparent py-2 font-medium text-muted-foreground hover:text-foreground aria-[current]:border-primary aria-[current]:text-foreground"
        >
          {{ name }}
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
