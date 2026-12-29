<script setup lang="ts">
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/**
 * One rule that applies in `place`, with what the user can do about it there: with one of the place itself
 * everything, and with one from above only whether it applies.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place: AutomationPlace;
  rule: AutomationRule;
}>();
/** Something changed. `done` says what the user did, if they did it. */
const emit = defineEmits<{ changed: [done?: string] }>();

const messages = useMessages(automationMessages);
const { namePlace, nameExclusions, findRulesPath, canManage, isArchived } = useAutomationPlaces(
  () => props.workspace,
);
const { excludeBranch, includeBranch } = useAutomationRequests(props.workspace.id);

const isInherited = computed(() => props.rule.place.id !== props.place.id);
const name = computed(() =>
  props.rule.isHidden ? messages.value.list.hidden.title : props.rule.name,
);
const originPath = computed(() =>
  props.rule.isHidden ? undefined : findRulesPath(props.rule.place),
);
const exclusions = computed(() => nameExclusions(props.rule));
/** Only a place above this one can take it back. Of a hidden rule, nobody tells which one it was. */
const isExcludedAbove = computed(
  () =>
    props.rule.isExcluded &&
    !props.rule.isHidden &&
    !props.rule.exclusions.some(({ id }) => id === props.place.id),
);
const canChange = computed(() => props.rule.canEdit && !isArchived(props.rule.place));

/** Whether including the rule changed nothing, because a place above leaves it out too. */
const isStillExcluded = ref(false);
async function toggleExclusion(): Promise<void> {
  const { done } = messages.value.actions;
  isStillExcluded.value = false;
  if (!props.rule.isExcluded) {
    await excludeBranch(props.rule.id, props.place);
    return emit("changed", done.excluded(name.value));
  }
  const { isExcluded } = await includeBranch(props.rule.id, props.place);
  isStillExcluded.value = isExcluded;
  emit("changed", isExcluded ? undefined : done.included(name.value));
}
</script>

<template>
  <li class="space-y-2 py-3 text-sm">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
      <span v-if="rule.isHidden" class="font-medium">{{ name }}</span>
      <NuxtLink
        v-else
        :to="`/${workspace.slug}/automation/${rule.id}`"
        class="inline-flex touch-target items-center rounded-sm font-medium wrap-anywhere underline underline-offset-4"
      >
        {{ name }}
      </NuxtLink>
      <AutomationRuleMarks :rule="rule" />
    </div>

    <p v-if="rule.isHidden" class="max-w-3xl">
      {{ messages.list.hidden.detail(namePlace(rule.place)) }}
    </p>
    <template v-else>
      <!-- An inherited rule can wait for a status that no list of the open place has. -->
      <AutomationEventSummary
        v-if="rule.definition?.trigger"
        :workspace-id="workspace.id"
        :place="rule.place"
        :event="rule.definition.trigger"
      />
      <p v-else>{{ messages.summary.trigger }}: {{ messages.summary.hiddenPart }}</p>
      <p v-if="isInherited" class="text-muted-foreground">
        <NuxtLink
          v-if="originPath"
          :to="originPath"
          class="inline-flex touch-target items-center rounded-sm underline underline-offset-4"
        >
          {{ messages.list.from(namePlace(rule.place)) }}
        </NuxtLink>
        <template v-else>{{ messages.list.from(namePlace(rule.place)) }}</template>
      </p>
      <p v-if="exclusions" class="wrap-anywhere text-muted-foreground">
        {{ messages.list.leavesOut(exclusions) }}
      </p>
      <p v-if="rule.problems.length > 0">{{ messages.list.broken }}</p>
    </template>

    <template v-if="isInherited">
      <p v-if="isExcludedAbove" class="text-muted-foreground">{{ messages.list.excludedAbove }}</p>
      <RowAction
        v-else-if="canManage(place)"
        :label="rule.isExcluded ? messages.actions.include : messages.actions.exclude"
        :subject="name"
        :run="toggleExclusion"
      />
      <p v-if="isStillExcluded" role="alert">{{ messages.actions.stillExcluded }}</p>
    </template>
    <AutomationRuleActions
      v-else-if="canChange"
      :workspace-id="workspace.id"
      :rule="rule"
      @changed="(_, done) => emit('changed', done)"
      @deleted="emit('changed', $event)"
    />
  </li>
</template>
