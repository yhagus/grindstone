<script setup lang="ts">
import { X } from "@lucide/vue";
import { cn } from "cn";
import { DialogClose, DialogContent, DialogOverlay, DialogPortal } from "reka-ui";
import type { HTMLAttributes } from "vue";

import { commonMessages } from "~/messages/common";

const props = defineProps<{ class?: HTMLAttributes["class"] }>();

const messages = useMessages(commonMessages);
</script>

<template>
  <DialogPortal>
    <DialogOverlay data-slot="dialog-overlay" class="fixed inset-0 z-50 bg-black/50" />
    <DialogContent
      data-slot="dialog-content"
      :class="
        cn(
          'fixed top-1/2 left-1/2 z-50 grid max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg -translate-1/2 gap-6 overflow-y-auto rounded-lg border bg-popover p-6 text-popover-foreground shadow-md',
          props.class,
        )
      "
    >
      <!-- First, so that Tab moves in a circle: Reka UI counts on a first and last stop, which a group of
           radio buttons is not. -->
      <DialogClose as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          class="absolute top-4 right-4"
          :aria-label="messages.close"
        >
          <X aria-hidden="true" />
        </Button>
      </DialogClose>
      <slot />
    </DialogContent>
  </DialogPortal>
</template>
