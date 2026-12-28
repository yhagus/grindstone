<script setup lang="ts">
function columnTone(status: WorkItem["status"]) {
  if (status.effect === "not_started")
    return { "--status": "var(--muted-foreground)", "--tint": "10%" };
  // A pale or very dark custom fill cannot also serve as text on its tint.
  const luminance = colorLuminance(status.color);
  const lightCount = luminance <= 0.15 ? status.color : "var(--foreground)";
  const darkCount = luminance >= 0.28 ? status.color : "var(--foreground)";
  const yellow = status.color === STATUS_COLORS.yellow;
  return {
    "--status": status.color,
    "--tint": yellow ? "15%" : "5%",
    "--count": yellow
      ? "var(--warning-text)"
      : status.color === STATUS_COLORS.green
        ? "var(--success-text)"
        : `light-dark(${lightCount}, ${darkCount})`,
  };
}

defineProps<{
  items: readonly WorkItem[];
  columns?: { id: string; status: WorkItem["status"]; items: WorkItem[] }[];
}>();
defineSlots<{ default?(row: { item: WorkItem }): unknown }>();
</script>

<template>
  <div v-if="columns" class="flex items-start gap-2 overflow-x-auto pb-4">
    <section
      v-for="column in columns"
      :key="column.id"
      :aria-label="column.status.name"
      :style="columnTone(column.status)"
      class="w-[264px] shrink-0 rounded-t-2xl rounded-b-lg bg-[color-mix(in_srgb,var(--status)_var(--tint),var(--background))] px-2"
    >
      <h3 class="flex min-h-10 items-center gap-2 py-2 text-xs font-medium">
        <WorkItemStatus :status="column.status" />
        <span class="text-[color:var(--count,var(--status))] tabular-nums">{{
          column.items.length
        }}</span>
      </h3>
      <ul class="space-y-2 pb-2 empty:hidden">
        <li
          v-for="item in column.items"
          :key="item.id"
          class="min-h-10 rounded-xl bg-card p-3 shadow-rest transition-shadow hover:shadow-raised has-aria-[current=true]:ring-1 has-aria-[current=true]:ring-primary"
        >
          <slot :item="item" />
        </li>
      </ul>
    </section>
  </div>
  <ul v-else class="divide-y border-y">
    <li v-for="item in items" :key="item.id" class="py-2 hover:bg-accent"><slot :item="item" /></li>
  </ul>
</template>
