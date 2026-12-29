<script setup lang="ts">
/** Adds the next page to a list above it. A page that did not come is explained, and the button tries again. */
const props = defineProps<{ label: string; load: () => Promise<void> }>();

const { describeApiError } = useApiErrorMessages();
const isLoading = ref(false);
const problem = shallowRef<unknown>();

async function handleClick(): Promise<void> {
  if (isLoading.value) return;
  isLoading.value = true;
  problem.value = undefined;
  try {
    await props.load();
  } catch (error) {
    problem.value = error;
  } finally {
    isLoading.value = false;
  }
}
</script>

<template>
  <div class="space-y-2">
    <p v-if="problem" role="alert" class="text-sm text-destructive">
      {{ describeApiError(problem) }}
    </p>
    <Button
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isLoading"
      @click="handleClick"
    >
      {{ label }}
    </Button>
  </div>
</template>
