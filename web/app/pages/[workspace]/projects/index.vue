<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { projectMessages } from "~/messages/projects";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

type Filter = "active" | "archived";

const { $api } = useNuxtApp();
const route = useRoute();
const router = useRouter();
const messages = useMessages(projectMessages);
useHead({ title: () => messages.value.list.title });

const { can } = useWorkspacePermissions(() => props.workspace);
const { formatDate } = useDates();

/** In the address, so that a reload and Back show the same projects. */
const filter = computed<Filter>({
  get: () => (route.query.show === "archived" ? "archived" : "active"),
  set: (chosen) => {
    const show = chosen === "archived" ? chosen : undefined;
    void router.replace({ query: { ...route.query, show } });
  },
});

const list = useTemplateRef("list");
const { tree } = useWorkspaceTree();
/** Changes with every project that the user finds, loses or sees changed anywhere in the workspace. */
const projectRevisions = computed(() =>
  tree.value?.projects
    .map((project) => (project.isPathOnly ? "" : `${project.id}@${project.updatedAt}`))
    .join(" "),
);
watch(projectRevisions, (_, previous) => {
  // The first tree says nothing new.
  if (previous !== undefined) void list.value?.checkAgain();
});

const load = computed(() => {
  const archived = filter.value === "archived";
  return (page: number) => {
    const params = { path: { workspaceId: props.workspace.id }, query: { archived, page } };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/projects", { params }));
  };
});
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <PageHeading :title="messages.list.title" :detail="messages.list.detail(workspace.name)" />
      <NuxtLink
        v-if="can('project.create')"
        :to="`/${workspace.slug}/projects/new`"
        :class="buttonVariants({ class: 'touch-target' })"
      >
        {{ messages.create.title }}
      </NuxtLink>
    </div>

    <ChoiceGroup v-model="filter" :name="messages.list.filter" :options="messages.list.filters" />

    <PagedList
      ref="list"
      v-slot="{ item: project }"
      :name="`workspace:${workspace.id}:projects`"
      :load="load"
      :empty="messages.list.empty[filter]"
      refresh-on-return
    >
      <div class="flex items-start gap-3">
        <component
          :is="findTreeIcon('project', project.icon)"
          aria-hidden="true"
          class="mt-0.5 size-5 shrink-0 text-muted-foreground"
        />
        <div class="min-w-0 space-y-1">
          <NuxtLink
            :to="`/${workspace.slug}/projects/${project.identifier}`"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
          >
            {{ project.name }}
          </NuxtLink>
          <p class="text-sm text-muted-foreground">
            {{ project.identifier }} · {{ messages.visibilities[project.visibility] }}
          </p>
          <p v-if="project.archivedAt" class="text-sm text-muted-foreground">
            {{ messages.archived(formatDate(project.archivedAt)) }}
          </p>
        </div>
      </div>
    </PagedList>
  </div>
</template>
