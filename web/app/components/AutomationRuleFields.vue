<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/**
 * Everything that users edit of a rule, for a form around it: its name, its event, its conditions, its actions
 * and its permissions. `refusal` is what the API refused last, or what keeps a stored rule from doing anything.
 * Each part of it is marked until the user edits that. `contested` has what is stored now in the edited parts
 * that somebody else changed too. The slot replaces the event, the conditions and the actions for somebody who
 * may not view all of them.
 */
const props = defineProps<{
  workspaceId: string;
  /** Where the rule belongs. */
  place: AutomationRulePlace;
  refusal?: RefusedRule;
  /** Whether the user would pass on more than they may. */
  isDelegationRefused: boolean;
  contested?: Partial<AutomationContent>;
}>();
const content = defineModel<AutomationContent>({ required: true });
defineSlots<{ definition?(): unknown }>();

const messages = useMessages(automationMessages);
const { describeGrant } = useAutomationTexts(props.workspaceId);
const id = useId();
const queryPlace: QueryPlace = { ...toBranch(props.place), hasNoViewer: true };

function replace(edits: Partial<AutomationContent>): void {
  content.value = applyEdits(content.value, edits);
}

const { draft: filter, findDraft } = useFilterDraft(
  computed({
    get: () => content.value.filter,
    set: (expression) => replace({ filter: expression }),
  }),
);
const refusedFilter = computed(() => findDraft(props.refusal?.content.filter));

const problems = computed(() => readRuleProblems(props.refusal?.paths ?? []));
/** A field can be refused for a permission that the rule lacks, so another choice of these settles that. */
const areGrantsRefused = computed(() => props.refusal?.content.grants === content.value.grants);

const nameError = computed(() => {
  if (!problems.value.name || props.refusal?.content.name !== content.value.name) return undefined;
  const { nameInvalid, placeFull } = messages.value.fields;
  const isValid = content.value.name !== "" && content.value.name.length <= MOST_RULE_NAME;
  return isValid ? placeFull : nameInvalid;
});
const nameHint = computed(() =>
  props.contested?.name === undefined
    ? undefined
    : messages.value.edit.storedNow(props.contested.name),
);
const triggerProblems = computed(() =>
  props.refusal?.content.trigger === content.value.trigger
    ? problems.value.trigger.filter((member) => member !== "field" || areGrantsRefused.value)
    : [],
);
const filterProblems = computed(() =>
  problems.value.filter.filter((path) => !path.endsWith(".field") || areGrantsRefused.value),
);
const timeZoneError = computed(() =>
  problems.value.timeZone && props.refusal?.content.timeZone === content.value.timeZone
    ? messages.value.fields.timeZone.invalid
    : undefined,
);
const grantsError = computed(() => {
  const { delegation, invalid } = messages.value.fields.grants;
  if (props.isDelegationRefused) return delegation;
  return areGrantsRefused.value && problems.value.grants ? invalid : undefined;
});
const missingGrants = computed(() => listMissingGrants(content.value));

const timeZones = computed(() => {
  const { workspace, other } = messages.value.fields.timeZone.default;
  return {
    // The API keeps the zone of a stored rule when none is sent, so only a new rule can start without one.
    ...(content.value.timeZone === "" && {
      "": props.place.kind === "workspace" ? workspace : other,
    }),
    ...nameTimeZones(content.value.timeZone),
  };
});
</script>

<template>
  <TextField
    :model-value="content.name"
    :label="messages.fields.name"
    name="rule-name"
    autocomplete="off"
    class="max-w-md"
    :hint="nameHint"
    :error="nameError"
    @update:model-value="replace({ name: $event })"
  />

  <slot name="definition">
    <section :aria-labelledby="`${id}-trigger`" class="max-w-3xl space-y-4">
      <div class="space-y-1">
        <h2 :id="`${id}-trigger`" class="text-xl font-semibold">
          {{ messages.fields.trigger.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.fields.trigger.detail }}</p>
        <p v-if="contested && 'trigger' in contested" class="text-sm">
          {{ messages.edit.contested }}
        </p>
      </div>
      <AutomationEventFields
        :model-value="content.trigger"
        :workspace-id="workspaceId"
        :place="place"
        :problems="triggerProblems"
        :any-status="messages.fields.trigger.anyStatus"
        @update:model-value="replace({ trigger: $event })"
      />
    </section>

    <section :aria-labelledby="`${id}-filter`" class="max-w-3xl space-y-4">
      <div class="space-y-1">
        <h2 :id="`${id}-filter`" class="text-xl font-semibold">
          {{ messages.fields.filter.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.fields.filter.detail }}</p>
        <p v-if="contested && 'filter' in contested" class="text-sm">
          {{ messages.edit.contested }}
        </p>
      </div>
      <WorkItemFilterFields
        v-model="filter"
        :workspace-id="workspaceId"
        :place="queryPlace"
        :refused="refusedFilter"
        :problems="filterProblems"
      />
    </section>

    <section :aria-labelledby="`${id}-actions`" class="max-w-3xl space-y-4">
      <div class="space-y-1">
        <h2 :id="`${id}-actions`" class="text-xl font-semibold">
          {{ messages.fields.actions.title }}
        </h2>
        <p class="text-sm text-muted-foreground">{{ messages.fields.actions.detail }}</p>
        <p v-if="contested && 'actions' in contested" class="text-sm">
          {{ messages.edit.contested }}
        </p>
      </div>
      <AutomationActions
        :model-value="content.actions"
        :workspace-id="workspaceId"
        :held="content.grants"
        :refused="refusal?.content.actions ?? []"
        :problems="problems.actions"
        :is-count-refused="problems.actionCount"
        @update:model-value="replace({ actions: $event })"
      />
      <SelectField
        :model-value="content.timeZone"
        class="max-w-md"
        :name="messages.fields.timeZone.name"
        :options="timeZones"
        :hint="messages.fields.timeZone.hint"
        :error="timeZoneError"
        @update:model-value="replace({ timeZone: $event })"
      />
    </section>
  </slot>

  <section :aria-labelledby="`${id}-grants`" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="`${id}-grants`" class="text-xl font-semibold">{{ messages.fields.grants.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.fields.grants.detail }}</p>
      <p v-if="contested && 'grants' in contested" class="text-sm">
        {{ messages.edit.contested }}
      </p>
    </div>
    <AutomationGrants
      :model-value="content.grants"
      :missing="$slots.definition ? [] : missingGrants"
      :describe-grant="describeGrant"
      :error="grantsError"
      @update:model-value="replace({ grants: $event })"
    />
  </section>
</template>
