<script setup lang="ts">
import { SunMoon } from "@lucide/vue";

import { appearanceMessages } from "~/messages/appearance";

/**
 * The button that opens the choices of how the interface looks, and the dialog with them. The slot
 * replaces the button.
 */
defineSlots<{ default?(): unknown }>();

const { appearance, setAppearance } = useAppearance();
const messages = useMessages(appearanceMessages);
</script>

<template>
  <Dialog>
    <DialogTrigger as-child>
      <slot>
        <Button variant="outline" size="icon-sm" :aria-label="messages.title">
          <SunMoon aria-hidden="true" />
        </Button>
      </slot>
    </DialogTrigger>
    <DialogContent>
      <div class="space-y-2">
        <DialogTitle>{{ messages.title }}</DialogTitle>
        <DialogDescription>{{ messages.detail }}</DialogDescription>
      </div>
      <ChoiceGroup
        v-bind="messages.theme"
        :model-value="appearance.theme"
        @update:model-value="setAppearance({ theme: $event })"
      />
      <ChoiceGroup
        v-bind="messages.density"
        :model-value="appearance.density"
        @update:model-value="setAppearance({ density: $event })"
      />
      <ChoiceGroup
        v-bind="messages.fontSize"
        :model-value="appearance.fontSize"
        @update:model-value="setAppearance({ fontSize: $event })"
      />
      <ChoiceGroup
        v-bind="messages.motion"
        :model-value="appearance.motion"
        @update:model-value="setAppearance({ motion: $event })"
      />
    </DialogContent>
  </Dialog>
</template>
