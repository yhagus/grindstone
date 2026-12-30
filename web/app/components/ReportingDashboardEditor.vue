<script setup lang="ts">
import { ArrowDown, ArrowUp, ChevronsLeftRight, GripVertical, Plus, X } from "@lucide/vue";

import type { components } from "~/generated/api";
import { reportingDashboardMessages } from "~/messages/reportingDashboards";

type DashboardView = components["schemas"]["v1DashboardView"];
type Placement = components["schemas"]["v1WidgetPlacement"];
interface DraftWidget extends Placement {
  key: number;
}

const props = defineProps<{
  workspaceId: string;
  projects: Record<string, string>;
  view?: DashboardView;
}>();
const emit = defineEmits<{ saved: []; cancel: [] }>();
const { $api } = useNuxtApp();
const router = useRouter();
const messages = useMessages(reportingDashboardMessages);
const { describeApiError } = useApiErrorMessages();
const { reports, failure, reload } = useSavedReports(props.workspaceId);
useLiveReload(props.workspaceId, reload, { isReadAtStart: true, isReadOnReturn: true });
const original = props.view?.dashboard;
const name = ref(original?.name ?? "");
const scope = ref(original?.scope ?? "personal");
const projectId = ref(original?.projectId ?? "");
const reportId = ref("");
const saving = ref(false);
const issue = ref("");
const announcement = ref("");
const reportOptions = computed(() =>
  Object.fromEntries([
    ["", messages.value.choose],
    ...(reports.value ?? []).map((report) => [report.id, report.name]),
  ]),
);
watch(
  () => props.projects,
  (options) => {
    if (!projectId.value) projectId.value = Object.keys(options)[0] ?? "";
  },
  { immediate: true },
);
let nextKey = 0;
const widgets = ref<DraftWidget[]>(
  (props.view?.widgets ?? []).map((widget) => ({
    key: nextKey++,
    widgetId: widget.id,
    width: widget.width,
  })),
);
const valid = computed(
  () => name.value.trim() && (scope.value !== "project" || props.projects[projectId.value]),
);
function title(widget: DraftWidget): string {
  const label = widget.widgetId
    ? props.view?.widgets.find((value) => value.id === widget.widgetId)?.name
    : reports.value?.find((report) => report.id === widget.reportId)?.name;
  return label || messages.value.unavailable;
}
function add(): void {
  if (!reportId.value || widgets.value.length >= 12) return;
  widgets.value.push({ key: nextKey++, reportId: reportId.value, width: 1 });
  reportId.value = "";
}
function move(from: number, to: number): void {
  const widget = widgets.value[from];
  if (!widget || from === to || to < 0 || to >= widgets.value.length) return;
  widgets.value.splice(from, 1);
  widgets.value.splice(to, 0, widget);
  announcement.value = messages.value.position(title(widget), to + 1, widgets.value.length);
}

const drag = ref<{ from: number; to?: number }>();
function grab(event: PointerEvent, from: number): void {
  if (event.button !== 0 || !event.isPrimary || !(event.currentTarget instanceof Element)) return;
  event.currentTarget.setPointerCapture(event.pointerId);
  drag.value = { from };
}
function point(event: PointerEvent): void {
  if (!drag.value) return;
  const widget = document
    .elementFromPoint(event.clientX, event.clientY)
    ?.closest<HTMLElement>("[data-widget-index]");
  drag.value.to = widget ? Number(widget.dataset.widgetIndex) : undefined;
}
function drop(): void {
  if (drag.value?.to !== undefined) move(drag.value.from, drag.value.to);
  drag.value = undefined;
}
async function cancel(): Promise<void> {
  if (original) emit("cancel");
  else await router.replace({ query: { dashboard: "list" } });
}
async function save(): Promise<void> {
  if (!valid.value || saving.value) return;
  saving.value = true;
  issue.value = "";
  const workspaceId = props.workspaceId;
  const body = {
    name: name.value.trim(),
    scope: scope.value,
    projectId: scope.value === "project" ? projectId.value : undefined,
    widgets: widgets.value.map((widget) => ({
      widgetId: widget.widgetId,
      reportId: widget.reportId,
      width: widget.width,
    })),
  };
  try {
    if (original) {
      await unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/reporting-dashboards/{dashboardId}", {
          params: { path: { workspaceId, dashboardId: original.id } },
          body: { ...body, revision: original.revision },
        }),
      );
      emit("saved");
    } else {
      const dashboard = await unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/reporting-dashboards", {
          params: { path: { workspaceId } },
          body,
        }),
      );
      await router.replace({ query: { dashboard: dashboard.id } });
    }
  } catch (error) {
    if (error instanceof ApiError && error.errorCode === "DASHBOARD_CHANGED")
      issue.value = messages.value.changed;
    else if (error instanceof ApiError && error.errorCode === "VALIDATION_FAILED")
      issue.value = messages.value.invalid;
    else issue.value = describeApiError(error);
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <form class="space-y-4" @submit.prevent="save" @keydown.esc="drag = undefined">
    <div class="flex flex-wrap items-end gap-3">
      <TextField
        v-model="name"
        :label="messages.name"
        maxlength="100"
        required
        class="w-full sm:w-64"
      />
      <SelectField
        v-model="scope"
        :name="messages.audience"
        :options="messages.scopes"
        class="w-full sm:w-52"
      />
      <SelectField
        v-if="scope === 'project'"
        v-model="projectId"
        :name="messages.project"
        :options="projects"
        class="w-full min-w-0 sm:w-52"
      />
    </div>
    <p v-if="scope !== 'personal'" class="text-sm text-muted-foreground">{{ messages.sharing }}</p>
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="reports && !reports.length" class="text-sm text-muted-foreground">
      {{ messages.noReports }}
    </p>
    <p v-else-if="widgets.length >= 12" class="text-sm text-muted-foreground">
      {{ messages.limit }}
    </p>
    <div v-else class="flex flex-wrap items-end gap-2">
      <SelectField
        v-model="reportId"
        :name="messages.report"
        :options="reportOptions"
        class="w-full min-w-0 sm:w-64"
      />
      <Button
        type="button"
        class="touch-target"
        variant="outline"
        :disabled="!reportId"
        @click="add"
        ><Plus aria-hidden="true" />{{ messages.add }}</Button
      >
    </div>
    <p v-if="widgets.length" class="text-sm text-muted-foreground">{{ messages.arrange }}</p>
    <p role="status" class="sr-only">{{ announcement }}</p>
    <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
      <article
        v-for="(widget, index) in widgets"
        :key="widget.key"
        :aria-label="title(widget)"
        :data-widget-index="index"
        class="min-w-0 space-y-2 rounded-xl border bg-background p-3"
        :class="{
          'lg:col-span-2': widget.width === 2,
          'ring-2 ring-primary': drag?.to === index && drag.from !== index,
          'opacity-60': drag?.from === index,
        }"
      >
        <div class="flex min-w-0 items-center gap-2">
          <span
            class="flex touch-target shrink-0 cursor-grab touch-none items-center justify-center rounded-md text-muted-foreground select-none hover:bg-muted active:cursor-grabbing"
            aria-hidden="true"
            :title="messages.grip"
            @pointerdown="grab($event, index)"
            @pointermove="point"
            @pointerup="drop"
            @lostpointercapture="drag = undefined"
            ><GripVertical class="size-4"
          /></span>
          <h3 class="flex-1 text-sm font-semibold wrap-anywhere">{{ title(widget) }}</h3>
          <Button
            class="touch-target"
            type="button"
            variant="ghost"
            size="icon-sm"
            :aria-label="messages.discard"
            :title="messages.discard"
            @click="widgets.splice(index, 1)"
            ><X aria-hidden="true"
          /></Button>
        </div>
        <div class="flex flex-wrap items-center gap-1">
          <Button
            class="touch-target"
            type="button"
            variant="outline"
            size="icon-sm"
            :aria-label="messages.earlier"
            :title="messages.earlier"
            :disabled="index === 0"
            @click="move(index, index - 1)"
            ><ArrowUp aria-hidden="true"
          /></Button>
          <Button
            class="touch-target"
            type="button"
            variant="outline"
            size="icon-sm"
            :aria-label="messages.later"
            :title="messages.later"
            :disabled="index === widgets.length - 1"
            @click="move(index, index + 1)"
            ><ArrowDown aria-hidden="true"
          /></Button>
          <Button
            class="touch-target"
            type="button"
            variant="outline"
            size="sm"
            @click="widget.width = widget.width === 1 ? 2 : 1"
            ><ChevronsLeftRight aria-hidden="true" />{{
              widget.width === 1 ? messages.wide : messages.narrow
            }}</Button
          >
        </div>
      </article>
    </div>
    <p v-if="issue" role="alert" class="text-sm text-destructive">{{ issue }}</p>
    <div class="flex flex-wrap gap-2">
      <Button class="touch-target" type="submit" :disabled="!valid || saving">{{
        messages.save
      }}</Button>
      <Button
        class="touch-target"
        type="button"
        variant="outline"
        :disabled="saving"
        @click="cancel"
        >{{ messages.cancel }}</Button
      >
    </div>
  </form>
</template>
