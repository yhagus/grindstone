<script setup lang="ts">
/** The model changes when the form is submitted, not with every key. */
defineProps<{ label: string; submit: string; compact?: boolean }>();
const search = defineModel<string>({ required: true });

const text = ref(search.value);
watch(search, (current) => {
  text.value = current;
});

function handleSubmit(): void {
  search.value = text.value.trim();
}
</script>

<template>
  <form role="search" class="flex flex-wrap items-end gap-2" @submit.prevent="handleSubmit">
    <Input
      v-if="compact"
      v-model="text"
      type="search"
      :aria-label="label"
      :placeholder="label"
      class="touch-target w-44 max-w-full rounded-full border-0 px-3 shadow-rest"
      autocapitalize="none"
      spellcheck="false"
    />
    <TextField
      v-else
      v-model="text"
      type="search"
      :label="label"
      class="w-full sm:w-72"
      autocapitalize="none"
      spellcheck="false"
    />
    <Button type="submit" variant="outline" class="touch-target">{{ submit }}</Button>
  </form>
</template>
