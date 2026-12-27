<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";

/** The model changes when the form is submitted, not with every key. */
const search = defineModel<string>({ required: true });

const messages = useMessages(accessManagementMessages);
const text = ref(search.value);

function handleSubmit(): void {
  search.value = text.value.trim();
}
</script>

<template>
  <form role="search" class="flex flex-wrap items-end gap-3" @submit.prevent="handleSubmit">
    <TextField
      v-model="text"
      type="search"
      :label="messages.search.label"
      class="w-full sm:w-72"
      autocapitalize="none"
      spellcheck="false"
    />
    <Button type="submit" variant="outline">{{ messages.search.submit }}</Button>
  </form>
</template>
