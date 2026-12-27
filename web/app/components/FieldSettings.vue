<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/**
 * The custom fields of a project or list, as a section with a preview of their form. Without `canEdit`, it
 * only shows them. `projectId` names the project of a list, when the user can open that.
 */
const props = defineProps<{
  workspaceId: string;
  /** The page where fields are defined, for those who may do that. */
  definitionsPath?: string;
  place: FieldPlace;
  canEdit: boolean;
  projectId?: string;
}>();

const messages = useMessages(fieldSettingsMessages);
const titleId = useId();

const { configuration, failure, reload } = useFieldConfiguration(props.workspaceId, props.place);
const {
  entries: definitions,
  failure: definitionsFailure,
  reload: reloadDefinitions,
} = useCustomFields(props.workspaceId);
const ofProject = props.projectId
  ? useFieldConfiguration(props.workspaceId, { kind: "project", id: props.projectId })
  : undefined;

const isLoaded = computed(() => {
  // Without an answer about the project, the form would say that the user cannot open it.
  const isProjectAnswered =
    !ofProject || Boolean(ofProject.configuration.value ?? ofProject.failure.value);
  return Boolean(configuration.value && definitions.value) && isProjectAnswered;
});

async function reloadAll(): Promise<void> {
  await Promise.all([reload(), reloadDefinitions(), ofProject?.reload()]);
}
onScopeDispose(onTabReturn(() => void reloadAll()));
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-xl space-y-5">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.detail[place.kind] }}</p>
      <NuxtLink
        v-if="definitionsPath"
        :to="definitionsPath"
        class="inline-flex touch-target items-center rounded-sm text-sm font-medium underline underline-offset-4"
      >
        {{ messages.define }}
      </NuxtLink>
    </div>

    <LoadFailure
      v-if="failure || definitionsFailure"
      :error="failure ?? definitionsFailure"
      @retry="reloadAll"
    />
    <p
      v-else-if="!isLoaded || !configuration || !definitions"
      role="status"
      class="text-muted-foreground"
    >
      {{ messages.loading }}
    </p>
    <FieldSettingsForm
      v-else-if="canEdit"
      :workspace-id="workspaceId"
      :place="place"
      :configuration="configuration"
      :definitions="definitions"
      :project-configuration="ofProject?.configuration.value"
    />
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ messages.readOnly }}</p>
      <ConfiguredFieldList
        :workspace-id="workspaceId"
        :kind="place.kind"
        :configuration="configuration"
      />
      <FieldFormPreview
        :fields="listFormFields(configuration)"
        :is-unsaved="false"
        :list-id="place.kind === 'list' ? place.id : undefined"
      />
    </template>
  </section>
</template>
