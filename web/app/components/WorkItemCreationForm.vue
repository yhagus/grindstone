<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";
import type { RouteLocationRaw } from "vue-router";

import type { components } from "~/generated/api";
import { workItemCreationMessages } from "~/messages/workItemCreation";
import { workItemMessages } from "~/messages/workItems";

/**
 * What `<WorkItemCreationDialog>` shows: the choice of the list and of a template, the form of that list,
 * and what to do with the input besides creating a work item. `creation` outlives this.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  creation: WorkItemCreationSession;
}>();
/** The user wants to see the work item that was created before. */
const emit = defineEmits<{ open: [target: RouteLocationRaw] }>();

const messages = useMessages(workItemCreationMessages);
const itemTexts = useMessages(workItemMessages);
const explainDraftRefusal = useDraftRefusals();
const toItemLink = useWorkItemLink(props.workspace.slug);
const { nameField } = useWorkItemFieldNames();
const { entries: customFields } = useCustomFields(props.workspace.id);
const { tree } = useWorkspaceTree();
const { namePlace } = useTreeNames();
const {
  session,
  lists,
  list,
  outcome,
  isCreating,
  isSavingDraft,
  canSaveDraft,
  createsAnother,
  saveDraft,
} = props.creation;
const {
  templates,
  failure: templatesFailure,
  reload: reloadTemplates,
} = useOfferedTemplates(props.workspace.id, () => list.value?.id);

/** What to say about where the work item comes from. */
const conversionTexts = computed(() => {
  const { conversion } = messages.value;
  const source = session.value?.conversion?.source;
  return source && isPassageSource(source) ? { ...conversion, ...conversion.passage } : conversion;
});
/** The comment or passage can go before anybody sends the form, so this stands above it and says why it cannot be sent. */
const isSourceGone = computed(() => session.value?.conversionRefusal === "gone");
/** What the API says about the source counts more than what the form can tell from its refusal. */
const refusalText = computed(() => {
  if (isSourceGone.value) return "";
  return session.value?.conversionRefusal && conversionTexts.value.refused.forbidden;
});
const formerKeys = computed(() => session.value?.formerKeys?.join(", ") ?? "");

const anotherId = useId();
const questionId = useId();
const question = useTemplateRef("question");
const top = useTemplateRef("top");
const isBusy = computed(() => isCreating.value || isSavingDraft.value);

const listNames = computed<Record<string, string>>(() => {
  const { value: openTree } = tree;
  if (!openTree) return {};
  const names = lists.value.map((entry) => [entry.id, namePlace(openTree, entry)]);
  // Once a list is chosen, there is no way back to none.
  const none = list.value ? {} : { "": messages.value.list.choose };
  return { ...none, ...Object.fromEntries(names) };
});
const isListLost = computed(
  () => tree.value !== undefined && Boolean(session.value?.listId) && !list.value,
);

/** The template that waits for the user to give up some input. */
const pendingTemplate = shallowRef<WorkItemTemplate>();
/** What the user would give up for the template. */
const contestedNames = computed(() => {
  const { value: template } = pendingTemplate;
  const fields = template ? props.creation.listContestedFields(template) : [];
  return fields.map(nameEnteredField).join(", ");
});
const templateNames = computed<Record<string, string>>(() => ({
  "": messages.value.template.none,
  ...Object.fromEntries((templates.value ?? []).map(({ id, name }) => [id, name])),
}));
const chosenTemplate = computed(() => {
  const chosenId = pendingTemplate.value?.id ?? session.value?.templateId;
  return templates.value?.find(({ id }) => id === chosenId);
});

/** Whether the next form starts at its title. After a choice above it, the focus stays there. */
const startsAtTitle = ref(true);
watch(
  () => session.value?.round,
  () => {
    startsAtTitle.value = true;
    // It was about the form before.
    draftError.value = undefined;
  },
  { flush: "sync" },
);
/** Another form for everything that decides what it starts with. */
const formKey = computed(() => {
  const { round, start } = session.value ?? {};
  return [round, list.value?.id, start?.kind, start?.id, start?.revision].join(":");
});

const notice = computed(() => session.value?.notice);
/** Differs between two notices, so that each is read out, also with the same text. */
const noticeNumber = ref(0);
watch(notice, async (current) => {
  if (!current) return;
  noticeNumber.value += 1;
  startsAtTitle.value = false;
  // The form with the button that had the focus can be gone.
  await nextTick();
  top.value?.focus();
});

function nameEnteredField(field: keyof NewWorkItem): string {
  const key = field === "statusId" ? "status" : toWorkItemFieldKey(field);
  const customField = customFields.value?.find((each) => each.key === key);
  return nameField(key) ?? customField?.name ?? key;
}

function chooseList(listId: string): void {
  startsAtTitle.value = false;
  pendingTemplate.value = undefined;
  props.creation.chooseList(listId, templates.value ?? []);
}

async function chooseTemplate(templateId: string): Promise<void> {
  startsAtTitle.value = false;
  pendingTemplate.value = undefined;
  const template = templates.value?.find(({ id }) => id === templateId);
  if (!template || props.creation.listContestedFields(template).length === 0) {
    return props.creation.chooseTemplate(template);
  }
  pendingTemplate.value = template;
  await nextTick();
  question.value?.focus();
}

function answerQuestion(mayReplace: boolean): void {
  props.creation.chooseTemplate(pendingTemplate.value, !mayReplace);
  pendingTemplate.value = undefined;
  top.value?.focus();
}

const { error: draftError, submit: submitDraft } = useFormSubmission(async () => {
  if (canSaveDraft.value) await saveDraft();
});
const draftProblem = computed(() =>
  draftError.value && !isExplainedByNotice(draftError.value)
    ? explainDraftRefusal(draftError.value)
    : undefined,
);

/** Whether the notice is about the refusal, after which the form continues with something else. */
function isExplainedByNotice(refusal: unknown): boolean {
  const kind = notice.value?.kind;
  if (isRefusal(refusal, "NOT_FOUND")) return kind === "draft-gone";
  // The draft can be gone by the time that its current state is asked for.
  const isAboutChange = kind === "draft-changed" || kind === "draft-gone";
  return isRefusal(refusal, "WORK_ITEM_DRAFT_CHANGED") && isAboutChange;
}
</script>

<template>
  <div v-if="session" ref="top" tabindex="-1" class="min-w-0 space-y-5 outline-none">
    <p role="status" :class="outcome?.kind === 'created' ? 'text-sm wrap-anywhere' : 'sr-only'">
      <template v-if="outcome?.kind === 'created'">
        {{ outcome.key ? itemTexts.create.created(outcome.key) : messages.createdHidden }}
        <Button
          v-if="outcome.key"
          type="button"
          variant="link"
          size="sm"
          class="touch-target px-0"
          @click="emit('open', toItemLink(outcome.key))"
        >
          {{ itemTexts.create.open(outcome.key) }}
        </Button>
      </template>
    </p>
    <Alert v-if="notice" :key="noticeNumber" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ messages.notices[notice.kind] }}</AlertDescription>
    </Alert>

    <Alert v-if="isSourceGone" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ conversionTexts.refused.gone }}</AlertDescription>
    </Alert>
    <p v-if="formerKeys" class="text-sm wrap-anywhere">
      {{ messages.conversion.former(formerKeys) }}
    </p>

    <p v-if="tree && lists.length === 0" role="alert" class="text-sm">
      {{ session.conversion ? messages.conversion.noList : messages.list.none }}
    </p>
    <!-- Another list has a form of its own, which would not hear of a request that is on its way. -->
    <fieldset v-else :disabled="isBusy" class="max-w-xl min-w-0 space-y-5">
      <SelectField
        :model-value="list?.id ?? ''"
        :name="messages.list.label"
        :options="listNames"
        :hint="messages.list.hint"
        :error="isListLost ? messages.list.lost : undefined"
        @update:model-value="chooseList"
      />
      <template v-if="list">
        <LoadFailure v-if="templatesFailure" :error="templatesFailure" @retry="reloadTemplates" />
        <SelectField
          v-else-if="templates && templates.length > 0"
          :model-value="chosenTemplate?.id ?? ''"
          :name="messages.template.label"
          :options="templateNames"
          :hint="chosenTemplate?.description || undefined"
          @update:model-value="chooseTemplate"
        />
        <div
          v-if="pendingTemplate"
          ref="question"
          role="group"
          tabindex="-1"
          :aria-labelledby="questionId"
          class="space-y-3 rounded-md border p-3 outline-none"
        >
          <p :id="questionId" class="text-sm wrap-anywhere">
            {{ messages.template.question(pendingTemplate.name, contestedNames) }}
          </p>
          <div class="flex flex-wrap gap-2">
            <Button type="button" size="sm" class="touch-target" @click="answerQuestion(false)">
              {{ messages.template.keep }}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="touch-target"
              @click="answerQuestion(true)"
            >
              {{ messages.template.replace }}
            </Button>
          </div>
        </div>
      </template>
    </fieldset>

    <WorkItemForm
      v-if="list"
      :key="formKey"
      :entered="session.entered"
      :workspace-id="workspace.id"
      :list-id="list.id"
      :start="session.start"
      :given="session.given"
      :draft-id="session.draft?.id"
      :conversion="session.conversion"
      :refusal-text="refusalText"
      :send-in-turn="creation.send"
      :is-locked="isBusy || pendingTemplate !== undefined || isSourceGone"
      :starts-at-title="startsAtTitle"
      :finish="(item) => creation.finish(item, templates ?? [])"
      @update:entered="creation.enter"
      @start-lost="creation.loseStart"
    >
      <div v-if="!session.conversion" class="flex items-center gap-2">
        <Checkbox :id="anotherId" v-model="createsAnother" />
        <Label :for="anotherId" class="touch-target">{{ messages.another }}</Label>
      </div>
    </WorkItemForm>

    <div v-if="!session.conversion" class="space-y-3 border-t pt-4">
      <p v-if="draftProblem" role="alert" class="text-sm text-destructive">{{ draftProblem }}</p>
      <div class="flex flex-wrap items-center gap-3">
        <Button
          type="button"
          variant="outline"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="!canSaveDraft || isBusy"
          @click="submitDraft"
        >
          {{ isSavingDraft ? messages.draft.saving : messages.draft.save }}
        </Button>
        <Button
          type="button"
          variant="link"
          class="touch-target px-0"
          @click="emit('open', toDraftsPath(workspace.slug))"
        >
          {{ messages.drafts.show }}
        </Button>
      </div>
    </div>
  </div>
</template>
