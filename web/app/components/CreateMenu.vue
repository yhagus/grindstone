<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import { navigationMessages } from "~/messages/navigation";

/**
 * The menu in the top bar with what the user can create in the dashboard of `identity`. Absent when that
 * is nothing. `<CreateSection>` has the same in the drawer of a narrow screen.
 */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
const { creations } = useNavigation(props.identity);
const { canCreate } = useWorkItemCreation();
const { canCreatePage } = usePageCreation();

const contentId = useId();
const menu = useTemplateRef("menu");
const toggle = useTemplateRef("toggle");
const { isExpanded, close, handleEscape, handleFocusOut } = useDropdown(menu, toggle);
</script>

<template>
  <div
    v-if="creations.length > 0 || canCreate || canCreatePage"
    ref="menu"
    class="relative"
    @keydown.esc="handleEscape"
    @focusout="handleFocusOut"
  >
    <button
      ref="toggle"
      type="button"
      :aria-expanded="isExpanded"
      :aria-controls="contentId"
      :class="buttonVariants({ size: 'sm', class: 'touch-target' })"
      @click="isExpanded = !isExpanded"
    >
      <Plus aria-hidden="true" />
      <span class="max-lg:sr-only">{{ messages.create }}</span>
    </button>

    <div
      :id="contentId"
      class="menu-surface absolute right-0 z-10 mt-2 w-56 rounded-2xl bg-popover p-2 text-sm text-popover-foreground shadow-menu"
      :class="{ hidden: !isExpanded }"
    >
      <CreateWorkItemButton v-if="canCreate" @open="close" />
      <CreatePageButton v-if="canCreatePage" @open="close" />
      <NavigationLinks
        v-if="creations.length > 0"
        :aria-label="messages.create"
        :links="creations"
        @click="close"
      />
    </div>
  </div>
</template>
