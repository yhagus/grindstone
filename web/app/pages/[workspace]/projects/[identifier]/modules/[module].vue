<script setup lang="ts">
import { Archive } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { moduleMessages } from "~/messages/modules";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();
definePageMeta({ isOpenToPart: true });

const messages = useMessages(moduleMessages);
const common = useMessages(commonMessages);
const { formatDate } = useDates();
const { describePeriod } = useModulePeriod();
const { describeModuleRefusal } = useModuleRefusals();
const hasUnsavedEdits = collectUnsavedEdits();
const detailsId = useId();
const linksId = useId();
const progressId = useId();

const moduleId = String(useRoute().params.module);
const { module, isUnavailable, failure, reload, show, load, change, archive, unarchive, remove } =
  useModule(props.workspace.id, props.project.id, moduleId);
const membership = useModuleMembership(props.workspace.id, props.project.id);
onScopeDispose(onTabReturn(() => void reload()));
useLiveWorkspace(props.workspace.id);
// Its numbers change with every work item in it, also with one that somebody else adds.
useLiveReload(props.workspace.id, reload, { alsoAfter: "work_items" });
useHead({
  title: () => (isUnavailable.value ? messages.value.page.unavailable.title : module.value?.name),
});

const listPath = computed(() => `${toProjectPath(props.workspace.slug, props.project)}/modules`);
const canManage = computed(
  () => !props.project.archivedAt && props.project.permissions.includes("module.manage"),
);
/** Whether the module takes changes, apart from restoring and deleting it. */
const isOpen = computed(() => !props.project.archivedAt && !module.value?.archivedAt);

const details = computed(() => {
  if (!module.value) return [];
  const { lead, members } = module.value;
  const { dates, fields, nobody } = messages.value;
  const names = members?.map(({ name }) => name).join(", ");
  return [
    { name: dates, value: describePeriod(module.value) },
    { name: fields.lead, value: lead?.name ?? nobody },
    // The API does not tell the members to somebody who reaches only a part of the project.
    ...(names === undefined ? [] : [{ name: fields.members, value: names || nobody }]),
  ];
});

const heading = useTemplateRef("heading");
/** What the user did last with the module, to be read out. */
const notice = ref("");

/** Archives the module or restores it. When somebody else was faster, that is what the user wanted. */
async function setArchived(isArchived: boolean): Promise<void> {
  if (!module.value) return;
  notice.value = "";
  const { name, updatedAt } = module.value;
  try {
    await show(await (isArchived ? archive(updatedAt) : unarchive(updatedAt)));
  } catch (error) {
    if (!isRefusal(error, "MODULE_CHANGED") && !isRefusal(error, "MODULE_ARCHIVED")) throw error;
    await reload();
    if (Boolean(module.value?.archivedAt) !== isArchived) throw error;
  }
  const { done, restored } = messages.value.archive;
  notice.value = isArchived ? done(name) : restored(name);
  await nextTick();
  heading.value?.focus();
}

async function handleRemoval(): Promise<void> {
  const query = module.value?.archivedAt ? { show: "archived" } : {};
  try {
    await remove();
  } catch (error) {
    // Somebody deleted it in the meantime, which is what the user wanted.
    if (!isRefusal(error, "NOT_FOUND")) throw error;
  }
  await navigateTo({ path: listPath.value, query });
}

const {
  data: members,
  error: membersError,
  refresh: refreshMembers,
} = useWorkspaceMembers(props.workspace.id);
const editTrigger = useTemplateRef("editTrigger");
const editPanel = useTemplateRef("editPanel");
const {
  isOpen: isEditing,
  open: openEdit,
  close: closeEdit,
} = useEditPanel(editPanel, editTrigger, () => Boolean(members.value));

async function handleEdit(): Promise<void> {
  notice.value = "";
  await openEdit();
}
</script>

<template>
  <div v-if="module" class="space-y-10">
    <div class="space-y-4">
      <div class="space-y-2">
        <ModuleStatusMark :status="module.status" />
        <h1
          ref="heading"
          tabindex="-1"
          class="text-3xl font-semibold tracking-tight wrap-anywhere outline-none"
        >
          {{ module.name }}
        </h1>
        <p
          v-if="module.description"
          class="max-w-3xl wrap-anywhere whitespace-pre-line text-muted-foreground"
        >
          {{ module.description }}
        </p>
        <p v-if="module.isLimited" class="max-w-3xl text-sm text-muted-foreground">
          {{ messages.limited }}
        </p>
      </div>
      <ProjectAccessNotice :workspace-id="workspace.id" :project="project" />
      <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <!-- It belongs to the page. Only what happens while it is open is an alert. -->
      <Alert v-if="module.archivedAt" role="note">
        <Archive aria-hidden="true" />
        <AlertTitle class="line-clamp-none">
          {{ messages.archive.title(formatDate(module.archivedAt)) }}
        </AlertTitle>
        <AlertDescription class="space-y-3">
          <p>{{ messages.archive.detail }}</p>
          <RowAction
            v-if="canManage"
            class="text-foreground"
            :label="messages.archive.restore"
            :subject="module.name"
            :run="() => setArchived(false)"
            :explain="describeModuleRefusal"
          />
        </AlertDescription>
      </Alert>
      <div v-if="canManage && !isEditing" class="flex flex-wrap items-start gap-2">
        <button
          v-if="isOpen"
          ref="editTrigger"
          type="button"
          :class="buttonVariants({ variant: 'outline', size: 'sm', class: 'touch-target' })"
          @click="handleEdit"
        >
          {{ messages.page.edit }}
        </button>
        <RowAction
          v-if="isOpen"
          :label="messages.archive.submit"
          :subject="module.name"
          :run="() => setArchived(true)"
          :explain="describeModuleRefusal"
        />
        <RowAction
          :label="messages.remove.submit"
          :subject="module.name"
          :question="messages.remove.question(module.name)"
          :run="handleRemoval"
          :explain="describeModuleRefusal"
        />
      </div>
      <!-- It stays when somebody else archives the module, so that nobody loses what they typed. -->
      <div
        v-if="canManage && isEditing"
        ref="editPanel"
        role="group"
        tabindex="-1"
        :aria-label="messages.page.edit"
        class="max-w-xl rounded-md border p-4 outline-none"
      >
        <LoadFailure v-if="membersError" :error="membersError.cause" @retry="refreshMembers" />
        <p v-else-if="!members" role="status" class="text-sm text-muted-foreground">
          {{ messages.loadingPeople }}
        </p>
        <ModuleForm
          v-else
          :workspace-id="workspace.id"
          :module="module"
          :members="members"
          :change="change"
          :load="load"
          :show="show"
          @saved="notice = messages.page.saved"
          @close="closeEdit"
        />
      </div>
    </div>

    <section :aria-labelledby="detailsId" class="space-y-4">
      <h2 :id="detailsId" class="text-xl font-semibold">{{ messages.page.details }}</h2>
      <dl class="grid max-w-xl gap-x-6 gap-y-3 text-sm sm:grid-cols-[auto_1fr]">
        <template v-for="{ name, value } in details" :key="name">
          <dt class="text-muted-foreground max-sm:-mb-2">{{ name }}</dt>
          <dd class="wrap-anywhere">{{ value }}</dd>
        </template>
      </dl>
    </section>

    <section v-if="module.links?.length" :aria-labelledby="linksId" class="space-y-4">
      <h2 :id="linksId" class="text-xl font-semibold">{{ messages.links.title }}</h2>
      <ul class="max-w-xl space-y-1 text-sm">
        <li v-for="(link, index) in module.links" :key="index">
          <a
            :href="link.url"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
          >
            {{ link.title }}
          </a>
        </li>
      </ul>
    </section>

    <section :aria-labelledby="progressId" class="space-y-4">
      <div class="space-y-1">
        <h2 :id="progressId" class="text-xl font-semibold">{{ messages.page.progress }}</h2>
        <p class="text-sm text-muted-foreground">{{ messages.page.progressDetail }}</p>
      </div>
      <ItemProgressSummary :progress="module.progress" />
    </section>

    <PlannedItems
      :workspace="workspace"
      :project-id="project.id"
      :plan-id="module.id"
      :plan-name="module.name"
      :empty="messages.page.noItems"
      field-key="modules"
      :is-open="isOpen"
      :is-secondary="isEditing"
      :add="(itemIds) => membership.add(moduleId, itemIds)"
      :remove="(itemId) => membership.remove(moduleId, itemId)"
      :explain="describeModuleRefusal"
      @changed="reload"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>

  <div v-else-if="isUnavailable" class="space-y-4">
    <h1 class="text-3xl font-semibold tracking-tight">{{ messages.page.unavailable.title }}</h1>
    <p class="text-lg text-muted-foreground">{{ messages.page.unavailable.detail }}</p>
    <NuxtLink :to="listPath" :class="buttonVariants({ size: 'lg', class: 'mt-2 touch-target' })">
      {{ messages.page.unavailable.back }}
    </NuxtLink>
  </div>

  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-muted-foreground">{{ messages.page.loading }}</p>
</template>
