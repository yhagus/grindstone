<script setup lang="ts">
import { workspaceMessages } from "~/messages/workspaces";

/** The name and address of a workspace, for the forms that create or change one. */
defineProps<{ nameError?: string; addressError?: string }>();
const name = defineModel<string>("name", { required: true });
const slug = defineModel<string>("slug", { required: true });

const messages = useMessages(workspaceMessages);
</script>

<template>
  <TextField
    v-model="name"
    :label="messages.fields.name"
    name="name"
    autocomplete="off"
    :error="nameError"
  />
  <TextField
    v-model="slug"
    :label="messages.fields.address"
    name="slug"
    autocomplete="off"
    autocapitalize="none"
    spellcheck="false"
    :hint="messages.fields.addressHint"
    :error="addressError"
  />
</template>
