<script setup lang="ts">
import { commandMessages } from "~/messages/commands";
import { pagePassageMessages } from "~/messages/pagePassages";
import { preferenceMessages } from "~/messages/preferences";

/** The help for the keyboard: which keys run which of `commands`. */
const props = defineProps<{ commands: Command[] }>();

const { preferences } = usePreferences();
const messages = useMessages(commandMessages);
const passageTexts = useMessages(pagePassageMessages);
const preferenceTexts = useMessages(preferenceMessages);
const { showDialog, useDialogModel, returnFocus } = useFrameDialogs();

/** Pages belong to workspaces. The administration has none. */
const openWorkspace = useOpenWorkspace();
const hasWorkspace = computed(() => openWorkspace.value !== undefined);
const isOpen = useDialogModel("shortcuts");
const shortcuts = computed(() => [
  { label: messages.value.open, keys: nameModifiedPress(COMMANDS_KEY) },
  ...props.commands.flatMap((command) => {
    const keys = nameKeys(command);
    return keys.length > 0 ? [{ label: command.label, keys }] : [];
  }),
]);
const pageShortcuts = computed(() => {
  const { comment, createItem, menu, tools } = passageTexts.value.shortcuts;
  return [
    { label: comment, keys: namePassageKeys("comment") },
    { label: createItem, keys: namePassageKeys("createItem") },
    { label: menu, keys: namePassageKeys("menu") },
    { label: tools, keys: ["Alt", "F10"] },
  ];
});
const groups = computed(() => [
  { shortcuts: shortcuts.value },
  ...(hasWorkspace.value
    ? [{ title: passageTexts.value.shortcuts.title, shortcuts: pageShortcuts.value }]
    : []),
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
      <section v-for="{ title, shortcuts: listed } in groups" :key="title ?? ''" class="space-y-2">
        <h3 v-if="title" class="text-sm font-semibold">{{ title }}</h3>
        <dl class="divide-y border-y text-sm">
          <div
            v-for="{ label, keys } in listed"
            :key="label"
            class="flex items-center justify-between gap-4 py-2.5"
          >
            <dt>{{ label }}</dt>
            <dd class="flex"><KeyNames :keys="keys" /></dd>
          </div>
        </dl>
      </section>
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
