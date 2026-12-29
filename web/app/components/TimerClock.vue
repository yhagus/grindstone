<script setup lang="ts">
/** The time that an entry has measured, such as 1:05:09. It ticks while the timer runs. */
const props = defineProps<{ entry: TimeEntry }>();

const now = useTimerClock();
const seconds = computed(() => readElapsedSeconds(props.entry, now.value));
</script>

<template>
  <span role="timer" class="tabular-nums">{{ writeClock(seconds) }}</span>
</template>
