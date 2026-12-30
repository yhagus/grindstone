<script setup lang="ts">
import { Download } from "@lucide/vue";

import { fileExportMessages } from "~/messages/fileExports";

defineProps<{ workspaceId: string; query: WorkItemQuery }>();
const messages = useMessages(fileExportMessages);
</script>

<template>
  <Dialog>
    <DialogTrigger
      class="inline-flex h-6 touch-target items-center gap-1 rounded-2xl px-[6px] text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground"
    >
      <Download class="size-4" aria-hidden="true" />
      {{ messages.items }}
    </DialogTrigger>
    <DialogContent>
      <div class="space-y-1">
        <DialogTitle>{{ messages.items }}</DialogTitle>
        <DialogDescription>{{ messages.selection }}</DialogDescription>
      </div>
      <FileExports :source="{ workspaceId, query }" />
    </DialogContent>
  </Dialog>
</template>
