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
const answersId = useId();
const hasUnsavedEdits = collectUnsavedEdits();
const { request, isUnavailable, failure, reload, submit, triage, accept } = useIntakeRequest(
  props.workspace.id,
  String(useRoute().params.request),
);
useLiveReload(props.workspace.id, reload, { isReadOnReturn: true });
useHead({ title: () => request.value?.title });

const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));
const isReview = computed(() => props.project.permissions.includes("intake.view"));
const profile = useLoadedProfile();
const isAuthor = computed(() => {
  const authorId = request.value?.submittedBy?.id;
  return authorId !== undefined && authorId === profile.value?.id;
});

const heading = useTemplateRef("heading");
/** Whether the user handed the request over just now, to be read out. */
const isJustSubmitted = ref(false);

async function handleSubmitted(): Promise<void> {
  isJustSubmitted.value = true;
  // The button that was pressed is gone.
  await nextTick();
  heading.value?.focus();
}
</script>

<template>
  <IntakeUnavailable
    v-if="isUnavailable"
    :title="messages.unavailable.request"
    :detail="messages.unavailable.detail"
    :intake-path="intakePath"
  />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!request" role="status" class="text-muted-foreground">
    {{ messages.request.loading }}
  </p>
  <div v-else class="space-y-8">
    <div class="space-y-3">
      <IntakeRequestMark :request="request" />
      <h1
        ref="heading"
        tabindex="-1"
        class="text-3xl font-semibold tracking-tight wrap-anywhere outline-none"
      >
        {{ request.title }}
      </h1>
      <p role="status" :class="isJustSubmitted ? 'text-sm' : 'sr-only'">
        {{ isJustSubmitted ? messages.request.justSubmitted : "" }}
      </p>
      <p v-if="!request.submittedAt" class="max-w-3xl text-sm">
        {{ messages.request.waiting(request.attachments === "required") }}
      </p>
      <IntakeRequestDetails
        :workspace-slug="workspace.slug"
        :request="request"
        :is-review="isReview"
      />
      <p v-if="request.isAnonymous" class="max-w-3xl text-sm text-muted-foreground">
        {{ messages.request.anonymousDetail }}
      </p>
    </div>
    <IntakeReview
      v-if="request.submittedAt"
      :workspace="workspace"
      :project="project"
      :request="request"
      :triage="triage"
      :accept="accept"
      :reload="reload"
    />
    <section :aria-labelledby="answersId" class="space-y-4">
      <h2 :id="answersId" class="text-xl font-semibold">{{ messages.request.answers }}</h2>
      <IntakeAnswers :workspace-id="workspace.id" :answers="request.answers" />
    </section>
    <IntakeRequestFiles
      v-if="request.attachments !== 'none'"
      :workspace-id="workspace.id"
      :request="request"
      :reload="reload"
      :submit="submit"
      @submitted="handleSubmitted"
    />
    <template v-if="request.submittedAt">
      <IntakeDiscussion
        :workspace-id="workspace.id"
        :request="request"
        :is-author="isAuthor"
        :reload="reload"
      />
      <IntakeHistory :workspace-id="workspace.id" :request-id="request.id" />
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="common.leave.unsaved" />
  </div>
</template>
