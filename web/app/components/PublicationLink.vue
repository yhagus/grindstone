<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** The public link of something, to copy and hand on. */
const props = defineProps<{ link: string }>();

const messages = useMessages(publicationMessages);
const copyResult = ref<"copied" | "notCopied">();
const id = useId();
const container = useTemplateRef("container");

async function handleCopy(): Promise<void> {
  copyResult.value = undefined;
  try {
    // Browsers leave `clipboard` out on plain HTTP, except on localhost. That throws here too.
    await navigator.clipboard.writeText(props.link);
    copyResult.value = "copied";
  } catch {
    // Focusing the field selects the whole link.
    container.value?.querySelector("input")?.focus();
    copyResult.value = "notCopied";
  }
}

function selectAll(event: FocusEvent): void {
  if (event.target instanceof HTMLInputElement) event.target.select();
}
</script>

<template>
  <div ref="container" class="space-y-2">
    <Label :for="id">{{ messages.link.label }}</Label>
    <div class="flex flex-wrap gap-2">
      <Input :id="id" :model-value="link" readonly class="min-w-40 flex-1" @focus="selectAll" />
      <Button type="button" variant="outline" class="touch-target" @click="handleCopy">
        {{ messages.link.copy }}
      </Button>
    </div>
    <p role="status" class="text-sm">{{ copyResult && messages.link[copyResult] }}</p>
  </div>
</template>
