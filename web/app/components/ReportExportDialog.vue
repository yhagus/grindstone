<script setup lang="ts">
import { Download } from "@lucide/vue";

import { reportExportMessages } from "~/messages/reportExports";

defineProps<{ workspaceId: string; report: ReportExportSource; name: string }>();
const messages = useMessages(reportExportMessages);
</script>

<template>
  <Dialog>
    <DialogTrigger
      class="inline-flex h-6 touch-target items-center gap-1 rounded-2xl px-[6px] text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground"
    >
      <Download class="size-4" aria-hidden="true" />
      {{ messages.title }}
    </DialogTrigger>
    <DialogContent>
      <div class="space-y-1">
        <DialogTitle>{{ messages.title }}</DialogTitle>
        <p class="text-sm font-medium wrap-anywhere">{{ name }}</p>
        <DialogDescription>{{ messages.private }}</DialogDescription>
      </div>
      <FileExports :source="{ workspaceId, report }" />
    </DialogContent>
  </Dialog>
</template>
