<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/**
 * Accepts an intake request into a list. The user can choose another list than the intended one and keeps what
 * they entered. `send` throws when the API refuses it.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  request: IntakeRequest;
  send: (values: IntakeAcceptanceValues) => Promise<void>;
  /** Whether the request can no longer be accepted. The input stays to be read. */
  isLocked: boolean;
}>();
const emit = defineEmits<{ cancelled: [] }>();

const messages = useMessages(triageMessages);
const { tree } = useWorkspaceTree();
const { nameDestination } = useTreeNames();
const frame = useTemplateRef("frame");

const lists = computed(() =>
  tree.value ? listCreatableLists(tree.value, props.projectId) : undefined,
);
const chosenId = ref(props.request.destination?.id ?? "");
const listId = computed(() =>
  lists.value?.some(({ id }) => id === chosenId.value) ? chosenId.value : "",
);
const listNames = computed<Record<string, string>>(() => {
  const { value: known } = tree;
  const names = known
    ? (lists.value ?? []).map((list) => [list.id, nameDestination(known, list)])
    : [];
  // Once a list is chosen, there is no way back to none.
  const none = listId.value ? {} : { "": messages.value.acceptance.chooseList };
  return { ...none, ...Object.fromEntries(names) };
});

/** The list that the API did not take. */
const refusedListId = ref<string>();
const listError = computed(() => {
  const { listRefused, intendedGone } = messages.value.acceptance;
  if (refusedListId.value === chosenId.value) return listRefused;
  return listId.value ? undefined : intendedGone;
});

/** What the user entered, for the form of another list too. */
const entered = shallowRef<Partial<NewWorkItem>>({});
reportUnsavedEdits(computed(() => Object.keys(entered.value).length > 0));

function chooseList(id: string): void {
  chosenId.value = id;
  refusedListId.value = undefined;
}

async function accept(values: IntakeAcceptanceValues): Promise<void> {
  refusedListId.value = undefined;
  try {
    await props.send(values);
  } catch (refusal) {
    const isListRefused =
      rejectedFields(refusal).includes("listId") ||
      isRefusal(refusal, "INTAKE_DESTINATION_UNAVAILABLE");
    if (isListRefused) {
      refusedListId.value = values.listId;
      await nextTick();
      frame.value?.querySelector("select")?.focus();
    }
    throw refusal;
  }
}
</script>

<template>
  <div ref="frame" class="max-w-xl space-y-5">
    <p class="text-sm text-muted-foreground">
      {{ request.isAnonymous ? messages.acceptance.detailAnonymous : messages.acceptance.detail }}
    </p>
    <p v-if="lists?.length === 0" role="alert" class="text-sm">{{ messages.acceptance.noList }}</p>
    <SelectField
      v-else-if="lists"
      :model-value="listId"
      :name="messages.acceptance.list"
      :options="listNames"
      :error="listError"
      @update:model-value="chooseList"
    />
    <IntakeAcceptanceForm
      v-if="listId"
      :key="listId"
      v-model:entered="entered"
      :workspace-id="workspaceId"
      :list-id="listId"
      :request="request"
      :send="accept"
      :is-locked="isLocked"
    />
    <Button type="button" variant="outline" class="touch-target" @click="emit('cancelled')">
      {{ isLocked ? messages.review.discard : messages.review.cancel }}
    </Button>
  </div>
</template>
