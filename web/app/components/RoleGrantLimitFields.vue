<script setup lang="ts">
import { workspacePermissionMessages } from "~/messages/workspacePermissions";
import { workspaceRoleMessages } from "~/messages/workspaceRoles";

/** Chooses which work items one grant covers and, for a permission about fields, which field. */
const props = defineProps<{ permission: CatalogPermission }>();
const grant = defineModel<WorkspaceGrant>({ required: true });
defineSlots<{ default?(): unknown }>();

const messages = useMessages(workspaceRoleMessages);
const texts = useMessages(workspacePermissionMessages);
const { nameOf } = usePermissionTexts();
const conditionId = useId();
const fieldId = useId();

const condition = computed({
  get: () => grant.value.condition,
  set: (chosen) => {
    grant.value = { ...grant.value, condition: chosen };
  },
});
const fieldChoice = computed({
  get: () => (grant.value.target === "" ? "every" : "one"),
  set: (choice) => {
    grant.value = { ...grant.value, target: choice === "every" ? "" : UNNAMED_FIELD };
  },
});
const fieldKey = computed({
  get: () => grant.value.target.trim(),
  set: (key) => {
    grant.value = { ...grant.value, target: key.trim() || UNNAMED_FIELD };
  },
});
const fieldKeyError = computed(() =>
  fieldKey.value === "" || isFieldKey(fieldKey.value)
    ? undefined
    : messages.value.editor.fieldKeyInvalid,
);
</script>

<template>
  <div role="group" :aria-label="nameOf(permission.name)" class="flex flex-wrap items-start gap-3">
    <div v-if="permission.target === 'OPTIONAL'" class="space-y-2">
      <Label :for="fieldId">{{ messages.editor.field }}</Label>
      <NativeSelect :id="fieldId" v-model="fieldChoice" class="block touch-target">
        <option value="every">{{ texts.everyField }}</option>
        <option value="one">{{ messages.editor.oneField }}</option>
      </NativeSelect>
    </div>
    <div v-if="fieldChoice === 'one'" class="w-full sm:w-48">
      <TextField
        v-model="fieldKey"
        :label="messages.editor.fieldKey"
        :error="fieldKeyError"
        autocapitalize="none"
        autocomplete="off"
        spellcheck="false"
      />
    </div>
    <div v-if="permission.conditions.length > 1" class="min-w-0 space-y-2">
      <Label :for="conditionId">{{ messages.editor.condition }}</Label>
      <NativeSelect :id="conditionId" v-model="condition" class="block touch-target max-w-full">
        <option v-for="each in permission.conditions" :key="each" :value="each">
          {{ texts.conditions[each] }}
        </option>
      </NativeSelect>
    </div>
    <slot />
  </div>
</template>
