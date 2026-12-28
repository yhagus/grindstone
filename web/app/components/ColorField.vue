<script setup lang="ts">
import { commonMessages } from "~/messages/common";

/**
 * Chooses a color with the picker of the browser or by its code, such as #30a46c. What the user types
 * may not be a whole color yet, which `isColor()` tells. `error` replaces `hint`.
 */
const props = defineProps<{ label: string; name: string; hint?: string; error?: string }>();
const color = defineModel<string>({ required: true });

/** What the picker shows while the code is no color. It has no empty state. */
const UNKNOWN_COLOR = "#000000";

const messages = useMessages(commonMessages);
const id = useId();
const noteId = `${id}-note`;
const note = computed(() => props.error ?? props.hint);

const picked = computed({
  get: () => (isColor(color.value) ? color.value : UNKNOWN_COLOR),
  set: (choice) => {
    color.value = choice;
  },
});

function handleCode(code: string | number): void {
  color.value = String(code).trim().toLowerCase();
}
</script>

<template>
  <div class="space-y-2">
    <Label :for="id">{{ label }}</Label>
    <div class="flex items-center gap-2">
      <input
        v-model="picked"
        type="color"
        :list="`${id}-palette`"
        :aria-label="messages.chooseColor"
        class="h-7 touch-target w-12 shrink-0 cursor-pointer rounded-md border border-input bg-background p-1"
      />
      <datalist :id="`${id}-palette`">
        <option v-for="value in STATUS_COLORS" :key="value" :value="value" />
      </datalist>
      <Input
        :id="id"
        :model-value="color"
        :name="name"
        class="max-w-32"
        autocomplete="off"
        autocapitalize="none"
        spellcheck="false"
        :aria-invalid="Boolean(error)"
        :aria-describedby="note ? noteId : undefined"
        @update:model-value="handleCode"
      />
    </div>
    <p
      v-if="note"
      :id="noteId"
      class="text-sm"
      :class="error ? 'text-destructive' : 'text-muted-foreground'"
    >
      {{ note }}
    </p>
  </div>
</template>
