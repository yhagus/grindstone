<script setup lang="ts">
import { Info } from "@lucide/vue";

import { publicationMessages } from "~/messages/publications";

/**
 * Who can read something without an account: the audience in words, the link, publishing and withdrawing after a
 * confirmation, and the history. The texts about its `kind` are in `publicationMessages`.
 */
const props = defineProps<{
  publication: Publication;
  kind: PublicationKind;
  /** Why the user cannot publish it now. The panel itself explains the switch of the installation. */
  obstacles: readonly string[];
  /** What the confirmation says about this resource in particular, a sentence or two in each. */
  publishedParts?: readonly string[];
}>();

const messages = useMessages(publicationMessages);
const { formatDateTime } = useDates();
const id = useId();
const noticeLine = useTemplateRef("noticeLine");
const audienceHeading = useTemplateRef("audienceHeading");

const { state, failure, reload, publish, withdraw, listHistory } = props.publication;
// The badge may have read it a while ago, and no message tells when an Administrator turns the switch.
if (state.value) void reload();

const texts = computed(() => messages.value.kinds[props.kind]);
const status = computed(() => state.value && readPublicationStatus(state.value));
const link = computed(() =>
  state.value?.isOpen && state.value.token
    ? buildPublicLink(props.kind, state.value.token)
    : undefined,
);
const origin = computed(() => {
  const { publishedAt, publishedBy } = state.value ?? {};
  if (!publishedAt) return undefined;
  const moment = formatDateTime(publishedAt);
  return publishedBy
    ? messages.value.publishedBy(publishedBy.name, moment)
    : messages.value.published(moment);
});

const isPublishable = computed(() => status.value === "unpublished" || status.value === "closed");
const shownObstacles = computed(() => {
  if (!state.value || state.value.isOpen) return [];
  const { switchedOff } = messages.value.obstacles;
  const reasons = state.value.isSharingEnabled ? [] : [switchedOff];
  return [...reasons, ...props.obstacles];
});

const step = ref<"overview" | "publish" | "withdraw">("overview");
const notice = ref("");

/** The confirmation takes the button that had the focus along, so that goes to `text`, or to the first heading. */
async function returnToOverview(text = ""): Promise<void> {
  step.value = "overview";
  notice.value = text;
  await nextTick();
  (text ? noticeLine : audienceHeading).value?.focus();
}

async function sendPublish(): Promise<void> {
  try {
    await publish();
  } catch (error) {
    // Show the state that the API refused it in.
    void reload();
    throw error;
  }
}
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!state || !status" role="status" class="text-sm text-muted-foreground">
    {{ messages.loading }}
  </p>
  <PublicationConfirmation
    v-else-if="step === 'publish'"
    :title="texts.confirmPublish.title"
    :effects="[
      texts.confirmPublish.public,
      ...(publishedParts ?? []),
      texts.confirmPublish.lasting,
      texts.confirmPublish.private,
    ]"
    :submit-label="messages.submitPublish"
    :submitting-label="messages.publishing"
    :send="sendPublish"
    @done="returnToOverview(messages.donePublish)"
    @cancelled="returnToOverview()"
  />
  <PublicationConfirmation
    v-else-if="step === 'withdraw'"
    :title="texts.confirmWithdraw.title"
    :effects="[texts.confirmWithdraw.effect]"
    :submit-label="messages.submitWithdraw"
    :submitting-label="messages.withdrawing"
    :send="withdraw"
    @done="returnToOverview(messages.doneWithdraw)"
    @cancelled="returnToOverview()"
  />
  <div v-else class="min-w-0 space-y-5">
    <div
      ref="noticeLine"
      role="status"
      tabindex="-1"
      class="outline-none"
      :class="{ '-mb-5': !notice }"
    >
      <p v-if="notice" class="text-sm font-medium">{{ notice }}</p>
    </div>

    <section :aria-labelledby="`${id}-audience`" class="space-y-2 text-sm">
      <h3
        :id="`${id}-audience`"
        ref="audienceHeading"
        tabindex="-1"
        class="font-semibold outline-none"
      >
        {{ messages.audience }}
      </h3>
      <PublicationMark :status="status" />
      <p>{{ texts.audiences[status] }}</p>
      <p v-if="origin" class="wrap-anywhere text-muted-foreground">{{ origin }}</p>
      <p v-if="state.isOpen && !link" class="text-muted-foreground">{{ messages.link.hidden }}</p>
    </section>

    <PublicationLink v-if="link" :key="link" :link="link" />

    <section
      v-if="shownObstacles.length > 0"
      :aria-labelledby="`${id}-obstacles`"
      class="flex gap-2 rounded-md bg-secondary p-3 text-sm"
    >
      <Info aria-hidden="true" class="mt-0.5 size-4 shrink-0" />
      <div class="min-w-0 space-y-1">
        <h3 :id="`${id}-obstacles`" class="font-medium">{{ messages.obstacles.title }}</h3>
        <p v-for="reason in shownObstacles" :key="reason" class="wrap-anywhere">{{ reason }}</p>
      </div>
    </section>

    <div class="flex flex-wrap gap-2 empty:hidden">
      <Button
        v-if="isPublishable && shownObstacles.length === 0"
        type="button"
        class="touch-target"
        @click="step = 'publish'"
      >
        {{ status === "closed" ? messages.publishAgain : messages.publish }}
      </Button>
      <Button
        v-if="state.canWithdraw"
        type="button"
        variant="outline"
        class="touch-target"
        @click="step = 'withdraw'"
      >
        {{ messages.withdraw }}
      </Button>
    </div>

    <PublicationHistory :state="state" :load="listHistory" />
  </div>
</template>
