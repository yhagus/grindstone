<script setup lang="ts">
import { Check, ChevronsUpDown } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { workspaceMessages } from "~/messages/workspaces";

/** Names the open workspace and leads to every other workspace of the Staff user. */
const { $api } = useNuxtApp();
const messages = useMessages(workspaceMessages);
const openWorkspace = useOpenWorkspace();

const listId = useId();
const switcher = useTemplateRef("switcher");
const toggle = useTemplateRef("toggle");
const { isExpanded, close, handleEscape, handleFocusOut } = useDropdown(switcher, toggle);

function load(page: number) {
  return unwrap($api.GET("/api/v1/workspaces", { params: { query: { page } } }));
}
</script>

<template>
  <nav
    ref="switcher"
    :aria-label="messages.switcher.name"
    class="min-w-0 sm:relative"
    @keydown.esc="handleEscape"
    @focusout="handleFocusOut"
  >
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="listId"
      :class="
        buttonVariants({
          variant: 'outline',
          size: 'sm',
          class: 'touch-target max-w-full duration-0',
        })
      "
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
      class="menu-surface absolute inset-x-5 z-10 mt-2 max-h-[70dvh] overflow-y-auto rounded-2xl bg-popover p-2 text-popover-foreground shadow-menu sm:inset-x-auto sm:left-0 sm:w-[267px]"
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
          class="flex touch-target items-center justify-between gap-3 rounded-sm font-medium underline-offset-4 hover:underline aria-[current=true]:text-primary"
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
