<script setup lang="ts">
import { Menu } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

defineOptions({ inheritAttrs: false });

/** The whole navigation on a narrow screen, behind the button "Menu". `title` names it. */
defineProps<{ title: string; homePath: string }>();
defineSlots<{ default(props: { close: () => void }): unknown }>();

const { appName } = useRuntimeConfig().public;
const messages = useMessages(navigationMessages);
const route = useRoute();
const isOpen = ref(false);
const hasSidebar = useHasSidebar();

function close(): void {
  isOpen.value = false;
}

/** Also closes for the link to the page that is open already. */
function handleClick({ target }: MouseEvent): void {
  if (target instanceof Element && target.closest("a")) close();
}

watch(() => route.fullPath, close);
// The sidebar then shows the same, and the button is gone.
watch(hasSidebar, (isWide) => {
  if (isWide) close();
});
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogTrigger as-child>
      <Button
        v-bind="$attrs"
        variant="ghost"
        size="icon"
        class="touch-target"
        :aria-label="messages.menu"
      >
        <Menu aria-hidden="true" />
      </Button>
    </DialogTrigger>
    <DialogContent
      class="inset-y-0 left-0 h-dvh max-h-none w-80 max-w-[85vw] translate-none rounded-none border-y-0 border-l-0 bg-sidebar pb-[env(safe-area-inset-bottom)] pl-[env(safe-area-inset-left)]"
      @click="handleClick"
    >
      <NuxtLink
        :to="homePath"
        class="flex touch-target items-center self-start rounded-sm font-semibold"
      >
        {{ appName }}
      </NuxtLink>
      <DialogTitle class="sr-only">{{ title }}</DialogTitle>
      <UnsavedNotice is-inline />
      <TreeNotice is-inline />
      <nav :aria-label="title"><slot :close="close" /></nav>
    </DialogContent>
  </Dialog>
</template>
