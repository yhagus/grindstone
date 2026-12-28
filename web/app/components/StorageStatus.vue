<script setup lang="ts">
import { CircleAlert, CircleCheck, CircleDashed } from "@lucide/vue";

import type { components } from "~/generated/api";
import { storageDiagnosticsMessages } from "~/messages/storageDiagnostics";

type Diagnostics = components["schemas"]["v1GetDiagnosticsResponse"];

/** Says whether the storage of files works, what that means and what to do about it. */
const props = defineProps<{
  status: Diagnostics["status"];
  checkedAt: string;
  isChecking: boolean;
  /** Why the last check brought no answer. The status is then the one before it. */
  failure?: unknown;
}>();
const emit = defineEmits<{ check: [] }>();

const APPEARANCES = {
  ready: { icon: CircleCheck, color: "text-success" },
  unreachable: { icon: CircleAlert, color: "text-destructive" },
  misconfigured: { icon: CircleAlert, color: "text-destructive" },
  not_configured: { icon: CircleDashed, color: "text-warning" },
} as const;

const messages = useMessages(storageDiagnosticsMessages);
const { describeApiError } = useApiErrorMessages();
const { formatDateTime } = useDates();
const titleId = useId();

const appearance = computed(() => APPEARANCES[props.status]);
const texts = computed(() => messages.value.status[props.status]);
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.status.title }}</h2>
    <div role="status" class="max-w-prose space-y-2 text-sm wrap-anywhere">
      <p class="flex items-center gap-2 text-base font-semibold" :class="appearance.color">
        <component :is="appearance.icon" class="size-5 shrink-0" aria-hidden="true" />
        {{ texts.label }}
      </p>
      <p>{{ texts.meaning }}</p>
      <p>{{ texts.advice }}</p>
    </div>
    <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isChecking"
        @click="emit('check')"
      >
        {{ messages.status.checkAgain }}
      </Button>
      <p role="status" class="text-sm text-muted-foreground">
        {{
          isChecking ? messages.status.checking : messages.status.checked(formatDateTime(checkedAt))
        }}
      </p>
    </div>
    <p v-if="failure" role="alert" class="text-sm text-destructive">
      {{ describeApiError(failure) }}
    </p>
  </section>
</template>
