<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { moduleMessages } from "~/messages/modules";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToPart: true });

type Filter = "active" | "archived";

const route = useRoute();
const router = useRouter();
const messages = useMessages(moduleMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
useHead({
  title: () =>
    props.project.name ? messages.value.titleOf(props.project.name) : messages.value.title,
});

/** In the address, so that a reload and Back show the same modules. */
const filter = computed<Filter>({
  get: () => (route.query.show === "archived" ? "archived" : "active"),
  set: (chosen) => {
    const show = chosen === "archived" ? chosen : undefined;
    void router.replace({ query: { ...route.query, show } });
  },
});

const { create, reload } = useModules(props.workspace.id, props.project.id);

/** Whether the user reaches only a part of the project. */
const isLimited = computed(() => props.project.identifier === undefined);
const canManage = computed(
  () => !props.project.archivedAt && props.project.permissions.includes("module.manage"),
);

/** Shows the new module, which is an active one. */
async function handleCreated(): Promise<void> {
  filter.value = "active";
  await reload();
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-6">
      <PageHeading :title="messages.title" :detail="messages.detail">
        <p v-if="isLimited" class="max-w-3xl text-sm text-muted-foreground">
          {{ messages.limited }}
        </p>
      </PageHeading>
      <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />
      <ChoiceGroup v-model="filter" :name="messages.filter" :options="messages.filters" />
      <ModuleList
        :key="filter"
        :workspace="workspace"
        :project="project"
        :is-archived="filter === 'archived'"
        :is-limited="isLimited"
      />
    </div>
    <ModuleCreation
      v-if="canManage"
      :workspace-id="workspace.id"
      :create="create"
      @created="handleCreated"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
