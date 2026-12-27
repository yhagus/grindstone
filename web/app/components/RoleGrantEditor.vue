<script setup lang="ts">
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** Chooses what a role permits from the catalog. `stored` holds the grants that the role has at the API. */
const props = defineProps<{ catalog: CatalogPermission[]; stored: WorkspaceGrant[] }>();
const grants = defineModel<WorkspaceGrant[]>({ required: true });

const messages = useMessages(workspaceRoleMessages);
const { nameOf, groupOf } = usePermissionTexts();
const idPrefix = useId();
const search = ref("");

const words = computed(() => search.value.toLocaleLowerCase().split(/\s+/).filter(Boolean));
const results = computed(() =>
  props.catalog.filter(({ name, group }) => {
    const text = `${groupOf(group)} ${nameOf(name)}`.toLocaleLowerCase();
    return words.value.every((word) => text.includes(word));
  }),
);
const groups = computed(() => [...Map.groupBy(results.value, ({ group }) => group)]);

function grantsOf(all: WorkspaceGrant[], { name }: CatalogPermission): WorkspaceGrant[] {
  return all.filter(({ permission }) => permission === name);
}

function isSelected(permission: CatalogPermission): boolean {
  return grantsOf(grants.value, permission).length > 0;
}

function withoutPermissions(permissions: CatalogPermission[]): WorkspaceGrant[] {
  return grants.value.filter((grant) => !permissions.some(({ name }) => name === grant.permission));
}

/** Keeps the order of the grants of the permission, so that the fields for them stay in place. */
function replaceGrants(permission: CatalogPermission, replacement: WorkspaceGrant[]): void {
  grants.value = [...withoutPermissions([permission]), ...replacement];
}

/** Leaves the limits of what is selected already, and what is not available yet. */
function select(permissions: CatalogPermission[]): void {
  const added = permissions
    .filter((permission) => canBeAdded(permission) && !isSelected(permission))
    .flatMap((permission) => startingGrants(permission, grantsOf(props.stored, permission)));
  grants.value = [...grants.value, ...added];
}

function clear(permissions: CatalogPermission[]): void {
  grants.value = withoutPermissions(permissions);
}
</script>

<template>
  <div class="space-y-6">
    <div class="space-y-3">
      <!-- Enter would save the role. -->
      <TextField
        v-model="search"
        type="search"
        :label="messages.editor.search"
        class="max-w-sm"
        autocapitalize="none"
        spellcheck="false"
        @keydown.enter.prevent
      />
      <div v-if="words.length > 0" class="flex flex-wrap items-center gap-2">
        <p role="status" class="me-2 text-sm">
          {{
            results.length > 0 ? messages.editor.results(results.length) : messages.editor.noResults
          }}
        </p>
        <template v-if="results.length > 0">
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="select(results)"
          >
            {{ messages.editor.selectResults }}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="clear(results)"
          >
            {{ messages.editor.clearResults }}
          </Button>
        </template>
      </div>
    </div>

    <section
      v-for="[group, permissions] in groups"
      :key="group"
      :aria-labelledby="`${idPrefix}-${group}`"
      class="space-y-2"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-baseline gap-x-3">
          <h3 :id="`${idPrefix}-${group}`" class="font-medium">{{ groupOf(group) }}</h3>
          <p class="text-sm text-muted-foreground">
            {{
              messages.editor.selected(permissions.filter(isSelected).length, permissions.length)
            }}
          </p>
        </div>
        <div class="flex gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-label="`${messages.editor.selectAll}: ${groupOf(group)}`"
            :aria-disabled="!permissions.some((each) => canBeAdded(each) && !isSelected(each))"
            @click="select(permissions)"
          >
            {{ messages.editor.selectAll }}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-label="`${messages.editor.clear}: ${groupOf(group)}`"
            :aria-disabled="!permissions.some(isSelected)"
            @click="clear(permissions)"
          >
            {{ messages.editor.clear }}
          </Button>
        </div>
      </div>
      <div class="divide-y border-y">
        <template v-for="permission in permissions" :key="permission.name">
          <RoleTransitionOption
            v-if="permission.target === 'REQUIRED'"
            :permission="permission"
            :model-value="grantsOf(grants, permission)"
            @update:model-value="replaceGrants(permission, $event)"
          />
          <RoleGrantOption
            v-else
            :permission="permission"
            :stored="grantsOf(stored, permission)"
            :model-value="grantsOf(grants, permission)"
            @update:model-value="replaceGrants(permission, $event)"
          />
        </template>
      </div>
    </section>
  </div>
</template>
