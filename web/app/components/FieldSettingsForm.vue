<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { fieldSettingsMessages } from "~/messages/fieldSettings";

/**
 * Edits which custom fields the work items of a project or list have, above a preview of their form.
 * `projectConfiguration` is what counts in the project of a list, as far as the user can open that.
 */
const props = defineProps<{
  workspaceId: string;
  place: FieldPlace;
  configuration: FieldConfiguration;
  definitions: readonly CustomField[];
  projectConfiguration?: FieldConfiguration;
}>();

const messages = useMessages(fieldSettingsMessages);
const { describeApiError } = useApiErrorMessages();
const {
  rows,
  addable,
  add,
  decide,
  change,
  formFields,
  isEdited,
  isSaved,
  isContested,
  save,
  readRejections,
  discard,
} = useFieldActivations({
  workspaceId: props.workspaceId,
  place: props.place,
  readConfiguration: () => props.configuration,
  readDefinitions: () => props.definitions,
  readProjectConfiguration: () => props.projectConfiguration,
});
reportUnsavedEdits(isEdited);
const listId = computed(() => (props.place.kind === "list" ? props.place.id : undefined));
const { isSubmitting, error, submit } = useFormSubmission(save);

const rejections = computed(() => readRejections(error.value));
const problem = computed(() => {
  const { changedMeanwhile, rejected } = messages.value;
  if (isRefusal(error.value, "FIELD_CONFIGURATION_CHANGED")) return changedMeanwhile;
  if (rejections.value.size > 0) return rejected;
  if (error.value) return describeApiError(error.value);
  return isContested.value ? changedMeanwhile : undefined;
});

const chosenId = ref("");
const addedName = ref<string>();
const list = useTemplateRef("list");
const choices = computed<Record<string, string>>(() => ({
  "": messages.value.add.choose,
  ...Object.fromEntries(addable.value.map(({ id, name, key }) => [id, `${name} (${key})`])),
}));

async function handleAdd(): Promise<void> {
  const field = addable.value.find(({ id }) => id === chosenId.value);
  if (!field) return;
  add(field.id);
  addedName.value = field.name;
  chosenId.value = "";
  await nextTick();
  list.value?.querySelector<HTMLElement>(`[data-field="${field.id}"] select`)?.focus();
}

function handleDiscard(): void {
  discard();
  error.value = undefined;
  addedName.value = undefined;
}
</script>

<template>
  <div class="space-y-8">
    <form class="space-y-5" novalidate @submit.prevent="submit">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>

      <p v-if="rows.length === 0" class="text-sm text-muted-foreground">
        {{ messages.noFields[place.kind] }}
      </p>
      <ul v-else ref="list" class="divide-y border-y">
        <li v-for="row in rows" :key="row.field.id" :data-field="row.field.id">
          <FieldActivationRow
            :workspace-id="workspaceId"
            :kind="place.kind"
            :row="row"
            :list-id="listId"
            :rejection="rejections.get(row.field.id)"
            @decide="decide(row.field.id, $event)"
            @change="change(row.field.id, $event)"
          />
        </li>
      </ul>

      <div v-if="addable.length > 0" class="flex flex-wrap items-end gap-3">
        <SelectField
          v-model="chosenId"
          class="min-w-0 grow sm:max-w-xs"
          :name="messages.add.name"
          :options="choices"
        />
        <Button
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="!chosenId"
          @click="handleAdd"
        >
          {{ messages.add.submit }}
        </Button>
      </div>
      <p v-else-if="definitions.length === 0" class="text-sm text-muted-foreground">
        {{ messages.noDefinitions }}
      </p>
      <p role="status" class="sr-only">{{ addedName && messages.add.added(addedName) }}</p>

      <EditControls
        :texts="messages"
        :is-edited="isEdited"
        :was-saved="isSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
    </form>
    <FieldFormPreview :fields="formFields" :is-unsaved="isEdited" :list-id="listId" />
  </div>
</template>
