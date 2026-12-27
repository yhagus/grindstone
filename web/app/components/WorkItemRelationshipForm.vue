<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { relationshipMessages } from "~/messages/relationships";

/**
 * Links the open work item to another one. Without `canEdit`, it shows only input that can no longer be
 * saved, until the user discards that.
 */
const props = defineProps<{
  workspaceId: string;
  itemId: string;
  openItem: OpenWorkItem;
  canEdit: boolean;
  link: (relationship: NewRelationship) => Promise<Relationship>;
}>();
const emit = defineEmits<{ linked: [relationship: string, item: string] }>();

const messages = useMessages(relationshipMessages);
const { describeApiError } = useApiErrorMessages();
const revealSection = useSectionReveal();
const formId = useId();
const frame = useTemplateRef("frame");
const {
  entries: kinds,
  failure: kindsFailure,
  reload: reloadKinds,
} = useRelationshipKinds(props.workspaceId);
onScopeDispose(onTabReturn(() => void reloadKinds()));

const isOpen = ref(false);
const chosenKey = ref("");
/** The other work item, or nothing. */
const chosenIds = shallowRef<readonly string[]>([]);
/** Whether the user tried to send the form as it is, which tells them what is missing. */
const wasTried = ref(false);
/** Another number starts the search afresh. */
const searchNumber = ref(0);

const readings = computed(() => listReadings(kinds.value ?? []));
const reading = computed(() => readings.value.find(({ key }) => key === chosenKey.value));
const options = computed<Record<string, string>>(() => ({
  "": messages.value.add.choose,
  ...Object.fromEntries(readings.value.map(({ key, name }) => [key, name])),
}));

const hasInput = computed(() => chosenKey.value !== "" || chosenIds.value.length > 0);
const isInputLost = computed(() => !props.canEdit && hasInput.value);
reportUnsavedEdits(hasInput);
const { nameReference } = useWorkItemReferences(props.workspaceId, () =>
  isInputLost.value ? chosenIds.value : [],
);
const lostInput = computed(() =>
  [reading.value?.name, ...chosenIds.value.map(nameReference)].filter(Boolean).join(" – "),
);
watch(isInputLost, (isLost) => {
  if (isLost) void revealSection();
});

function clear(): void {
  chosenKey.value = "";
  chosenIds.value = [];
  wasTried.value = false;
  searchNumber.value += 1;
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const sent = reading.value;
  const sentIds = chosenIds.value;
  const [itemId] = sentIds;
  if (!sent || !itemId) return;
  try {
    const { kindId, direction } = sent;
    const { item } = await props.link({ kindId, direction, itemId });
    emit("linked", sent.name, nameWorkItem(item));
  } catch (failure) {
    if (rejectedFields(failure).includes("kindId")) await reloadKinds();
    throw failure;
  }
  // The user may have gone on while the request was on its way.
  if (chosenKey.value === sent.key && chosenIds.value === sentIds) clear();
});
// The reason was about the previous choice.
watch([chosenKey, chosenIds], () => {
  error.value = undefined;
});

const readingError = computed(() => {
  const { kindGone, chooseReading } = messages.value.add;
  if (rejectedFields(error.value).includes("kindId")) return kindGone;
  return wasTried.value && !reading.value ? chooseReading : undefined;
});
const itemError = computed(() => {
  const { itemRefused, chooseItem } = messages.value.add;
  if (rejectedFields(error.value).includes("itemId")) return itemRefused;
  return wasTried.value && chosenIds.value.length === 0 ? chooseItem : undefined;
});
/** Why the API refused the link, when that is about neither field. */
const problem = computed(() => {
  if (!error.value || readingError.value || itemError.value) return undefined;
  const { add, forbidden, archived } = messages.value;
  if (isRefusal(error.value, "RELATIONSHIP_EXISTS")) return add.exists;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) return forbidden;
  if (isRefusal(error.value, "PROJECT_ARCHIVED")) return archived;
  return describeApiError(error.value);
});

async function handleSubmit(event: Event): Promise<void> {
  wasTried.value = true;
  if (reading.value && chosenIds.value.length > 0) return submit(event);
  await nextTick();
  frame.value?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus();
}

async function discard(): Promise<void> {
  clear();
  await nextTick();
  frame.value?.focus();
}

props.openItem.registerSectionControls("relationships", async () => {
  isOpen.value = true;
  await revealSection();
  const control = frame.value?.querySelector("select") ?? frame.value;
  control?.focus();
});
</script>

<template>
  <div ref="frame" tabindex="-1" class="space-y-4 outline-none">
    <template v-if="canEdit">
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        :aria-expanded="isOpen"
        :aria-controls="formId"
        @click="isOpen = !isOpen"
      >
        {{ isOpen ? messages.add.close : messages.add.open }}
      </Button>
      <!-- The API validates the fields, so the browser's own messages are turned off. -->
      <form
        v-show="isOpen"
        :id="formId"
        class="max-w-lg space-y-4 rounded-md border p-3"
        novalidate
        @submit.prevent="handleSubmit"
      >
        <LoadFailure v-if="kindsFailure" :error="kindsFailure" @retry="reloadKinds" />
        <p v-else-if="!kinds" role="status" class="text-muted-foreground">
          {{ messages.add.loadingKinds }}
        </p>
        <p v-else-if="kinds.length === 0">{{ messages.add.noKinds }}</p>
        <template v-else>
          <SelectField
            :model-value="reading?.key ?? ''"
            :name="messages.add.reading"
            :options="options"
            :error="readingError"
            @update:model-value="chosenKey = $event"
          />
          <WorkItemPicker
            :key="searchNumber"
            v-model="chosenIds"
            :workspace-id="workspaceId"
            :label="messages.add.item"
            :most="1"
            :excluded-ids="[itemId]"
            :error="itemError"
          />
          <Alert v-if="problem" variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription>{{ problem }}</AlertDescription>
          </Alert>
          <Button
            type="submit"
            size="sm"
            class="touch-target aria-disabled:opacity-50"
            :aria-disabled="isSubmitting"
          >
            {{ isSubmitting ? messages.add.submitting : messages.add.submit }}
          </Button>
        </template>
      </form>
    </template>
    <Alert v-else-if="isInputLost" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>
        <p>{{ messages.add.permissionLost }}</p>
        <p class="wrap-anywhere text-foreground">{{ lostInput }}</p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="mt-2 touch-target text-foreground"
          @click="discard"
        >
          {{ messages.add.discard }}
        </Button>
      </AlertDescription>
    </Alert>
  </div>
</template>
