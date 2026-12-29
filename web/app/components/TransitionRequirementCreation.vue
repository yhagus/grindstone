<script setup lang="ts">
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/** Describes a requirement to add to a transition that has `existing` already. */
const props = defineProps<{
  workspaceId: string;
  existing: readonly EditedRequirement[];
}>();
const emit = defineEmits<{ add: [requirement: EditedRequirement] }>();

const messages = useMessages(transitionRequirementMessages);
const { nameField } = useRequirementTexts(props.workspaceId);
const form = useTemplateRef("form");
const {
  entries: customFields,
  failure: customFieldsFailure,
  reload: reloadCustomFields,
} = useCustomFields(props.workspaceId);
const {
  entries: relationshipKinds,
  failure: relationshipKindsFailure,
  reload: reloadRelationshipKinds,
} = useRelationshipKinds(props.workspaceId);
useReadOnReturn(() => Promise.all([reloadCustomFields(), reloadRelationshipKinds()]), 2);

const kind = ref<RequirementKind>("field");
/** The kind that the form started with, which is that of the last requirement added. */
const startKind = ref(kind.value);
const key = ref("");
const wasTried = ref(false);
reportUnsavedEdits(computed(() => kind.value !== startKind.value || key.value !== ""));

const described = computed<EditedRequirement>(() => {
  switch (kind.value) {
    case "field":
    case "relationship":
      return { kind: kind.value, key: key.value };
    case "custom_field":
      return {
        kind: kind.value,
        key: key.value,
        name: customFields.value?.find((field) => field.key === key.value)?.name,
      };
    case "approval":
      return { kind: kind.value, approval: startApprovalPolicy() };
    default:
      return { kind: kind.value };
  }
});
const usedSubjects = computed(() => new Set(props.existing.map(toRequirementSubject)));
const isUsed = computed(() => usedSubjects.value.has(toRequirementSubject(described.value)));

/** The keys that a requirement of the chosen kind can have, with their names. Empty when it has no key. */
function listKeys(): [key: string, name: string][] {
  switch (kind.value) {
    case "field":
      return STANDARD_FIELDS.map((each) => [each, nameField(each)]);
    case "relationship":
      return listReadings(relationshipKinds.value ?? []).map((reading) => [
        reading.key,
        reading.name,
      ]);
    case "custom_field":
      return (customFields.value ?? []).map((field) => [field.key, `${field.name} (${field.key})`]);
    default:
      return [];
  }
}

/** The fields or relationships that the transition does not require yet. */
const choices = computed<Record<string, string>>(() => {
  const unused = listKeys().filter(
    ([each]) => !usedSubjects.value.has(toRequirementSubject({ kind: kind.value, key: each })),
  );
  return Object.fromEntries(unused);
});
const hasChoices = computed(() => Object.keys(choices.value).length > 0);

const keyHint = computed(() => {
  if (hasChoices.value) return undefined;
  if (listKeys().length > 0) return messages.value.edit.allUsed;
  const { noCustomFields, noRelationships } = messages.value.edit;
  return kind.value === "custom_field" ? noCustomFields : noRelationships;
});

/** How far the choices that the workspace defines are loaded. `undefined` for the kinds without any. */
const loading = computed(() => {
  const { loadingCustomFields, loadingRelationships } = messages.value.edit;
  switch (kind.value) {
    case "custom_field":
      return {
        isDone: customFields.value !== undefined,
        text: loadingCustomFields,
        failure: customFieldsFailure.value,
        retry: reloadCustomFields,
      };
    case "relationship":
      return {
        isDone: relationshipKinds.value !== undefined,
        text: loadingRelationships,
        failure: relationshipKindsFailure.value,
        retry: reloadRelationshipKinds,
      };
    default:
      return undefined;
  }
});

/** What a requirement without a key means. */
const kindHint = computed(() => {
  const { reviewLinkHint, childrenHint, approvalHint } = messages.value.edit;
  if (kind.value === "approval") return approvalHint;
  return kind.value === "review_link" ? reviewLinkHint : childrenHint;
});

const keyName = computed(() => {
  const { field, relationship, customField } = messages.value.edit;
  if (kind.value === "custom_field") return customField;
  return kind.value === "field" ? field : relationship;
});

/** What is wrong with the chosen key. */
const problem = computed(() => {
  const { exists, incomplete } = messages.value.edit;
  if (isUsed.value) return exists;
  // A chosen field or kind of relationship can be deleted before the user adds it.
  const isMissing = described.value.key !== undefined && !(key.value in choices.value);
  return isMissing ? incomplete : undefined;
});
const shownProblem = computed(() => (wasTried.value ? problem.value : undefined));

function clear(): void {
  key.value = "";
  wasTried.value = false;
}

watch(kind, clear);

async function handleSubmit(): Promise<void> {
  if (problem.value) {
    wasTried.value = true;
    await nextTick();
    form.value?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
    return;
  }
  emit("add", described.value);
  startKind.value = kind.value;
  clear();
}
</script>

<template>
  <form
    ref="form"
    class="grid max-w-3xl items-start gap-4 sm:grid-cols-2"
    novalidate
    @submit.prevent="handleSubmit"
  >
    <SelectField v-model="kind" :name="messages.edit.kind" :options="messages.kinds" />
    <LoadFailure v-if="loading?.failure" :error="loading.failure" @retry="loading.retry" />
    <p v-else-if="loading && !loading.isDone" role="status" class="text-sm text-muted-foreground">
      {{ loading.text }}
    </p>
    <SelectField
      v-else-if="described.key !== undefined"
      v-model="key"
      :name="keyName"
      :options="{ '': messages.edit.choose, ...choices }"
      :hint="keyHint"
      :error="hasChoices ? shownProblem : undefined"
    />
    <div v-else class="space-y-1 text-sm sm:self-center">
      <p class="text-muted-foreground">
        {{ kindHint }}
      </p>
      <p v-if="isUsed">{{ messages.edit.exists }}</p>
    </div>
    <Button
      type="submit"
      variant="outline"
      class="touch-target justify-self-start aria-disabled:opacity-50 sm:col-span-2"
      :aria-disabled="isUsed"
    >
      {{ messages.edit.submit }}
    </Button>
  </form>
</template>
