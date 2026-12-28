<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { cycleMessages } from "~/messages/cycles";

/** Starts a planned cycle after a question, because nobody can undo it. */
const props = defineProps<{ name: string; start: () => Promise<void> }>();

const messages = useMessages(cycleMessages);
const questionId = useId();
const trigger = useTemplateRef("trigger");
const panel = useTemplateRef("panel");
const { isOpen, open, close } = useInlinePanel(panel, trigger, (opened) => opened.focus());

const { isSubmitting, error, submit } = useFormSubmission(() => props.start());

async function handleOpen(): Promise<void> {
  error.value = undefined;
  await open();
}
</script>

<template>
  <div
    v-if="isOpen"
    ref="panel"
    role="group"
    tabindex="-1"
    :aria-labelledby="questionId"
    class="w-full max-w-xl space-y-3 rounded-md border p-3 text-sm outline-none"
  >
    <p :id="questionId" class="font-medium wrap-anywhere">{{ messages.start.question(name) }}</p>
    <p class="text-muted-foreground">{{ messages.start.detail }}</p>
    <CycleRefusal v-if="error" :error="error" />
    <form class="flex flex-wrap gap-2" @submit.prevent="submit">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.start.submitting : messages.start.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="close">
        {{ messages.start.cancel }}
      </Button>
    </form>
  </div>
  <button
    v-else
    ref="trigger"
    type="button"
    :class="buttonVariants({ size: 'sm', class: 'touch-target' })"
    @click="handleOpen"
  >
    {{ messages.start.open }}
  </button>
</template>
