<script setup lang="ts">
import { Archive } from "@lucide/vue";

import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { intakeMessages } from "~/messages/intake";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();

const messages = useMessages(intakeMessages);
const common = useMessages(commonMessages);
const { formatDate } = useDates();
const { describeIntakeRefusal } = useIntakeRefusals();
const hasUnsavedEdits = collectUnsavedEdits();
const { form, isUnavailable, failure, reload, show, load, change, archive, unarchive } =
  useIntakeForm(props.workspace.id, props.project.id, String(useRoute().params.form));
useLiveReload(props.workspace.id, reload, { isReadOnReturn: true });
useHead({ title: () => form.value?.name });

const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));
const canManage = computed(() => props.project.permissions.includes("intake.manage"));
const canChange = computed(() => canManage.value && !props.project.archivedAt);

const heading = useTemplateRef("heading");
/** What the user did last with the form, to be read out. */
const notice = ref("");

/** Archives the form or restores it. When somebody else was faster, that is what the user wanted. */
async function setArchived(isArchived: boolean): Promise<void> {
  if (!form.value) return;
  notice.value = "";
  const { name, updatedAt } = form.value;
  try {
    await show(await (isArchived ? archive(updatedAt) : unarchive(updatedAt)));
  } catch (error) {
    if (!isRefusal(error, "INTAKE_FORM_CHANGED") && !isRefusal(error, "INTAKE_FORM_ARCHIVED")) {
      throw error;
    }
    await reload();
    if (Boolean(form.value?.archivedAt) !== isArchived) throw error;
  }
  const { done, restored } = messages.value.archive;
  notice.value = isArchived ? done(name) : restored(name);
  await nextTick();
  heading.value?.focus();
}
</script>

<template>
  <IntakeUnavailable
    v-if="isUnavailable || !canManage"
    :title="canManage ? messages.unavailable.form : messages.forms.title"
    :detail="canManage ? messages.unavailable.detail : messages.forms.notPermitted"
    :intake-path="intakePath"
  />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!form" role="status" class="text-muted-foreground">
    {{ messages.forms.loadingOne }}
  </p>
  <div v-else class="space-y-8">
    <div class="space-y-4">
      <h1
        ref="heading"
        tabindex="-1"
        class="text-3xl font-semibold tracking-tight wrap-anywhere outline-none"
      >
        {{ form.name }}
      </h1>
      <p role="status" :class="notice ? 'text-sm wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <!-- It belongs to the page. Only what happens while it is open is an alert. -->
      <Alert v-if="form.archivedAt" role="note">
        <Archive aria-hidden="true" />
        <AlertTitle class="line-clamp-none">
          {{ messages.archive.title(formatDate(form.archivedAt)) }}
        </AlertTitle>
        <AlertDescription class="space-y-3">
          <p>{{ messages.archive.detail }}</p>
          <RowAction
            v-if="canChange"
            class="text-foreground"
            :label="messages.archive.restore"
            :subject="form.name"
            :run="() => setArchived(false)"
            :explain="describeIntakeRefusal"
          />
        </AlertDescription>
      </Alert>
      <RowAction
        v-else-if="canChange"
        :label="messages.archive.submit"
        :subject="form.name"
        :run="() => setArchived(true)"
        :explain="describeIntakeRefusal"
      />
    </div>
    <!-- An open edit stays when somebody else archives the form, so that nobody loses what they typed. -->
    <IntakeFormEditor
      v-if="canChange && (!form.archivedAt || hasUnsavedEdits)"
      :workspace-id="workspace.id"
      :project-id="project.id"
      :form="form"
      :change="change"
      :load="load"
      :show="show"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
