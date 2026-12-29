<script setup lang="ts">
import { pageContentMessages } from "~/messages/pageContent";

/**
 * An image or video of a page. The storage takes its link for a short time only, so another one is fetched
 * whenever the browser has to ask the storage again.
 */
const props = defineProps<{
  medium: "image" | "video";
  attachmentId: string;
  /** What it shows, in words. */
  label: string;
  /** In pixels. Without one, it is as wide as it is, up to the width of the text. */
  width: number | undefined;
}>();

const messages = useMessages(pageContentMessages);
const { requestLink } = usePageResources();
const { address, hasFailed, renew, isOutdated, noteLoaded, noteFailure } = useFileLink(() =>
  requestLink(props.attachmentId),
);
const frame = useTemplateRef<HTMLElement>("frame");
const video = useTemplateRef<HTMLVideoElement>("video");

const isNear = useNearView(frame);
watch(isNear, () => void renew());

/** Where the video goes on once it has another link. */
let resumeAt: { time: number; isPlaying: boolean } | undefined;

function notePosition(isPlaying: boolean): void {
  if (!video.value) return;
  // The browser starts anew when two links fail in a row, so the first position counts.
  resumeAt ??= { time: video.value.currentTime, isPlaying };
}

function handleVideoLoaded(): void {
  noteLoaded();
  if (!video.value || !resumeAt) return;
  const { time, isPlaying } = resumeAt;
  resumeAt = undefined;
  video.value.currentTime = time;
  // The browser may want another press for that, and the controls are there.
  if (isPlaying) video.value.play().catch(() => undefined);
}

function handleVideoError(): void {
  notePosition(video.value?.paused === false);
  noteFailure();
}

/** After a longer pause, the browser would ask for the rest with a link that has ended. */
function handlePlay(): void {
  if (!isOutdated()) return;
  notePosition(true);
  void renew();
}
</script>

<template>
  <div ref="frame" class="min-h-6">
    <div v-if="hasFailed" class="page-file flex-wrap">
      <span class="text-muted-foreground">{{ messages.files.failed }} {{ label }}</span>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="renew">
        {{ messages.files.retry }}
      </Button>
    </div>
    <p v-else-if="!address" class="page-file text-muted-foreground">{{ messages.files.loading }}</p>
    <img
      v-else-if="medium === 'image'"
      :src="address"
      :alt="label"
      :width="width"
      draggable="false"
      referrerpolicy="no-referrer"
      class="h-auto max-w-full rounded-md"
      @load="noteLoaded"
      @error="noteFailure"
    />
    <video
      v-else
      ref="video"
      :src="address"
      :aria-label="label"
      :width="width"
      controls
      playsinline
      preload="metadata"
      class="h-auto max-w-full rounded-md"
      @loadedmetadata="handleVideoLoaded"
      @error="handleVideoError"
      @play="handlePlay"
    />
  </div>
</template>
