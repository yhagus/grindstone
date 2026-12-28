<script setup lang="ts">
/** The model changes when the form is submitted, not with every key. */
defineProps<{ label: string; submit: string }>();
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
  <form role="search" class="flex flex-wrap items-end gap-3" @submit.prevent="handleSubmit">
    <TextField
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
