<script setup lang="ts">
import { TriangleAlert } from "@lucide/vue";

import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";
import { commonMessages } from "~/messages/common";

const props = defineProps<{ workspace: components["schemas"]["v1WorkspaceView"] }>();

const route = useRoute();
const messages = useMessages(automationMessages);
const common = useMessages(commonMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const openFromHere = useNavigationFromHere();
const { loadRule, excludeBranch, includeBranch } = useAutomationRequests(props.workspace.id);
const { namePlace, findRulesPath, isArchived } = useAutomationPlaces(() => props.workspace);

const ruleId = computed(() => String(route.params.rule).toLowerCase());
const {
  answer,
  failure,
  reload,
  show: showRule,
} = useSharedAnswer(
  () => `workspace:${props.workspace.id}:automation-rule:${ruleId.value}`,
  () => loadRule(ruleId.value),
);
// Nuxt keeps the previous rule until the one at another address arrives.
const rule = computed(() => (answer.value?.id === ruleId.value ? answer.value : undefined));
// The API answers in the same way for a rule that is gone and for one that the user may not see.
const isMissing = computed(
  () => isUnavailableAddress(failure.value) || isRefusal(failure.value, "AUTH_FORBIDDEN"),
);
const canEdit = computed(() => rule.value?.canEdit === true && !isArchived(rule.value.place));

useHead({
  title: () => (isMissing.value ? messages.value.rule.missing : rule.value?.name),
});
useReadOnReturn(reload);

announceBreadcrumbs(() => {
  if (!rule.value) return [];
  const { place, name } = rule.value;
  const origin =
    place.kind === "workspace" ? [] : [{ label: namePlace(place), path: findRulesPath(place) }];
  return [...origin, { label: name }];
});

/** What the user did last beside the form, which is read out. */
const done = ref("");
async function handleChange(changed: AutomationRule, what = ""): Promise<void> {
  done.value = what;
  await showRule(changed);
}

const isDeleted = ref(false);
async function leaveDeleted(): Promise<void> {
  const path = (rule.value && findRulesPath(rule.value.place)) ?? `/${props.workspace.slug}`;
  // Unsaved edits of a rule that is gone are not worth a question.
  isDeleted.value = true;
  await nextTick();
  await openFromHere(path);
}

/** The API answers the rule as the branch finds it, but this page is about the rule itself. */
async function showExclusions(changed: AutomationRule, what: string): Promise<void> {
  await handleChange({ ...changed, isExcluded: false }, what);
}

async function exclude(branch: AutomationRulePlace): Promise<void> {
  const changed = await excludeBranch(ruleId.value, branch);
  await showExclusions(changed, messages.value.exclusions.done.excluded(namePlace(branch)));
}

async function include(branch: AutomationRulePlace): Promise<void> {
  const changed = await includeBranch(ruleId.value, branch);
  const { included, stillExcluded } = messages.value.exclusions.done;
  const describe = changed.isExcluded ? stillExcluded : included;
  await showExclusions(changed, describe(namePlace(branch)));
}
</script>

<template>
  <div class="space-y-10">
    <WorkspaceAccessNotice :workspace="workspace" />

    <div v-if="isMissing" class="space-y-10">
      <div class="space-y-4">
        <h1 class="text-3xl font-semibold tracking-tight">{{ messages.rule.missing }}</h1>
        <p class="text-muted-foreground">{{ messages.rule.missingDetail }}</p>
        <NuxtLink
          :to="`/${workspace.slug}/automation`"
          :class="buttonVariants({ class: 'touch-target' })"
        >
          {{ messages.rule.backToList }}
        </NuxtLink>
      </div>
      <AutomationRuleRuns :key="ruleId" :workspace="workspace" :rule-id="ruleId" is-gone />
    </div>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!rule" role="status" class="text-muted-foreground">{{ messages.loading }}</p>

    <template v-else>
      <div class="space-y-4">
        <PageHeading
          :title="rule.name"
          :detail="messages.rule.place(namePlace(rule.place))"
          class="wrap-anywhere"
        >
          <AutomationRuleMarks :rule="rule" />
        </PageHeading>
        <AutomationRuleActions
          v-if="canEdit"
          :workspace-id="workspace.id"
          :rule="rule"
          @changed="handleChange"
          @deleted="leaveDeleted"
        />
        <p role="status" class="text-sm" :class="{ 'sr-only': !done }">{{ done }}</p>
        <Alert v-if="rule.problems.length > 0" variant="warning" class="max-w-3xl" role="status">
          <TriangleAlert aria-hidden="true" />
          <AlertDescription>
            {{ canEdit ? messages.rule.broken : messages.list.broken }}
          </AlertDescription>
        </Alert>
      </div>

      <IncomingWebhook
        v-if="canEdit && rule.definition?.trigger?.kind === 'webhook.received'"
        :key="'incoming:' + rule.id"
        :workspace-id="workspace.id"
        :rule="rule"
        @changed="handleChange"
      />
      <AutomationRuleForm
        v-if="canEdit"
        :key="rule.id"
        :workspace="workspace"
        :rule="rule"
        @changed="handleChange"
      />
      <AutomationRuleReading v-else :key="rule.id" :workspace="workspace" :rule="rule" />
      <AutomationExclusions
        v-if="rule.place.kind !== 'list'"
        :key="`exclusions:${rule.id}`"
        :workspace="workspace"
        :place="rule.place"
        :exclusions="rule.exclusions"
        :hidden-exclusions="rule.hiddenExclusions"
        :can-edit="canEdit"
        :hint="messages.exclusions.savedAtOnce"
        :exclude="exclude"
        :include="include"
      />
      <AutomationRuleRuns :key="`runs:${rule.id}`" :workspace="workspace" :rule-id="rule.id" />
    </template>
    <LeaveConfirmation :is-edited="hasUnsavedEdits && !isDeleted" :detail="common.leave.unsaved" />
  </div>
</template>
