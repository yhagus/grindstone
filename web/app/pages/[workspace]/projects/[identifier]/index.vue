<script setup lang="ts">
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";
import { treeMessages } from "~/messages/tree";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: Project;
}>();

const { locale } = useLocale();
const messages = useMessages(projectMessages);
const treeTexts = useMessages(treeMessages);
const contentsId = useId();
const detailsId = useId();
const featuresId = useId();
useHead({ title: () => props.project.name });

const { data: members, error: membersError } = useWorkspaceMembers(props.workspace.id);

const { tree, isLoading, failure: treeFailure, reload: reloadTree } = useWorkspaceTree();
const treeEntry = computed(() => tree.value?.find(props.project.id));

const address = computed(() => `/${props.workspace.slug}/projects/${props.project.identifier}`);
const features = computed(() =>
  listOpenFeatures(props.project.features, props.project.permissions).map(({ key }) => {
    const { label, icon, path } = PROJECT_FEATURES[key];
    return { key, label: label[locale.value], icon, path: path && address.value + path };
  }),
);
const details = computed(() => {
  const { identifier, leadId, defaultAssigneeId, timeZone, visibility } = props.project;
  const { fields, visibilities } = messages.value;
  return [
    { name: fields.identifier, value: identifier },
    { name: fields.lead, value: describePerson(leadId) },
    { name: fields.defaultAssignee, value: describePerson(defaultAssigneeId) },
    { name: fields.timeZone, value: nameTimeZone(timeZone) },
    { name: fields.visibility, value: visibilities[visibility] },
  ];
});

function describePerson(userId: string): string {
  if (!userId) return messages.value.nobody;
  if (!members.value && !membersError.value) return messages.value.personLoading;
  const member = members.value?.find(({ user }) => user.id === userId);
  return member?.user.name ?? messages.value.unknownPerson;
}
</script>

<template>
  <div class="space-y-10">
    <div class="space-y-2">
      <h1 class="flex items-start gap-3 text-3xl font-semibold tracking-tight">
        <component
          :is="findTreeIcon('project', project.icon)"
          aria-hidden="true"
          class="mt-1 size-7 shrink-0 text-muted-foreground"
        />
        <span class="min-w-0 wrap-anywhere">{{ project.name }}</span>
        <RestrictedMark v-if="treeEntry" :entry="treeEntry" class="mt-2 size-5" />
      </h1>
      <p
        v-if="project.description"
        class="max-w-3xl wrap-anywhere whitespace-pre-line text-muted-foreground"
      >
        {{ project.description }}
      </p>
    </div>
    <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />

    <section :aria-labelledby="contentsId" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
        <h2 :id="contentsId" class="text-xl font-semibold">{{ treeTexts.contents.title }}</h2>
        <TreeActions v-if="treeEntry?.isPathOnly === false" :entry="treeEntry" />
      </div>
      <LoadFailure v-if="treeFailure" :error="treeFailure" @retry="reloadTree" />
      <TreeContents
        v-else-if="tree && treeEntry"
        :tree="tree"
        :container="treeEntry"
        :workspace-slug="workspace.slug"
      />
      <p v-else-if="isLoading" role="status" class="text-sm text-muted-foreground">
        {{ treeTexts.loading }}
      </p>
    </section>

    <ProjectProgress
      v-if="features.some(({ key }) => key === 'work_items')"
      :workspace-id="workspace.id"
      :project-id="project.id"
    />

    <section :aria-labelledby="detailsId" class="space-y-4">
      <h2 :id="detailsId" class="text-xl font-semibold">{{ messages.overview.details }}</h2>
      <dl class="grid max-w-xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
        <template v-for="{ name, value } in details" :key="name">
          <dt class="text-muted-foreground max-sm:-mb-2">{{ name }}</dt>
          <dd class="wrap-anywhere">{{ value }}</dd>
        </template>
      </dl>
    </section>

    <section :aria-labelledby="featuresId" class="space-y-4">
      <h2 :id="featuresId" class="text-xl font-semibold">{{ messages.overview.features }}</h2>
      <p v-if="features.length === 0" class="text-sm text-muted-foreground">
        {{ messages.overview.noFeatures }}
      </p>
      <ul v-else class="max-w-xl divide-y border-y text-sm">
        <li
          v-for="{ key, label, icon, path } in features"
          :key="key"
          class="flex touch-target items-center gap-2.5 py-2.5 font-medium"
        >
          <component :is="icon" aria-hidden="true" class="size-4 shrink-0 text-muted-foreground" />
          <NuxtLink
            v-if="path"
            :to="path"
            class="inline-flex touch-target items-center rounded-sm underline-offset-4 hover:underline"
          >
            {{ label }}
          </NuxtLink>
          <span v-else>{{ label }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>
