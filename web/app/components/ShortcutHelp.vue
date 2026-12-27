<script setup lang="ts">
import { commandMessages } from "~/messages/commands";
import { preferenceMessages } from "~/messages/preferences";

/** The help for the keyboard: which keys run which of `commands`. */
const props = defineProps<{ commands: Command[] }>();

const { preferences } = usePreferences();
const messages = useMessages(commandMessages);
const preferenceTexts = useMessages(preferenceMessages);
const { showDialog, useDialogModel, returnFocus } = useFrameDialogs();

const isOpen = useDialogModel("shortcuts");
const shortcuts = computed(() => [
  { label: messages.value.open, keys: nameModifiedPress(COMMANDS_KEY) },
  ...props.commands.flatMap((command) => {
    const keys = nameKeys(command);
    return keys.length > 0 ? [{ label: command.label, keys }] : [];
  }),
]);
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent @close-auto-focus="returnFocus">
      <div class="space-y-2">
        <DialogTitle>{{ messages.shortcuts.title }}</DialogTitle>
        <DialogDescription>
          {{ preferences.singleKeyShortcuts ? messages.shortcuts.detail : messages.shortcuts.off }}
        </DialogDescription>
      </div>
      <dl class="divide-y border-y text-sm">
        <div
          v-for="{ label, keys } in shortcuts"
          :key="label"
          class="flex items-center justify-between gap-4 py-2.5"
        >
          <dt>{{ label }}</dt>
          <dd class="flex"><KeyNames :keys="keys" /></dd>
        </div>
      </dl>
      <Button
        v-if="!preferences.singleKeyShortcuts"
        variant="outline"
        class="touch-target justify-self-start"
        @click="showDialog('preferences')"
      >
        {{ preferenceTexts.title }}
      </Button>
    </DialogContent>
  </Dialog>
</template>
