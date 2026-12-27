<script setup lang="ts">
import { transitionRequirementMessages } from "~/messages/transitionRequirements";

/** Describes a requirement to add to a transition that has `existing` already. */
const props = defineProps<{ existing: readonly RequirementContent[] }>();
const emit = defineEmits<{ add: [requirement: RequirementContent] }>();

const messages = useMessages(transitionRequirementMessages);
const { nameField, nameRelationship } = useRequirementTexts();
const form = useTemplateRef("form");

const kind = ref<RequirementKind>("field");
/** The kind that the form started with, which is that of the last requirement added. */
const startKind = ref(kind.value);
const key = ref("");
const name = ref("");
const wasTried = ref(false);
reportUnsavedEdits(
  computed(() => kind.value !== startKind.value || key.value !== "" || name.value !== ""),
);

const described = computed<RequirementContent>(() => {
  switch (kind.value) {
    case "field":
    case "relationship":
      return { kind: kind.value, key: key.value };
    case "custom_field":
      return { kind: kind.value, key: key.value.trim(), name: name.value.trim() };
    default:
      return { kind: kind.value };
  }
});
const usedSubjects = computed(() => new Set(props.existing.map(toRequirementSubject)));
const isUsed = computed(() => usedSubjects.value.has(toRequirementSubject(described.value)));

/** The fields or relationships that the transition does not require yet. */
const choices = computed<Record<string, string>>(() => {
  const isAboutField = kind.value === "field";
  const keys = isAboutField ? STANDARD_FIELDS : RELATIONSHIP_KINDS;
  const describeKey = isAboutField ? nameField : nameRelationship;
  const unused = keys.filter(
    (each) => !usedSubjects.value.has(toRequirementSubject({ kind: kind.value, key: each })),
  );
  return Object.fromEntries(unused.map((each) => [each, describeKey(each)]));
});
const hasChoices = computed(() => Object.keys(choices.value).length > 0);

/** What is wrong with each field of the form. */
const errors = computed<{ key?: string; name?: string }>(() => {
  const { exists, keyInvalid, nameInvalid, incomplete } = messages.value.edit;
  if (isUsed.value) return { key: exists };
  if (kind.value === "custom_field") {
    const { key: fieldKey = "", name: fieldName = "" } = described.value;
    const invalid = findCustomFieldProblem(fieldKey, fieldName);
    if (invalid === "key") return { key: keyInvalid };
    return invalid === "name" ? { name: nameInvalid } : {};
  }
  return described.value.key === "" ? { key: incomplete } : {};
});
const shownErrors = computed(() => (wasTried.value ? errors.value : {}));

function clear(): void {
  key.value = "";
  name.value = "";
  wasTried.value = false;
}

watch(kind, clear);

async function handleSubmit(): Promise<void> {
  if (Object.keys(errors.value).length > 0) {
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
    <SelectField
      v-if="kind === 'field' || kind === 'relationship'"
      v-model="key"
      :name="kind === 'field' ? messages.edit.field : messages.edit.relationship"
      :options="{ '': messages.edit.choose, ...choices }"
      :hint="hasChoices ? undefined : messages.edit.allUsed"
      :error="hasChoices ? shownErrors.key : undefined"
    />
    <template v-else-if="kind === 'custom_field'">
      <TextField
        v-model="name"
        :label="messages.edit.name"
        name="requirement-field-name"
        autocomplete="off"
        :error="shownErrors.name"
      />
      <TextField
        v-model="key"
        :label="messages.edit.key"
        name="requirement-field-key"
        autocapitalize="none"
        autocomplete="off"
        spellcheck="false"
        :hint="messages.edit.keyHint"
        :error="shownErrors.key"
      />
    </template>
    <div v-else class="space-y-1 text-sm sm:self-center">
      <p class="text-muted-foreground">
        {{ kind === "review_link" ? messages.edit.reviewLinkHint : messages.edit.childrenHint }}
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
