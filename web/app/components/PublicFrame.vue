<script setup lang="ts">
import { commonMessages } from "~/messages/common";
import { publicationMessages } from "~/messages/publications";

/**
 * What everybody with a public link sees before or in place of the content, which is in the slot. Search engines are
 * asked to leave the page out.
 */
const props = defineProps<{
  /** The title of the content. `undefined` until it is loaded. */
  title: string | undefined;
  failure: PublicReadingFailure | undefined;
}>();
const emit = defineEmits<{ retry: [] }>();
defineSlots<{ default(): unknown }>();

const common = useMessages(commonMessages);
const messages = useMessages(publicationMessages);
const heading = useTemplateRef("heading");

const problem = computed(() => props.failure && messages.value.reading[props.failure]);
useHead({
  title: () => problem.value?.title ?? props.title ?? messages.value.reading.loading,
  meta: [{ name: "robots", content: "noindex, nofollow" }],
});

let isRetrying = false;
function handleRetry(): void {
  isRetrying = true;
  emit("retry");
}
/** For content that turned out to be out of date. The reader continues at what there is now. */
defineExpose({ readAgain: handleRetry });

/** The button is gone while the answer is on its way, so whoever pressed it continues at the outcome. */
watch(heading, (shown) => {
  if (!shown || !isRetrying) return;
  isRetrying = false;
  shown.focus();
});
</script>

<template>
  <div v-if="problem" class="space-y-4">
    <h1 ref="heading" tabindex="-1" class="text-3xl font-semibold tracking-tight outline-none">
      {{ problem.title }}
    </h1>
    <p class="text-lg text-muted-foreground">{{ problem.detail }}</p>
    <Button v-if="failure !== 'notFound'" size="lg" class="touch-target" @click="handleRetry">
      {{ common.tryAgain }}
    </Button>
  </div>
  <article v-else-if="title !== undefined" class="space-y-6">
    <h1
      ref="heading"
      tabindex="-1"
      class="text-3xl font-semibold tracking-tight wrap-anywhere outline-none"
    >
      {{ title }}
    </h1>
    <slot />
  </article>
  <p v-else role="status" class="text-muted-foreground">{{ messages.reading.loading }}</p>
</template>
