<script setup lang="ts">
import { X } from "@lucide/vue";
import { cn } from "cn";
import { DialogClose, DialogContent, DialogOverlay, DialogPortal } from "reka-ui";
import type { HTMLAttributes } from "vue";

import { commonMessages } from "~/messages/common";

defineOptions({ inheritAttrs: false });

const props = defineProps<{ class?: HTMLAttributes["class"] }>();
/** Sent before the focus goes back. Prevent it to put the focus elsewhere. */
const emit = defineEmits<{ closeAutoFocus: [event: Event] }>();

const messages = useMessages(commonMessages);
</script>

<template>
  <DialogPortal>
    <DialogOverlay data-slot="dialog-overlay" class="fixed inset-0 z-50 bg-black/50" />
    <DialogContent
      v-bind="$attrs"
      data-slot="dialog-content"
      :class="
        cn(
          'fixed top-1/2 left-1/2 z-50 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg -translate-1/2 flex-col overflow-hidden rounded-lg border bg-popover text-popover-foreground shadow-md',
          props.class,
        )
      "
      @close-auto-focus="emit('closeAutoFocus', $event)"
    >
      <!-- First, so that Tab moves in a circle: Reka UI counts on a first and last stop, which a group of
           radio buttons is not. -->
      <DialogClose as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          class="absolute top-4 right-4 touch-target bg-inherit"
          :aria-label="messages.close"
        >
          <X aria-hidden="true" />
        </Button>
      </DialogClose>
      <!-- Only this scrolls, so that the button above stays in sight. -->
      <div data-slot="dialog-body" class="grid min-h-0 gap-6 overflow-y-auto p-6"><slot /></div>
    </DialogContent>
  </DialogPortal>
</template>
