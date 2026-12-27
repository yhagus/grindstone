<script setup lang="ts">
/** What `grants` permit, by group and with their limits. `empty` is shown when that is nothing. */
const props = defineProps<{
  grants: WorkspaceGrant[];
  catalog: CatalogPermission[];
  empty: string;
}>();

const { nameOf, groupOf, unavailabilityOf } = usePermissionTexts();

const groups = computed(() => {
  const granted = props.catalog
    .map((permission) => ({
      permission,
      grants: props.grants.filter((grant) => grant.permission === permission.name),
    }))
    .filter(({ grants }) => grants.length > 0);
  return [...Map.groupBy(granted, ({ permission }) => permission.group)];
});
</script>

<template>
  <p v-if="groups.length === 0">{{ empty }}</p>
  <div v-else class="space-y-6">
    <section v-for="[group, permissions] in groups" :key="group" class="space-y-2">
      <h3 class="font-medium">{{ groupOf(group) }}</h3>
      <ul class="divide-y border-y text-sm">
        <li
          v-for="{ permission, grants: granted } in permissions"
          :key="permission.name"
          class="space-y-1 py-2"
        >
          <div class="flex flex-wrap items-center justify-between gap-x-4">
            <p>{{ nameOf(permission.name) }}</p>
            <p v-if="unavailabilityOf(permission)" class="text-xs text-muted-foreground">
              {{ unavailabilityOf(permission) }}
            </p>
          </div>
          <TransitionGrantList v-if="permission.target === 'REQUIRED'" :grants="granted" />
          <RoleGrantLimits v-else :grants="granted" :permission="permission" />
        </li>
      </ul>
    </section>
  </div>
</template>
