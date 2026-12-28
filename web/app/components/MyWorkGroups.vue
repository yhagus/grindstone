<script setup lang="ts">
import { myWorkMessages } from "~/messages/myWork";

/**
 * The groups of My Work with the number of their work items. Each is a link that keeps the filter and the layout
 * of the open view.
 */
const props = defineProps<{ view: OpenView; counts: MyWorkCounts | undefined }>();

const messages = useMessages(myWorkMessages);
const { shown, linkWith } = props.view;
const row = useTemplateRef("row");

/** The link of the open group can be out of sight on a narrow screen. */
watch(
  () => shown.myWork,
  async () => {
    await nextTick();
    row.value
      ?.querySelector("[aria-current='page']")
      ?.scrollIntoView({ block: "nearest", inline: "nearest" });
  },
  { immediate: true },
);
</script>

<template>
  <nav :aria-label="messages.groupNavigation">
    <ul
      ref="row"
      class="flex gap-1 max-md:[scrollbar-width:thin] max-md:overflow-x-auto md:flex-wrap"
    >
      <li v-for="group in MY_WORK_GROUPS" :key="group" class="flex shrink-0">
        <NuxtLink
          :to="linkWith({ myWork: group })"
          :aria-current="shown.myWork === group ? 'page' : undefined"
          class="relative flex touch-target min-h-6 items-center gap-1 rounded-2xl border border-transparent px-2 text-xs font-medium whitespace-nowrap text-muted-foreground -outline-offset-2 hover:bg-accent hover:text-foreground aria-[current=page]:border-theme-border aria-[current=page]:bg-theme-subtle aria-[current=page]:text-theme-text"
        >
          {{ messages.groups[group] }}
          <template v-if="counts">
            <span aria-hidden="true" class="tabular-nums">{{
              counts[MY_WORK_COUNT_KEYS[group]]
            }}</span>
            <span class="sr-only">{{ messages.count(counts[MY_WORK_COUNT_KEYS[group]]) }}</span>
          </template>
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
