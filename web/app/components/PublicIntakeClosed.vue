<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { publicFormMessages } from "~/messages/publicForms";

/**
 * Takes the place of a published form that was closed while somebody filled it in. What they entered stays, to be copied.
 * `isUncertain` says that the request may have arrived before.
 */
const props = defineProps<{
  entries: readonly { label: string; text: string }[];
  isUncertain: boolean;
}>();

const messages = useMessages(publicFormMessages);
const heading = useTemplateRef("heading");
const input = useTemplateRef("input");
const inputTitleId = useId();
const copyResult = ref<"copied" | "notCopied">();

async function handleCopy(): Promise<void> {
  copyResult.value = undefined;
  try {
    // Browsers leave `clipboard` out on plain HTTP, except on localhost. That throws here too.
    const paragraphs = props.entries.map(({ label, text }) => `${label}\n${text}`);
    await navigator.clipboard.writeText(paragraphs.join("\n\n"));
    copyResult.value = "copied";
  } catch {
    if (input.value) getSelection()?.selectAllChildren(input.value);
    copyResult.value = "notCopied";
  }
}

// The button that sent the request is gone.
onMounted(() => heading.value?.focus());
</script>

<template>
  <div class="max-w-xl space-y-6">
    <Alert variant="warning">
      <CircleAlert aria-hidden="true" />
      <AlertTitle class="line-clamp-none">
        <h2 ref="heading" tabindex="-1" class="outline-none">{{ messages.closed.title }}</h2>
      </AlertTitle>
      <AlertDescription>
        {{ isUncertain ? messages.closed.uncertain : messages.closed.detail }}
      </AlertDescription>
    </Alert>
    <section v-if="entries.length > 0" :aria-labelledby="inputTitleId" class="space-y-4 text-sm">
      <h2 :id="inputTitleId" class="text-xl font-semibold">{{ messages.closed.input }}</h2>
      <dl ref="input" class="space-y-4">
        <div v-for="({ label, text }, index) in entries" :key="index" class="space-y-1">
          <dt class="font-medium wrap-anywhere">{{ label }}</dt>
          <dd class="leading-normal wrap-anywhere whitespace-pre-line">{{ text }}</dd>
        </div>
      </dl>
      <Button type="button" variant="outline" class="touch-target" @click="handleCopy">
        {{ messages.closed.copy }}
      </Button>
      <p role="status">{{ copyResult && messages.closed[copyResult] }}</p>
    </section>
  </div>
</template>
