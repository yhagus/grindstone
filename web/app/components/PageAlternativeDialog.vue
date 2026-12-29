<script setup lang="ts">
import { pageContentMessages } from "~/messages/pageContent";

/** Asks what an image or video shows, in words. `text` is what the author wrote before. */
const props = defineProps<{ text: string | undefined }>();
const isOpen = defineModel<boolean>("open", { required: true });
const emit = defineEmits<{ apply: [text: string] }>();

const messages = useMessages(pageContentMessages);
const typed = ref("");
watch(isOpen, (isOpening) => {
  if (isOpening) typed.value = props.text ?? "";
});

function apply(): void {
  emit("apply", typed.value.trim());
  isOpen.value = false;
}
</script>

<template>
  <Dialog v-model:open="isOpen">
    <DialogContent>
      <div class="space-y-2">
        <DialogTitle>{{ messages.alternative.title }}</DialogTitle>
        <DialogDescription>{{ messages.alternative.detail }}</DialogDescription>
      </div>
      <form class="space-y-5" @submit.prevent="apply">
        <TextField v-model="typed" :label="messages.alternative.label" autocomplete="off" />
        <Button type="submit" class="touch-target">{{ messages.alternative.submit }}</Button>
      </form>
    </DialogContent>
  </Dialog>
</template>
