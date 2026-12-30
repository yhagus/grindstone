<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/** The forms through which the user can send a project a request, and the requests that they made. */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

const messages = useMessages(intakeMessages);
const formsId = useId();
const waitingId = useId();
const ownId = useId();

const canSubmit = computed(() => props.project.permissions.includes("intake.submit"));
const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));
const loadRequests = useIntakeRequests(props.workspace.id, props.project.id);
const loadOwn = (page: number) => loadRequests({ isMine: true }, page);
const unsubmitted = useUnsubmittedRequests(props.workspace.id, props.project.id);
</script>

<template>
  <div class="space-y-10">
    <PageHeading :title="messages.start.title" :detail="messages.start.detail" />

    <section :aria-labelledby="formsId" class="space-y-4">
      <h2 :id="formsId" class="text-xl font-semibold">{{ messages.start.forms }}</h2>
      <IntakeFormChoice v-if="canSubmit" :workspace="workspace" :project="project" />
      <p v-else class="max-w-3xl text-sm">{{ messages.start.notPermitted }}</p>
    </section>

    <section v-if="unsubmitted?.length" :aria-labelledby="waitingId" class="space-y-4">
      <div class="space-y-1">
        <h2 :id="waitingId" class="text-xl font-semibold">{{ messages.start.waiting }}</h2>
        <p class="max-w-3xl text-sm text-muted-foreground">{{ messages.start.waitingDetail }}</p>
      </div>
      <ul :aria-labelledby="waitingId" class="divide-y border-y text-sm">
        <li v-for="request in unsubmitted" :key="request.id" class="space-y-1 py-3">
          <NuxtLink
            :to="`${intakePath}/requests/${request.id}`"
            class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
          >
            {{ request.title }}
          </NuxtLink>
          <p class="wrap-anywhere text-muted-foreground">{{ request.form.name }}</p>
        </li>
      </ul>
    </section>

    <section :aria-labelledby="ownId" class="space-y-4">
      <h2 :id="ownId" class="text-xl font-semibold">{{ messages.start.own }}</h2>
      <IntakeRequestList
        :name="`workspace:${workspace.id}:project:${project.id}:own-requests`"
        :workspace="workspace"
        :project="project"
        :load="loadOwn"
        :empty="messages.start.noOwn"
      />
    </section>
  </div>
</template>
