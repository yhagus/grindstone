<script setup lang="ts">
import { workItemSettingsMessages } from "~/messages/workItemSettings";

/**
 * Which types, labels and estimates a project offers its work items, with a preview of all choices. For those with
 * `project.update` there.
 */
const props = defineProps<{
  workspaceId: string;
  project: Project;
  settings: ProjectWorkItemSettings;
}>();

const messages = useMessages(workItemSettingsMessages);
const typesTitleId = useId();
const previewTitleId = useId();

const { reload: reloadProject } = useProjectAddress(props.workspaceId);
const { reload: reloadSettings } = useProjectWorkItemSettings(props.workspaceId, props.project.id);
const labels = useProjectLabels(props.workspaceId, props.project.id);
const selection = useTypeSelection(props.workspaceId, props.project.id, () => props.settings);
const { offeredTypes, isEdited } = selection;
reportUnsavedEdits(isEdited);

// The selection and the other settings of the project share one revision. Whoever changes one of them
// must not find their next change of the other outdated.
watch(
  () => props.settings.updatedAt,
  (updatedAt) => {
    if (updatedAt !== props.project.updatedAt) void reloadProject();
  },
);
watch(
  () => props.project.updatedAt,
  (updatedAt) => {
    if (updatedAt !== props.settings.updatedAt) void reloadSettings();
  },
);
</script>

<template>
  <div class="max-w-xl space-y-10">
    <section :aria-labelledby="typesTitleId" class="space-y-5">
      <div class="space-y-1">
        <h2 :id="typesTitleId" class="text-xl font-semibold">
          {{ messages.project.types.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.project.types.detail }}</p>
      </div>
      <ProjectTypeSelection :types="settings.types" :selection="selection" />
    </section>

    <CatalogSection
      :catalog="labels"
      :title="messages.labels.title"
      :detail="messages.labels.detail"
      :texts="messages.labels.texts"
      can-manage
    />

    <ProjectEstimation :workspace-id="workspaceId" :project-id="project.id" :settings="settings" />

    <section :aria-labelledby="previewTitleId" class="space-y-4">
      <div class="space-y-1">
        <h2 :id="previewTitleId" class="text-xl font-semibold">
          {{ messages.project.preview.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.project.preview.detail }}</p>
        <p v-if="isEdited" role="status" class="text-sm">{{ messages.project.preview.unsaved }}</p>
      </div>
      <WorkItemChoices
        :types="offeredTypes"
        :priorities="settings.priorities"
        :labels="settings.labels"
        :estimates="settings.estimationScale && listEstimates(settings.estimationScale)"
      />
    </section>
  </div>
</template>
