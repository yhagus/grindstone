<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { automationRunMessages } from "~/messages/automationRuns";

/** One automation run in full, to which everything leads that a rule made. */
const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(automationRunMessages);
const { nameRule, nameRuleInSentence, describeOutcome } = useAutomationRunTexts();
const { namePlace, findRulesPath } = useAutomationPlaces(() => props.workspace);
const { formatDateTime } = useDates();

useLiveWorkspace(props.workspace.id);
const { details, failure, reload } = useAutomationRun(props.workspace.id, () =>
  String(route.params.run).toLowerCase(),
);

/** Why there is nothing to see, for somebody whom a link led here. */
const refusal = computed(() => {
  const { missing, missingDetail, forbidden, forbiddenDetail } = messages.value.run;
  if (isRefusal(failure.value, "AUTH_FORBIDDEN")) {
    return { title: forbidden, detail: forbiddenDetail };
  }
  if (isUnavailableAddress(failure.value)) return { title: missing, detail: missingDetail };
  return undefined;
});
const title = computed(
  () => details.value && messages.value.run.title(nameRuleInSentence(details.value.run.rule)),
);
const outcome = computed(() => details.value && describeOutcome(details.value.run));

useHead({ title: () => refusal.value?.title ?? title.value });
announceBreadcrumbs(() => {
  if (!details.value) return [];
  const { rule, happenedAt } = details.value.run;
  const run = { label: formatDateTime(happenedAt) };
  if (rule.isHidden) return [{ label: nameRule(rule) }, run];
  const origin =
    !rule.place || rule.place.kind === "workspace"
      ? []
      : [{ label: namePlace(rule.place), path: findRulesPath(rule.place) }];
  return [
    ...origin,
    { label: nameRule(rule), path: toRulePath(props.workspace.slug, rule.id) },
    run,
  ];
});
</script>

<template>
  <div class="max-w-3xl space-y-10">
    <WorkspaceAccessNotice :workspace="workspace" />

    <div v-if="refusal" role="alert" class="space-y-4">
      <h1 class="text-3xl font-semibold tracking-tight">{{ refusal.title }}</h1>
      <p class="text-muted-foreground">{{ refusal.detail }}</p>
      <NuxtLink
        :to="`/${workspace.slug}/work-items`"
        :class="buttonVariants({ class: 'touch-target' })"
      >
        {{ messages.run.toWorkItems }}
      </NuxtLink>
    </div>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!details || !outcome || !title" role="status" class="text-muted-foreground">
      {{ messages.run.loading }}
    </p>

    <!-- The way through a chain leads from one run to the next. -->
    <div v-else :key="details.run.id" class="space-y-10">
      <PageHeading
        :title="title"
        :detail="messages.run.detail(formatDateTime(details.run.happenedAt))"
        class="wrap-anywhere"
      >
        <!-- It is read out when a run in progress comes to its end. -->
        <div role="status" class="space-y-2">
          <AutomationMark
            :icon="outcome.icon"
            :text="outcome.label"
            :colors="outcome.colors"
            :is-in-progress="details.run.state === 'pending'"
          />
          <p>{{ details.run.rule.isHidden ? messages.hiddenRuleDetail : outcome.detail }}</p>
        </div>
      </PageHeading>
      <AutomationRunOverview :workspace="workspace" :run="details.run" />
      <!-- The API leaves all of this out for a hidden rule, the causes too. -->
      <template v-if="!details.run.rule.isHidden">
        <AutomationRunActions :workspace-id="workspace.id" :details="details" />
        <AutomationRunChain :workspace-slug="workspace.slug" :details="details" />
        <AutomationRunAttempts :details="details" />
        <AutomationRunRule :workspace="workspace" :details="details" />
      </template>
    </div>
  </div>
</template>
