<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/**
 * Changes a stored rule and previews what it matches. The API refuses an edit that started before somebody
 * else's change. The form then shows the current rule with the edit on top.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  rule: AutomationRule;
}>();
/** The API reported a state of the rule that the page may not show yet. */
const emit = defineEmits<{ changed: [rule: AutomationRule] }>();

const messages = useMessages(automationMessages);
const { describeApiError } = useApiErrorMessages();
const { changeRule, loadRule, previewDraft, loadMatches } = useAutomationRequests(
  props.workspace.id,
);

const stored = computed(() => toContent(props.rule));
const { content, edits, isEdited, contested, isContested, save, discard } =
  useRebasedEdit<AutomationContent>(() => stored.value);
reportUnsavedEdits(isEdited);

/** Sending the definition would delete the part that the API leaves out. */
const isDefinitionLocked = computed(() => props.rule.withheld.length > 0);
const wasSaved = ref(false);
const latestRefusal = shallowRef<RefusedRule>();
/** Before the user sends anything, what keeps the stored rule from doing something. */
const refusal = computed<RefusedRule>(
  () => latestRefusal.value ?? { content: stored.value, paths: props.rule.problems },
);

async function send(changed: Partial<AutomationContent>): Promise<void> {
  const { name, grants } = changed;
  try {
    const saved = await changeRule(props.rule, {
      name,
      definition: editsDefinition(changed) ? toDefinition(content.value) : undefined,
      grants,
    });
    emit("changed", saved);
  } catch (failure) {
    if (isRefusal(failure, "AUTOMATION_RULE_CHANGED"))
      emit("changed", await loadRule(props.rule.id));
    throw failure;
  } finally {
    // The rule of the page reaches this form only then.
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  const sent = content.value;
  wasSaved.value = false;
  latestRefusal.value = undefined;
  try {
    await save(send);
    wasSaved.value = true;
  } catch (failure) {
    latestRefusal.value = readRefusedRule(failure, sent);
    throw failure;
  }
});
const problem = computed(() => {
  const { changedMeanwhile, invalid, delegation } = messages.value.edit;
  if (isRefusal(error.value, "AUTOMATION_RULE_CHANGED")) return changedMeanwhile;
  if (isRefusal(error.value, "VALIDATION_FAILED")) return invalid;
  if (isRefusal(error.value, "DELEGATION_EXCEEDED")) return delegation;
  if (error.value) return describeApiError(error.value);
  return isContested.value ? changedMeanwhile : undefined;
});

function handleDiscard(): void {
  discard();
  error.value = undefined;
  latestRefusal.value = undefined;
}

/** The API knows the exclusions that the user cannot open only for the stored rule. */
const isPreviewOfDraft = computed(() =>
  ["filter", "grants", "timeZone"].some((field) => field in edits.value),
);
const previewBasis = computed(() => {
  const { filter, timeZone, grants } = content.value;
  return { filter, timeZone, grants, updatedAt: props.rule.updatedAt };
});

async function loadPreview(): Promise<AutomationMatches> {
  if (!isPreviewOfDraft.value || isDefinitionLocked.value) return loadMatches(props.rule.id);
  const previewed = content.value;
  const { filter, timeZone, grants } = previewed;
  latestRefusal.value = undefined;
  try {
    return await previewDraft(props.rule.place, {
      filter,
      timeZone,
      grants,
      exclusions: props.rule.exclusions.map(toBranch),
    });
  } catch (failure) {
    latestRefusal.value = readRefusedRule(failure, previewed);
    throw failure;
  }
}
</script>

<template>
  <div class="space-y-10">
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="space-y-10" novalidate @submit.prevent="submit">
      <AutomationRuleFields
        v-model="content"
        :workspace-id="workspace.id"
        :place="rule.place"
        :refusal="refusal"
        :is-delegation-refused="isRefusal(error, 'DELEGATION_EXCEEDED')"
        :contested="contested"
      >
        <template v-if="isDefinitionLocked" #definition>
          <div class="max-w-3xl space-y-4">
            <p class="text-sm">{{ messages.rule.withheld }}</p>
            <AutomationDefinitionSummary :workspace-id="workspace.id" :rule="rule" />
          </div>
        </template>
      </AutomationRuleFields>
      <div class="max-w-3xl space-y-4">
        <Alert v-if="problem" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <EditControls
          :texts="messages.edit"
          :is-edited="isEdited"
          :was-saved="wasSaved"
          :is-submitting="isSubmitting"
          @discard="handleDiscard"
        />
      </div>
    </form>
    <AutomationMatches :workspace-slug="workspace.slug" :basis="previewBasis" :load="loadPreview" />
  </div>
</template>
