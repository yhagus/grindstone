<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** Plans a cycle. For those with `cycle.manage` in the project. */
const props = defineProps<{
  workspaceId: string;
  create: (content: CycleContent) => Promise<Cycle>;
}>();
const emit = defineEmits<{ created: [] }>();

const messages = useMessages(cycleMessages);
const titleId = useId();
const profile = useLoadedProfile();
const { data: members, error: membersError, refresh } = useWorkspaceMembers(props.workspaceId);

// The user is the owner unless they choose somebody else.
const { content, isEdited, discard } = useRebasedEdit<CycleContent>(() => ({
  name: "",
  description: "",
  ownerId: profile.value?.id ?? "",
  startDate: "",
  endDate: "",
}));
reportUnsavedEdits(isEdited);
/** The name of the cycle that was planned last. */
const createdName = ref<string>();

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  createdName.value = undefined;
  const sent = content.value;
  createdName.value = (await props.create(sent)).name;
  // The user may have typed on while the request was on its way.
  if (content.value === sent) discard();
  emit("created");
});
const { fields: errors, problem } = useCycleErrors(error);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-5">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.create.title }}</h2>
    <LoadFailure v-if="membersError" :error="membersError.cause" @retry="refresh" />
    <p v-else-if="!members" role="status" class="text-sm text-muted-foreground">
      {{ messages.loadingPeople }}
    </p>
    <!-- The API validates the fields, so the browser's own messages are turned off. -->
    <form v-else class="max-w-xl space-y-5" novalidate @submit.prevent="submit">
      <CycleFields
        :content="content"
        :members="members"
        :errors="errors"
        @change="content = { ...content, ...$event }"
      />
      <CycleRefusal v-if="problem" :error="error" />
      <div class="flex flex-wrap items-center gap-3 text-sm">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting"
        >
          {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
        </Button>
        <p v-if="createdName" role="status" class="wrap-anywhere">
          {{ messages.create.created(createdName) }}
        </p>
      </div>
    </form>
  </section>
</template>
