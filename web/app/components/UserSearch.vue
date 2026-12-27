<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";

/** Finds users. The model changes when the form is submitted, not with every key. */
const search = defineModel<string>({ required: true });

const messages = useMessages(accessManagementMessages);
</script>

<template>
  <SearchForm v-model="search" :label="messages.search.label" :submit="messages.search.submit" />
</template>
