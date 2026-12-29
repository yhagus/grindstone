<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { trashMessages } from "~/messages/trash";

/**
 * Restores a folder, list or page to another place in its project. `refusal` is why it could not return to its
 * former one. The choices always follow the tree, so whatever is gone from it can no longer be chosen.
 */
const props = defineProps<{
  item: TrashedItem;
  refusal: unknown;
  restore: (container: ReachedEntry) => Promise<void>;
}>();
const emit = defineEmits<{ cancelled: [] }>();

const messages = useMessages(trashMessages);
const common = useMessages(accessManagementMessages);
const { describeApiError } = useApiErrorMessages();
const { tree } = useWorkspaceTree();
const { nameDestination } = useTreeNames();

const places = computed(() => (tree.value ? listRestorePlaces(tree.value, props.item) : []));
const placeNames = computed<Record<string, string>>(() => {
  const known = tree.value;
  if (!known) return {};
  return Object.fromEntries(places.value.map((place) => [place.id, nameDestination(known, place)]));
});
const chosenId = ref("");
const placeId = computed({
  get: () => (chosenId.value in placeNames.value ? chosenId.value : (places.value[0]?.id ?? "")),
  set: (id) => {
    chosenId.value = id;
  },
});

const reason = computed(() => {
  const { parentClosed, parentForbidden, parentUnavailable } = messages.value.restore;
  if (rejectedFields(props.refusal).includes("parentId")) return parentClosed;
  if (isRefusal(props.refusal, "PAGE_OWNER_EXCLUDED")) return describeApiError(props.refusal);
  return isRefusal(props.refusal, "AUTH_FORBIDDEN") ? parentForbidden : parentUnavailable;
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const place = places.value.find(({ id }) => id === placeId.value);
  if (place) await props.restore(place);
});
const placeError = computed(() => {
  const isGone =
    isRefusal(error.value, "RESTORE_PARENT_UNAVAILABLE") ||
    rejectedFields(error.value).includes("parentId");
  const { placeUnavailable, placeForbidden, sharingNeeded } = messages.value.restore;
  if (isGone) return placeUnavailable;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) {
    return props.item.kind === "page" ? `${placeForbidden} ${sharingNeeded}` : placeForbidden;
  }
  if (isRefusal(error.value, "PAGE_OWNER_EXCLUDED")) return describeApiError(error.value);
  return undefined;
});
const problem = computed(() =>
  error.value && !placeError.value ? describeApiError(error.value) : undefined,
);
</script>

<template>
  <form class="space-y-4" novalidate @submit.prevent="submit">
    <p role="alert" class="text-sm">{{ reason }}</p>
    <SelectField
      v-if="places.length > 0"
      v-model="placeId"
      :name="messages.restore.place"
      :options="placeNames"
      :error="placeError"
    />
    <p v-else class="text-sm">{{ messages.restore.noPlace }}</p>
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        v-if="places.length > 0"
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.restore.submitting : messages.restore.submitHere }}
      </Button>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        @click="emit('cancelled')"
      >
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>
