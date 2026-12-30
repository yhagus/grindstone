<script setup lang="ts">
/** A triage status with its color, its name, and an icon for what it means whatever it is called. */
defineProps<{ status: Pick<RequestStatus, "kind" | "name" | "color"> }>();
</script>

<template>
  <span
    class="inline-flex min-h-5 max-w-full items-center gap-1.5 rounded-sm bg-secondary px-[6px] py-0.5 text-xs font-medium text-foreground"
  >
    <ColorMark :color="status.color" />
    <component :is="TRIAGE_ICONS[status.kind]" aria-hidden="true" class="size-4 shrink-0" />
    <span class="min-w-0 wrap-anywhere">{{ status.name }}</span>
  </span>
</template>
