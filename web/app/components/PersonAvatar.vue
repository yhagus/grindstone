<script setup lang="ts">
/** The initials of somebody on their color. The name has to stand beside it, or be its label. */
const props = defineProps<{
  name: string;
  /** Dark enough for white text. */
  color: string;
}>();

const initials = computed(() => {
  const words = props.name.trim().split(/\s+/);
  const [first = "", last = ""] = [words[0], words.length > 1 ? words.at(-1) : ""];
  // A letter can take more than one code unit.
  return [first, last]
    .map((word) => [...word][0] ?? "")
    .join("")
    .toLocaleUpperCase();
});
</script>

<template>
  <span
    aria-hidden="true"
    class="inline-flex size-6 shrink-0 items-center justify-center rounded-full text-[10px] font-semibold text-white select-none"
    :style="{ backgroundColor: color }"
  >
    {{ initials }}
  </span>
</template>
