<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";
import { triageMessages } from "~/messages/triage";

/**
 * The submitted requests of a project for those who review them. The address says of which form and status. Without a
 * status, it is those about which somebody has to decide now.
 */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(intakeMessages);
const triageTexts = useMessages(triageMessages);
const loadRequests = useIntakeRequests(props.workspace.id, props.project.id);
const { forms: openForms } = useIntakeForms(props.workspace.id, props.project.id);
const { forms: archivedForms } = useIntakeForms(props.workspace.id, props.project.id, true);

const formId = computed({
  get: () => (typeof route.query.form === "string" ? route.query.form : ""),
  set: (chosen) => {
    void router.replace({ query: { ...route.query, form: chosen || undefined } });
  },
});
const formNames = computed<Record<string, string>>(() => {
  const { everyForm, archivedForm, unknownForm } = messages.value.queue;
  const known = [
    ...(openForms.value ?? []).map(({ id, name }) => [id, name]),
    ...(archivedForms.value ?? []).map(({ id, name }) => [id, archivedForm(name)]),
  ];
  const isKnown = !formId.value || known.some(([id]) => id === formId.value);
  return Object.fromEntries([
    ["", everyForm],
    ...known,
    ...(isKnown ? [] : [[formId.value, unknownForm]]),
  ]);
});

type StatusFilter = TriageKind | "open" | "every";

const { entries: statuses } = useTriageStatuses(props.workspace.id);
const statusFilter = computed<StatusFilter>({
  get: () => {
    const { status } = route.query;
    return status === "every" || isTriageKind(status) ? status : "open";
  },
  set: (chosen) => {
    const status = chosen === "open" ? undefined : chosen;
    void router.replace({ query: { ...route.query, status } });
  },
});
const statusNames = computed<Partial<Record<StatusFilter, string>>>(() => {
  const { open, every } = triageTexts.value.filter;
  const names = Object.fromEntries((statuses.value ?? []).map(({ kind, name }) => [kind, name]));
  return { open, every, ...names };
});

/** Another function for another choice, so that the list starts anew. */
const load = computed(() => {
  const chosen = formId.value || undefined;
  const kinds = { open: OPEN_TRIAGE_KINDS, every: undefined };
  const { value: status } = statusFilter;
  const wanted = isTriageKind(status) ? [status] : kinds[status];
  return (page: number) => loadRequests({ formId: chosen, statuses: wanted }, page);
});
const emptyText = computed(() => {
  if (statusFilter.value === "open") return triageTexts.value.filter.emptyOpen;
  if (statusFilter.value !== "every") return triageTexts.value.filter.empty;
  return formId.value ? messages.value.queue.emptyForm : messages.value.queue.empty;
});
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.queue.title" :detail="messages.queue.detail" />
    <div class="grid max-w-xl gap-4 sm:grid-cols-2">
      <SelectField v-model="statusFilter" :name="triageTexts.filter.name" :options="statusNames" />
      <SelectField v-model="formId" :name="messages.queue.filter" :options="formNames" />
    </div>
    <IntakeRequestList
      :name="`workspace:${workspace.id}:project:${project.id}:intake-queue`"
      :workspace="workspace"
      :project="project"
      :load="load"
      :empty="emptyText"
      has-author
    />
  </div>
</template>
