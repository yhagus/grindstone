<script setup lang="ts">
/** Who a row of a list is about. */
defineProps<{ user: { name: string; email: string } }>();
</script>

<template>
  <div class="wrap-anywhere">
    <p class="font-medium">{{ user.name }}</p>
    <p class="text-sm text-muted-foreground">{{ user.email }}</p>
  </div>
</template>
