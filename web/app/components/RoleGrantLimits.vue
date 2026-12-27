<script setup lang="ts">
/** The limits of the grants of one permission, a line for each. Nothing when it can have none. */
const props = defineProps<{ grants: WorkspaceGrant[]; permission: CatalogPermission }>();

const { limitsOf } = usePermissionTexts();
const lines = computed(() =>
  props.grants.map((grant) => limitsOf(grant, props.permission)).filter(Boolean),
);
</script>

<template>
  <ul v-if="lines.length > 0" class="space-y-1 text-sm text-muted-foreground">
    <li v-for="line in lines" :key="line" class="wrap-anywhere">{{ line }}</li>
  </ul>
</template>
