<script setup lang="ts">
import { transitionCheckMessages } from "~/messages/transitionChecks";

/**
 * Describes a work item that exists only on the page. It offers what `requirements` ask for, so that nobody
 * fills in what makes no difference.
 */
const props = defineProps<{
  workspaceId: string;
  requirements: readonly DescribedRequirement[];
  statuses: readonly WorkflowStatus[];
  /** Whether unfinished sub-items make a difference. */
  hasChildren: boolean;
}>();
const item = defineModel<ItemDraft>({ required: true });

const messages = useMessages(transitionCheckMessages);
const { nameField, nameRelationship } = useRequirementTexts(props.workspaceId);
const relationshipsTitleId = useId();
const conditionsTitleId = useId();
const conditionsHintId = useId();
const idPrefix = useId();

const hiddenCount = computed(() => props.requirements.filter(({ isHidden }) => isHidden).length);
const relationships = computed(() => listAskedRelationships(props.requirements));

/** One text field for each required field and for the review link. */
const textFields = computed(() =>
  props.requirements.flatMap((requirement) => {
    const { kind, key = "", name = key, isHidden } = requirement;
    if (isHidden) return [];
    const subject = toRequirementSubject(requirement);
    const { anyValue, reviewLink, reviewLinkHint } = messages.value;
    if (kind === "review_link") {
      return [{ subject, label: reviewLink, hint: reviewLinkHint, type: "url", longest: 2048 }];
    }
    if (kind !== "field" && kind !== "custom_field") return [];
    const label = kind === "field" ? nameField(key) : name;
    const isDate = kind === "field" && (key === "start_date" || key === "due_date");
    return [{ subject, label, hint: anyValue, type: isDate ? "date" : "text", longest: 10_000 }];
  }),
);

function change(edits: Partial<ItemDraft>): void {
  item.value = { ...item.value, ...edits };
}

function changeValue(subject: string, value: string): void {
  change({ values: { ...item.value.values, [subject]: value } });
}

function setRelationship(key: string, isThere: boolean): void {
  const others = item.value.relationships.filter((each) => each !== key);
  change({ relationships: isThere ? [...others, key] : others });
}
</script>

<template>
  <div class="space-y-6">
    <Alert v-if="hiddenCount > 0">
      <AlertDescription>{{ messages.hidden(hiddenCount) }}</AlertDescription>
    </Alert>

    <div v-if="textFields.length > 0" class="grid items-start gap-4 sm:grid-cols-2">
      <TextField
        v-for="{ subject, label, hint, type, longest } in textFields"
        :key="subject"
        :model-value="item.values[subject] ?? ''"
        :label="label"
        :hint="hint"
        :type="type"
        :maxlength="longest"
        autocomplete="off"
        @update:model-value="changeValue(subject, $event)"
      />
    </div>

    <div
      v-if="relationships.length > 0"
      role="group"
      :aria-labelledby="relationshipsTitleId"
      class="space-y-1"
    >
      <p :id="relationshipsTitleId" class="text-sm font-medium">{{ messages.relationships }}</p>
      <div v-for="key in relationships" :key="key" class="flex items-center gap-2">
        <Checkbox
          :id="`${idPrefix}-${key}`"
          :model-value="item.relationships.includes(key)"
          @update:model-value="setRelationship(key, $event)"
        />
        <Label :for="`${idPrefix}-${key}`" class="touch-target font-normal">
          {{ nameRelationship(key) }}
        </Label>
      </div>
    </div>

    <CheckedSubItems
      v-if="hasChildren"
      :model-value="item.children"
      :statuses="statuses"
      @update:model-value="change({ children: $event })"
    />

    <div
      role="group"
      :aria-labelledby="conditionsTitleId"
      :aria-describedby="conditionsHintId"
      class="space-y-1"
    >
      <p :id="conditionsTitleId" class="text-sm font-medium">{{ messages.conditions }}</p>
      <p :id="conditionsHintId" class="text-sm text-muted-foreground">
        {{ messages.conditionsHint }}
      </p>
      <div class="flex items-center gap-2">
        <Checkbox
          :id="`${idPrefix}-created`"
          :model-value="item.isCreatedByMe"
          @update:model-value="change({ isCreatedByMe: $event })"
        />
        <Label :for="`${idPrefix}-created`" class="touch-target font-normal">
          {{ messages.isCreatedByMe }}
        </Label>
      </div>
      <div class="flex items-center gap-2">
        <Checkbox
          :id="`${idPrefix}-assigned`"
          :model-value="item.isAssignedToMe"
          @update:model-value="change({ isAssignedToMe: $event })"
        />
        <Label :for="`${idPrefix}-assigned`" class="touch-target font-normal">
          {{ messages.isAssignedToMe }}
        </Label>
      </div>
    </div>
  </div>
</template>
