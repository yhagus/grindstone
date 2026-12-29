<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { automationMessages } from "~/messages/automations";

/**
 * What the automation identity of a rule may do. `missing` are the permissions that the rule needs for what it
 * does, which one button adds. `error` says why the API refused the permissions.
 */
const props = defineProps<{
  missing: readonly WorkspaceGrant[];
  describeGrant: (grant: WorkspaceGrant) => string;
  error?: string;
}>();
const grants = defineModel<WorkspaceGrant[]>({ required: true });

const messages = useMessages(automationMessages);
const errorText = useTemplateRef("errorText");
const notice = useTemplateRef("notice");
const wasCompleted = ref(false);

function grantsOf({ name }: CatalogPermission): WorkspaceGrant[] {
  return grants.value.filter(({ permission }) => permission === name);
}

function replaceGrants({ name }: CatalogPermission, replacement: WorkspaceGrant[]): void {
  wasCompleted.value = false;
  const others = grants.value.filter(({ permission }) => permission !== name);
  grants.value = arrangeGrants([...others, ...replacement]);
}

// It is about all of them, so there is no field to lead to.
watch(
  () => props.error,
  async (error) => {
    await nextTick();
    const isOtherMarked = errorText.value?.closest("form")?.querySelector("[aria-invalid='true']");
    if (error && !isOtherMarked) errorText.value?.focus();
  },
);

async function addMissing(): Promise<void> {
  grants.value = arrangeGrants([...grants.value, ...props.missing]);
  wasCompleted.value = true;
  await nextTick();
  // The button that had the focus is gone.
  notice.value?.focus();
}
</script>

<template>
  <div class="space-y-4">
    <p v-if="error" ref="errorText" tabindex="-1" class="text-sm text-destructive outline-none">
      {{ error }}
    </p>
    <Alert v-if="missing.length > 0" variant="warning" role="status">
      <TriangleAlert aria-hidden="true" />
      <AlertDescription class="space-y-2">
        <p>{{ messages.fields.grants.missing }}</p>
        <ul class="list-disc ps-5">
          <li v-for="grant in missing" :key="`${grant.permission}:${grant.target}`">
            {{ describeGrant(grant) }}
          </li>
        </ul>
        <Button type="button" variant="outline" size="sm" class="touch-target" @click="addMissing">
          {{ messages.fields.grants.addMissing }}
        </Button>
      </AlertDescription>
    </Alert>
    <p v-else-if="wasCompleted" ref="notice" role="status" tabindex="-1" class="text-sm">
      {{ messages.fields.grants.added }}
    </p>
    <div class="divide-y border-y">
      <RoleGrantOption
        v-for="permission in AUTOMATION_PERMISSIONS"
        :key="permission.name"
        :permission="permission"
        :stored="[]"
        :model-value="grantsOf(permission)"
        @update:model-value="replaceGrants(permission, $event)"
      />
    </div>
  </div>
</template>
