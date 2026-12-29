<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/** Creates a rule in `place`, disabled unless the user wants otherwise, and opens it. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place: AutomationPlace;
}>();

const messages = useMessages(automationMessages);
const { createRule } = useAutomationRequests(props.workspace.id);
const openFromHere = useNavigationFromHere();
const enableId = useId();
const enableHintId = useId();

const content = shallowRef(EMPTY_RULE);
const exclusions = shallowRef<readonly AutomationRulePlace[]>([]);
const isEnabled = ref(false);
const isCreated = ref(false);
const { refusal, isDelegationRefused, send, previewDraft, explain } = useRuleRefusals(
  props.workspace.id,
  () => content.value,
);

reportUnsavedEdits(
  computed(
    () =>
      !isCreated.value &&
      (!isSameContent(EMPTY_RULE, content.value) || exclusions.value.length > 0 || isEnabled.value),
  ),
);

async function create(sent: AutomationContent): Promise<void> {
  const { id } = await createRule(props.place, {
    name: sent.name,
    enabled: isEnabled.value,
    definition: toDefinition(sent),
    grants: sent.grants,
    exclusions: exclusions.value.map(toBranch),
  });
  // Nothing in the form is worth a question any more, which the page has to know before it is left.
  isCreated.value = true;
  await nextTick();
  await openFromHere(`/${props.workspace.slug}/automation/${id}`);
}

const { isSubmitting, error, submit } = useFormSubmission(() => send(create));
const problem = computed(() => (error.value ? explain(error.value) : undefined));
const exclusionsError = computed(() =>
  refusal.value && readRuleProblems(refusal.value.paths).exclusions
    ? messages.value.exclusions.refused
    : undefined,
);

const previewBasis = computed(() => {
  const { filter, timeZone, grants } = content.value;
  return { filter, timeZone, grants, exclusions: exclusions.value };
});

function exclude(branch: AutomationRulePlace): Promise<void> {
  exclusions.value = [...exclusions.value, branch];
  return Promise.resolve();
}

function include(branch: AutomationRulePlace): Promise<void> {
  exclusions.value = exclusions.value.filter(({ id }) => id !== branch.id);
  return Promise.resolve();
}
</script>

<template>
  <div class="space-y-10">
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form class="space-y-10" novalidate @submit.prevent="submit">
      <AutomationRuleFields
        v-model="content"
        :workspace-id="workspace.id"
        :place="place"
        :refusal="refusal"
        :is-delegation-refused="isDelegationRefused"
      />
      <AutomationExclusions
        v-if="place.kind !== 'list'"
        :workspace="workspace"
        :place="place"
        :exclusions="exclusions"
        can-edit
        :hint="messages.exclusions.unsaved"
        :error="exclusionsError"
        :exclude="exclude"
        :include="include"
      />
      <div class="max-w-3xl space-y-4">
        <div class="space-y-1">
          <div class="flex items-center gap-3">
            <Checkbox :id="enableId" v-model="isEnabled" :aria-describedby="enableHintId" />
            <Label :for="enableId" class="touch-target font-normal">
              {{ messages.create.enable }}
            </Label>
          </div>
          <p :id="enableHintId" class="text-sm text-muted-foreground">
            {{ messages.create.enableHint }}
          </p>
        </div>
        <Alert v-if="problem" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
        </Button>
      </div>
    </form>
    <AutomationMatches
      :workspace-slug="workspace.slug"
      :basis="previewBasis"
      :load="() => previewDraft(place, exclusions)"
    />
  </div>
</template>
