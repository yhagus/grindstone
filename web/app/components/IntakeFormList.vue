<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import { intakeMessages } from "~/messages/intake";

/** The active or the archived forms of a project, for those who manage them. */
const props = defineProps<{ workspace: { id: string; slug: string }; project: PlanningProject }>();

type Filter = "active" | "archived";

const route = useRoute();
const router = useRouter();
const messages = useMessages(intakeMessages);

/** In the address, so that a reload and Back show the same forms. */
const filter = computed<Filter>({
  get: () => (route.query.show === "archived" ? "archived" : "active"),
  set: (chosen) => {
    const show = chosen === "archived" ? chosen : undefined;
    void router.replace({ query: { ...route.query, show } });
  },
});
const lists = {
  active: useIntakeForms(props.workspace.id, props.project.id),
  archived: useIntakeForms(props.workspace.id, props.project.id, true),
};
const forms = computed(() => lists[filter.value].forms.value);
const failure = computed(() => lists[filter.value].failure.value);

async function reload(): Promise<void> {
  await lists[filter.value].reload();
}
useLiveReload(props.workspace.id, reload, { isReadOnReturn: true });

const formsPath = computed(() => `${toIntakePath(props.workspace.slug, props.project)}/forms`);

function describe({ destination, questions, isOpen, archivedAt }: IntakeForm): string {
  const { leadsTo, closedDestination, questionCount, closed } = messages.value.forms;
  return [
    destination ? leadsTo(destination.name) : closedDestination,
    questionCount(questions.length),
    !isOpen && !archivedAt && closed,
  ]
    .filter(Boolean)
    .join(" · ");
}
</script>

<template>
  <div class="space-y-6">
    <PageHeading :title="messages.forms.title" :detail="messages.forms.detail" />
    <NuxtLink
      v-if="!project.archivedAt"
      :to="`${formsPath}/new`"
      :class="buttonVariants({ class: 'touch-target' })"
    >
      {{ messages.create.title }}
    </NuxtLink>
    <ChoiceGroup v-model="filter" :name="messages.forms.filter" :options="messages.forms.filters" />
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!forms" role="status" class="text-muted-foreground">
      {{ messages.forms.loading }}
    </p>
    <p v-else-if="forms.length === 0" class="text-muted-foreground">
      {{ messages.forms.empty[filter] }}
    </p>
    <ul v-else :aria-label="messages.forms.title" class="max-w-3xl divide-y border-y text-sm">
      <li v-for="form in forms" :key="form.id" class="space-y-1 py-3">
        <NuxtLink
          :to="`${formsPath}/${form.id}`"
          class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline-offset-4 hover:underline"
        >
          {{ form.name }}
        </NuxtLink>
        <p class="wrap-anywhere text-muted-foreground">{{ describe(form) }}</p>
      </li>
    </ul>
  </div>
</template>
