<script setup lang="ts">
/**
 * The list beside the cursor of the editor, for something to put into the text. The focus stays in the
 * editor, which passes its keys to `handleKey()` and names the option in `activeOptionId`.
 */
const props = defineProps<{
  title: string;
  options: readonly RichTextOption[];
  /** What to say while there are no options. */
  notice: string;
}>();
const emit = defineEmits<{ choose: [option: RichTextOption] }>();
const activeOptionId = defineModel<string>("activeOptionId");

const id = useId();
const list = useTemplateRef("list");
const activeIndex = ref(0);

function toOptionId(index: number): string {
  return `${id}-${index}`;
}

watch(
  () => props.options,
  () => {
    activeIndex.value = 0;
  },
);
watch(
  [activeIndex, () => props.options.length],
  async ([index, count]) => {
    activeOptionId.value = count > 0 ? toOptionId(index) : undefined;
    await nextTick();
    list.value?.children[index]?.scrollIntoView({ block: "nearest" });
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  activeOptionId.value = undefined;
});

/** Whether the key was for the list. */
function handleKey(key: string): boolean {
  const count = props.options.length;
  const chosen = props.options[activeIndex.value];
  if (!chosen) return false;
  if (key === "Enter" || key === "Tab") emit("choose", chosen);
  else if (key === "ArrowDown") activeIndex.value = (activeIndex.value + 1) % count;
  else if (key === "ArrowUp") activeIndex.value = (activeIndex.value + count - 1) % count;
  else return false;
  return true;
}
defineExpose({ handleKey });
</script>

<template>
  <!-- A press leaves the focus in the editor. -->
  <div
    class="menu-surface w-64 max-w-full rounded-2xl bg-popover py-2 text-sm text-popover-foreground shadow-menu"
    @mousedown.prevent
  >
    <p v-if="options.length === 0" role="status" class="px-3 py-1 text-muted-foreground">
      {{ notice }}
    </p>
    <ul v-else ref="list" role="listbox" :aria-label="title" class="max-h-56 overflow-y-auto">
      <li
        v-for="(option, index) in options"
        :id="toOptionId(index)"
        :key="option.id"
        role="option"
        :aria-selected="index === activeIndex"
        class="flex touch-target cursor-pointer flex-col justify-center px-3 py-1 wrap-anywhere hover:bg-accent aria-selected:bg-secondary"
        @click="emit('choose', option)"
      >
        <span>{{ option.name }}</span>
        <span v-if="option.detail" class="text-xs text-muted-foreground">{{ option.detail }}</span>
      </li>
    </ul>
  </div>
</template>
