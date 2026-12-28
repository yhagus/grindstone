<script setup lang="ts">
import { ChevronDown } from "@lucide/vue";

/**
 * A part of the open work item that the user can fold, which their account remembers. The content stays on
 * the page while it is folded, with everything that the user typed. `useSectionReveal()` opens it from
 * inside, and `reveal()` from around it, without changing what is remembered.
 */
const props = defineProps<{ workspaceId: string; name: WorkItemSectionName; title: string }>();
defineSlots<{ default(): unknown }>();

const titleId = useId();
const contentId = useId();
const { display, changeDisplay } = useWorkItemDisplay(props.workspaceId);

const isRevealed = ref(false);
const isOpen = computed(
  () => isRevealed.value || !display.value.collapsedSections.includes(props.name),
);

/** Opens the section, and ends once its content can take the focus. */
async function reveal(): Promise<void> {
  isRevealed.value = true;
  await nextTick();
}
provideSectionReveal(reveal);
defineExpose({ reveal });

function toggle(): void {
  const others = display.value.collapsedSections.filter((name) => name !== props.name);
  const collapsedSections = isOpen.value ? [...others, props.name] : others;
  isRevealed.value = false;
  changeDisplay({ collapsedSections });
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">
      <button
        type="button"
        class="flex touch-target w-full items-center gap-2 rounded-sm text-left"
        :aria-expanded="isOpen"
        :aria-controls="contentId"
        @click="toggle"
      >
        <ChevronDown
          aria-hidden="true"
          class="size-5 shrink-0 text-muted-foreground"
          :class="{ '-rotate-90': !isOpen }"
        />
        {{ title }}
      </button>
    </h2>
    <div v-show="isOpen" :id="contentId" class="space-y-4"><slot /></div>
  </section>
</template>
