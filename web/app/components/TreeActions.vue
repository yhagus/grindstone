<script setup lang="ts">
import { Ellipsis } from "@lucide/vue";

import { treeMessages } from "~/messages/tree";

/**
 * What the user can do with an entry of the tree, for its page: buttons for what is needed often, and a
 * menu with everything else.
 */
const props = defineProps<{ entry: ReachedEntry }>();

const messages = useMessages(treeMessages);
const { listActions } = useTreeActions();
const actions = computed(() => listActions(props.entry));
const frequentActions = computed(() => actions.value.filter(({ isFrequent }) => isFrequent));
const otherActions = computed(() => actions.value.filter(({ isFrequent }) => !isFrequent));

const isMenuOpen = ref(false);
const menuButton = useTemplateRef("menuButton");
</script>

<template>
  <div v-if="actions.length > 0" class="flex flex-wrap gap-2">
    <Button
      v-for="{ id, label, icon, opensDialog, run } in frequentActions"
      :key="id"
      variant="outline"
      size="sm"
      class="touch-target"
      :aria-haspopup="opensDialog ? 'dialog' : undefined"
      @click="run"
    >
      <component :is="icon" aria-hidden="true" />
      {{ label }}
    </Button>
    <template v-if="otherActions.length > 0">
      <span ref="menuButton" class="inline-flex">
        <Button
          variant="outline"
          size="icon-sm"
          class="touch-target"
          aria-haspopup="menu"
          :aria-expanded="isMenuOpen"
          :aria-label="messages.actions.more(entry.name)"
          @click="isMenuOpen = !isMenuOpen"
        >
          <Ellipsis aria-hidden="true" />
        </Button>
      </span>
      <TreeMenu
        v-model:open="isMenuOpen"
        :label="messages.actions.more(entry.name)"
        :actions="otherActions"
        :anchor="menuButton ?? undefined"
        @closed="menuButton?.querySelector('button')?.focus()"
      />
    </template>
  </div>
</template>
