<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { workItemViewMessages } from "~/messages/workItemViews";

/** A part of a view that the user cannot use now. */
type BrokenPart = "filter" | "sorts" | "groupBy" | "properties" | "links";

/**
 * Says what is special about the view on the page: that it is gone, that parts of it no longer work, or that the
 * user changed it without saving. `brokenParts` are those that are still broken in what is shown.
 */
const props = defineProps<{ view: OpenView; brokenParts: readonly BrokenPart[] }>();
const emit = defineEmits<{ ask: [task: ViewTask]; focusTab: [] }>();

const messages = useMessages(workItemViewMessages);
const { describeViewError } = useViewErrors();
const { open, isMissing, goneName, isChanged, isOutdated, linkTo, closesLink } = props.view;
const { state: publicationState } = props.view.publication;

const canEdit = computed(() => open.value?.canEdit ?? false);
const brokenNames = computed(() =>
  props.brokenParts.map((part) => messages.value.broken.parts[part]).join(", "),
);
const notice = computed(() => {
  const { notice: forOthers, noticePersonal, noticeReader } = messages.value.unsaved;
  if (!canEdit.value) return noticeReader;
  return open.value?.visibility === "shared" ? forOthers : noticePersonal;
});

const wasSaved = ref(false);
/** Whether the public link worked before the user saved the view. */
const wasLinkOpen = ref(false);
const hasClosedLink = computed(
  () =>
    wasSaved.value &&
    wasLinkOpen.value &&
    publicationState.value !== undefined &&
    readPublicationStatus(publicationState.value) === "closed",
);
const {
  isSubmitting: isSaving,
  error,
  submit: save,
} = useFormSubmission(async () => {
  const isLinkOpen = publicationState.value?.isOpen ?? false;
  await props.view.save();
  wasLinkOpen.value = isLinkOpen;
  wasSaved.value = true;
  emit("focusTab");
});
/** The notice about the other change says it better. */
const problem = computed(() =>
  error.value && !isOutdated.value ? describeViewError(error.value) : undefined,
);
watch([() => open.value?.id, isChanged], ([viewId, isEdited], [previousId]) => {
  if (viewId !== previousId || isEdited) wasSaved.value = false;
  error.value = undefined;
});

function discard(): void {
  props.view.discard();
  emit("focusTab");
}
</script>

<template>
  <div class="space-y-2 empty:hidden">
    <Alert v-if="isMissing">
      <CircleAlert aria-hidden="true" />
      <AlertTitle class="line-clamp-none">{{ messages.missing.title }}</AlertTitle>
      <AlertDescription class="space-y-2">
        <p>{{ messages.missing.detail }}</p>
        <NuxtLink
          :to="linkTo()"
          class="inline-flex touch-target items-center rounded-sm text-link underline underline-offset-4"
        >
          {{ messages.missing.showAll }}
        </NuxtLink>
      </AlertDescription>
    </Alert>
    <Alert v-if="goneName" role="alert">
      <CircleAlert aria-hidden="true" />
      <AlertDescription class="space-y-2">
        <p class="wrap-anywhere">{{ messages.gone(goneName) }}</p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="emit('ask', 'create')"
        >
          {{ messages.unsaved.saveAs }}
        </Button>
      </AlertDescription>
    </Alert>
    <Alert v-if="open && brokenParts.length > 0" variant="warning">
      <TriangleAlert aria-hidden="true" />
      <AlertTitle class="line-clamp-none">{{ messages.broken.title }}</AlertTitle>
      <AlertDescription class="space-y-2">
        <p>{{ messages.broken.detail(brokenNames) }}</p>
        <template v-if="!canEdit">
          <p>{{ messages.broken.reader }}</p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="emit('ask', 'duplicate')"
          >
            {{ messages.broken.copy }}
          </Button>
        </template>
      </AlertDescription>
    </Alert>
    <form
      v-if="open && isChanged"
      class="flex flex-wrap items-center gap-2 rounded-lg border border-theme-border bg-theme-subtle px-3 py-2 text-sm"
      @submit.prevent="save"
    >
      <p class="mr-auto min-w-0 grow basis-64" :role="isOutdated ? 'alert' : 'status'">
        {{ isOutdated ? messages.unsaved.outdated : notice }}
      </p>
      <p v-if="canEdit && closesLink" role="status" class="flex basis-full gap-2">
        <TriangleAlert aria-hidden="true" class="mt-0.5 size-4 shrink-0 text-warning" />
        <span class="min-w-0">{{ messages.unsaved.closesLink }}</span>
      </p>
      <Button
        v-if="canEdit"
        type="submit"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSaving"
      >
        {{ isSaving ? messages.unsaved.saving : messages.unsaved.save }}
      </Button>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        @click="emit('ask', 'create')"
      >
        {{ messages.unsaved.saveAs }}
      </Button>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="discard">
        {{ messages.unsaved.discard }}
      </Button>
      <p v-if="problem" role="alert" class="basis-full text-destructive">{{ problem }}</p>
    </form>
    <Alert v-if="hasClosedLink" role="alert" variant="warning">
      <TriangleAlert aria-hidden="true" />
      <AlertDescription class="space-y-2">
        <p>{{ messages.unsaved.linkClosed }}</p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          @click="emit('ask', 'publish')"
        >
          {{ messages.unsaved.showAccess }}
        </Button>
      </AlertDescription>
    </Alert>
    <p role="status" class="sr-only">
      {{ wasSaved && !hasClosedLink ? messages.unsaved.saved : "" }}
    </p>
  </div>
</template>
