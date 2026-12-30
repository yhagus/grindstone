<script setup lang="ts">
import type { components } from "~/generated/api";
import { commonMessages } from "~/messages/common";
import { intakeMessages } from "~/messages/intake";

const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  project: PlanningProject;
}>();

const messages = useMessages(intakeMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const { form, isUnavailable, failure, reload, request } = useIntakeForm(
  props.workspace.id,
  props.project.id,
  String(useRoute().params.form),
);
useLiveReload(props.workspace.id, reload, { isReadOnReturn: true });
useHead({ title: () => form.value?.name });

const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));
const canSubmit = computed(() => props.project.permissions.includes("intake.submit"));
/** What is entered stays when somebody closes the form meanwhile. The API then says so. */
const wasOpen = ref(false);
watch(
  () => form.value?.isOpen && canSubmit.value,
  (isOpen) => {
    if (isOpen) wasOpen.value = true;
  },
  { immediate: true },
);
/** A manager also reads questions that nobody is asked. */
const askedForm = computed(
  () =>
    form.value && {
      ...form.value,
      questions: form.value.questions.filter(({ isAsked }) => isAsked),
    },
);
</script>

<template>
  <IntakeUnavailable
    v-if="isUnavailable"
    :title="messages.unavailable.form"
    :detail="messages.unavailable.detail"
    :intake-path="intakePath"
  />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!askedForm" role="status" class="text-muted-foreground">
    {{ messages.forms.loadingOne }}
  </p>
  <IntakeUnavailable
    v-else-if="!wasOpen"
    :title="askedForm.name"
    :detail="canSubmit ? messages.submission.closed : messages.start.notPermitted"
    :intake-path="intakePath"
  />
  <div v-else class="space-y-6">
    <div class="space-y-2">
      <h1 class="text-3xl font-semibold tracking-tight wrap-anywhere">{{ askedForm.name }}</h1>
      <p
        v-if="askedForm.description"
        class="max-w-3xl wrap-anywhere whitespace-pre-line text-muted-foreground"
      >
        {{ askedForm.description }}
      </p>
    </div>
    <IntakeSubmission
      :workspace="workspace"
      :project="project"
      :form="askedForm"
      :request="request"
      :reload="reload"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
