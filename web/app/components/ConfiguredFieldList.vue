<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/** The custom fields that a project or list has or goes without, and who decided that, without controls. */
const props = defineProps<{
  workspaceId: string;
  kind: FieldPlace["kind"];
  configuration: FieldConfiguration;
}>();

const messages = useMessages(fieldSettingsMessages);
const { describeSettings } = useFieldSettingTexts(props.workspaceId);

const entries = computed(() =>
  props.configuration.fields.map((configured) => ({
    field: configured.field,
    source: messages.value.sources[configured.source],
    settings: configured.isEnabled
      ? describeSettings(toFormField(configured))
      : messages.value.settings.off,
  })),
);
</script>

<template>
  <ul v-if="entries.length > 0" class="divide-y border-y">
    <li v-for="{ field, source, settings } in entries" :key="field.id" class="space-y-1 py-3">
      <CustomFieldLabel :field="field" />
      <p class="text-sm wrap-anywhere">{{ source }}: {{ settings }}</p>
    </li>
  </ul>
  <p v-else class="text-sm text-muted-foreground">{{ messages.noFields[kind] }}</p>
</template>
