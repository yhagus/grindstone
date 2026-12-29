<script setup lang="ts">
import { buttonVariants } from "~/components/ui/button";
import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

/**
 * The automation rules of one place, for the page about it: its own, those from above that apply there too, and
 * a check of what they would do with a work item.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place: AutomationPlace;
}>();

const messages = useMessages(automationMessages);
const { rules, failure, reload } = useAutomationRules(props.workspace.id, props.place);
const { statuses } = useAutomationStatuses(props.workspace.id, props.place);
const { canManage } = useAutomationPlaces(() => props.workspace);
useReadOnReturn(reload);
const id = useId();
const notice = useTemplateRef("notice");
/** What the user did last, which is read out. */
const done = ref("");

const ownRules = computed(() => rules.value?.filter((rule) => rule.place.id === props.place.id));
const inheritedRules = computed(
  () => rules.value?.filter((rule) => rule.place.id !== props.place.id) ?? [],
);
const isForbidden = computed(() => isRefusal(failure.value, "AUTH_FORBIDDEN"));

async function handleChange(what = ""): Promise<void> {
  const { activeElement } = document;
  done.value = what;
  await reload();
  await nextTick();
  // The row of a deleted rule is gone, and with it the button that had the focus.
  if (activeElement && !activeElement.isConnected) notice.value?.focus();
}
</script>

<template>
  <p v-if="isForbidden">{{ messages.notPermitted }}</p>
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!rules" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
  <div v-else class="space-y-10">
    <p
      ref="notice"
      role="status"
      tabindex="-1"
      class="text-sm outline-none"
      :class="{ 'sr-only': !done }"
    >
      {{ done }}
    </p>
    <section :aria-labelledby="`${id}-own`" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 :id="`${id}-own`" class="text-xl font-semibold">
          {{ messages.list.own[place.kind] }}
        </h2>
        <NuxtLink
          v-if="canManage(place)"
          :to="toRuleCreation(workspace.slug, place)"
          :class="buttonVariants({ class: 'touch-target' })"
        >
          {{ messages.list.create }}
        </NuxtLink>
      </div>
      <ul v-if="ownRules?.length" class="divide-y border-y">
        <AutomationRuleRow
          v-for="rule in ownRules"
          :key="rule.id"
          :workspace="workspace"
          :place="place"
          :rule="rule"
          :statuses="statuses"
          @changed="handleChange"
        />
      </ul>
      <p v-else class="text-sm text-muted-foreground">{{ messages.list.noOwn }}</p>
    </section>

    <section
      v-if="place.kind !== 'workspace'"
      :aria-labelledby="`${id}-inherited`"
      class="space-y-4"
    >
      <div class="space-y-1">
        <h2 :id="`${id}-inherited`" class="text-xl font-semibold">{{ messages.list.inherited }}</h2>
        <p v-if="inheritedRules.length > 0" class="text-sm text-muted-foreground">
          {{ messages.list.inheritedDetail }}
        </p>
      </div>
      <ul v-if="inheritedRules.length > 0" class="divide-y border-y">
        <AutomationRuleRow
          v-for="rule in inheritedRules"
          :key="rule.id"
          :workspace="workspace"
          :place="place"
          :rule="rule"
          :statuses="statuses"
          @changed="handleChange"
        />
      </ul>
      <p v-else class="text-sm text-muted-foreground">{{ messages.list.noInherited }}</p>
    </section>

    <AutomationEventPreview :workspace="workspace" :place="place" />
  </div>
</template>
