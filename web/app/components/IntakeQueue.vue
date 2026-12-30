<script setup lang="ts">
import { intakeMessages } from "~/messages/intake";

/** The submitted requests of a project for those who review them. The form in the address limits them. */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(intakeMessages);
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

/** Another function for another form, so that the list starts anew. */
const load = computed(() => {
  const chosen = formId.value || undefined;
  return (page: number) => loadRequests({ formId: chosen }, page);
});
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.queue.title" :detail="messages.queue.detail" />
    <SelectField
      v-model="formId"
      class="max-w-xs"
      :name="messages.queue.filter"
      :options="formNames"
    />
    <IntakeRequestList
      :name="`workspace:${workspace.id}:project:${project.id}:intake-queue`"
      :workspace="workspace"
      :project="project"
      :load="load"
      :empty="formId ? messages.queue.emptyForm : messages.queue.empty"
      has-author
    />
  </div>
</template>
