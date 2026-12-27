<script setup lang="ts">
import { SlidersHorizontal } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";

/** The button that opens `<SidebarSettingsDialog>`, which the frame of the dashboard holds. */
const props = defineProps<{ identity: DashboardIdentity }>();

const messages = useMessages(navigationMessages);
const { arrangeable, isHidden } = useSidebarSections(props.identity);
const { showDialog } = useFrameDialogs();

const hiddenCount = computed(() => arrangeable.value.filter(({ id }) => isHidden(id)).length);
</script>

<template>
  <Button
    variant="ghost"
    size="sm"
    class="h-auto touch-target min-h-8 w-full justify-start px-2 py-1 text-muted-foreground has-[>svg]:px-2"
    aria-haspopup="dialog"
    @click="showDialog('sidebar')"
  >
    <SlidersHorizontal aria-hidden="true" />
    <span class="min-w-0 text-left whitespace-normal">
      {{ messages.customize.title }}
      <span v-if="hiddenCount > 0" class="block text-xs font-normal">
        {{ messages.customize.hiddenCount(hiddenCount) }}
      </span>
    </span>
  </Button>
</template>
