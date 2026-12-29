<script setup lang="ts">
import { commentMessages } from "~/messages/comments";

/** Chooses who has to follow the comment up, among the people who can see the work item or page. */
const props = defineProps<{ comment: WorkItemComment }>();
const emit = defineEmits<{ closed: [] }>();

const messages = useMessages(commentMessages);
const { describeApiError } = useApiErrorMessages();
const { subject, discussion, perform } = useDiscussionContext();
const { people, failure, reload, nameOptions } = usePeopleForComment(subject.readMentionPlace);
const isAccessLost = computed(() => subject.kind === "page" && isAccessRefused(failure.value));
const form = useTemplateRef("form");

const assignee = props.comment.assignment?.assignee;
const userId = ref(assignee?.id ?? "");
const options = computed(() => ({
  "": messages.value.followUp.choosePerson,
  ...nameOptions(assignee ? [assignee.id] : [], assignee && [assignee]),
}));

const isPersonMissing = ref(false);
watch(userId, () => {
  isPersonMissing.value = false;
});
/** Focuses the choice, or the form until there is one. */
function focusChoice(): void {
  (form.value?.querySelector("select") ?? form.value)?.focus();
}
onMounted(focusChoice);
watch(people, (_, before) => before || focusChoice(), { flush: "post" });

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isPersonMissing.value = userId.value === "";
  if (isPersonMissing.value) return;
  try {
    await perform(async () => {
      await discussion.assign(props.comment, userId.value);
      return "assigned";
    }, form.value);
  } catch (refusal) {
    if (rejectedFields(refusal).includes("userId")) await reload();
    throw refusal;
  }
  emit("closed");
});
const isPersonRefused = computed(() => rejectedFields(error.value).includes("userId"));
const personProblem = computed(() => {
  if (isPersonMissing.value) return messages.value.followUp.personMissing;
  if (!isPersonRefused.value) return undefined;
  const { personRefused, personRefusedOnPage } = messages.value.followUp;
  return subject.kind === "page" ? personRefusedOnPage : personRefused;
});
const problem = computed(() => {
  if (!error.value || isPersonRefused.value) return undefined;
  if (isRefusal(error.value, "NOT_FOUND")) return messages.value.actionGone;
  return describeApiError(error.value);
});

function cancel(): void {
  if (!isSubmitting.value) emit("closed");
}
</script>

<template>
  <form
    ref="form"
    tabindex="-1"
    :aria-label="messages.followUp.submit"
    class="max-w-sm space-y-3 rounded-md border bg-background p-3 outline-none"
    novalidate
    @submit.prevent="submit"
    @keydown.esc.stop.prevent="cancel"
  >
    <p v-if="isAccessLost" role="alert" class="text-destructive">
      {{ messages.followUp.accessLost }}
    </p>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!people" role="status" class="text-muted-foreground">
      {{ messages.followUp.loadingPeople }}
    </p>
    <SelectField
      v-else
      v-model="userId"
      :name="messages.followUp.person"
      :options="options"
      :error="personProblem"
    />
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
    <div class="flex flex-wrap gap-2">
      <Button
        v-if="people"
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ messages.followUp.submit }}
      </Button>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
        @click="cancel"
      >
        {{ messages.write.cancel }}
      </Button>
    </div>
  </form>
</template>
