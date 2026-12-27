<script setup lang="ts">
import { Check, ChevronsUpDown } from "@lucide/vue";
import { onClickOutside } from "@vueuse/core";

import { buttonVariants } from "~/components/ui/button";
import { workspaceMessages } from "~/messages/workspaces";

/** Names the open workspace and leads to every other workspace of the Staff user. */
const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const route = useRoute();
const openWorkspace = useOpenWorkspace();

const isExpanded = ref(false);
const listId = useId();
const switcher = useTemplateRef("switcher");
const toggle = useTemplateRef("toggle");

function load(page: number) {
  return unwrap($api.GET("/api/v1/workspaces", { params: { query: { page } } }));
}

/** The list may hold the focus while it disappears, so the button takes it. */
function close(): void {
  if (!isExpanded.value) return;
  isExpanded.value = false;
  toggle.value?.focus();
}

/** The list covers what follows it, so it closes once the focus or the pointer goes on from here. */
function handleFocusOut({ relatedTarget }: FocusEvent): void {
  if (relatedTarget instanceof Node && !switcher.value?.contains(relatedTarget)) {
    isExpanded.value = false;
  }
}

onClickOutside(switcher, () => {
  isExpanded.value = false;
});
watch(() => route.path, close);
</script>

<template>
  <nav
    ref="switcher"
    :aria-label="messages.switcher.name"
    class="min-w-0 sm:relative"
    @keydown.esc="close"
    @focusout="handleFocusOut"
  >
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="listId"
      :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'max-w-full' })"
      @click="isExpanded = !isExpanded"
    >
      <span v-if="openWorkspace" class="max-w-48 truncate">
        <span class="sr-only">{{ messages.switcher.openWorkspace }}</span>
        {{ openWorkspace.name }}
      </span>
      <template v-else>{{ messages.switcher.choose }}</template>
      <ChevronsUpDown aria-hidden="true" />
    </button>

    <!-- On a narrow screen the list is as wide as the page, wherever the button is. -->
    <div
      :id="listId"
      class="absolute inset-x-5 z-10 mt-2 max-h-[70dvh] overflow-y-auto rounded-md border bg-popover p-4 text-popover-foreground shadow-md sm:inset-x-auto sm:left-0 sm:w-80"
      :class="{ hidden: !isExpanded }"
    >
      <!-- Loaded each time it opens, so that it follows every change of name and membership. -->
      <PagedList
        v-if="isExpanded"
        v-slot="{ item: workspace }"
        name="workspace-switcher"
        :load="load"
        :empty="messages.mine.empty"
      >
        <NuxtLink
          :to="`/${workspace.slug}`"
          :aria-current="workspace.id === openWorkspace?.id"
          class="flex items-center justify-between gap-3 rounded-sm font-medium underline-offset-4 hover:underline aria-[current=true]:text-primary"
          @click="close"
        >
          <span class="min-w-0 wrap-anywhere">{{ workspace.name }}</span>
          <Check
            v-if="workspace.id === openWorkspace?.id"
            aria-hidden="true"
            class="size-4 shrink-0"
          />
        </NuxtLink>
      </PagedList>
    </div>
  </nav>
</template>
