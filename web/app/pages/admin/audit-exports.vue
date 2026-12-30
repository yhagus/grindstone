<script setup lang="ts">
import { fileExportMessages } from "~/messages/fileExports";

definePageMeta({ layout: "administrator", dashboard: "administrator" });

const messages = useMessages(fileExportMessages);
useHead({ title: () => messages.value.audit });
</script>

<template>
  <div class="max-w-3xl space-y-6">
    <PageHeading :title="messages.audit" :detail="messages.events" />
    <FileExports source="audit" />
  </div>
</template>
