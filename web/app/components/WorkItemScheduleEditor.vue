<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot } from "reka-ui";

import { workItemMessages } from "~/messages/workItems";
import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import type { DateField, ItemDates } from "~/utils/workItemSchedule";

/**
 * Changes the dates of a work item without dragging, beside `anchor`: each date, both by days or weeks, or
 * neither. Nothing changes before the user saves. Whoever shows this takes it away after either event, and
 * moves the focus.
 */
const props = defineProps<{
  /** As the user saw it when they opened this. */
  item: WorkItem;
  canEdit: (field: DateField) => boolean;
  /** What to begin with in place of the present dates, such as input that was refused. */
  start?: ItemDates;
  anchor: HTMLElement;
}>();
const emit = defineEmits<{
  /** Only the dates that are others now. */
  save: [changes: ItemDates];
  /** `isLeft` tells that the user pressed elsewhere. Otherwise, the focus needs a place. */
  cancel: [isLeft: boolean];
}>();

const STEPS = { dayEarlier: -1, dayLater: 1, weekEarlier: -7, weekLater: 7 } as const;

const messages = useMessages(workItemScheduleMessages);
const itemTexts = useMessages(workItemMessages);
const { formatCalendarDate } = useDates();
const body = useTemplateRef("body");

const stored = readDates(props.item);
const dates = ref<ItemDates>({ ...stored, ...props.start });
const isOrderWrong = ref(false);
/** Whether the last change came from a button, which does not say what the dates are now. */
const isMovedByStep = ref(false);
const describeDates = useItemDateTexts();
const movedText = useSettledText(() =>
  isMovedByStep.value ? describeDates(dates.value) : undefined,
);
let isPressedElsewhere = false;

const visibleFields = DATE_FIELDS.filter((field) => field in stored);
/** The control that the change most likely is about. */
const firstField = computed(() => (props.canEdit("dueDate") ? "dueDate" : "startDate"));
const canMove = computed(
  () => readDaySpan(dates.value) !== undefined && canShift(dates.value, props.canEdit),
);

function change(changes: ItemDates): void {
  dates.value = { ...dates.value, ...changes };
  isOrderWrong.value = false;
  isMovedByStep.value = false;
}

function moveBy(days: number): void {
  change(shiftDates(dates.value, days));
  isMovedByStep.value = true;
}

function save(): void {
  const { startDate, dueDate } = dates.value;
  isOrderWrong.value = Boolean(startDate && dueDate && startDate > dueDate);
  if (isOrderWrong.value) return;
  const changes = findDifferences(stored, dates.value);
  if (Object.keys(changes).length > 0) emit("save", changes);
  else emit("cancel", false);
}

function handlePressOutside(): void {
  isPressedElsewhere = true;
}

function focusFirst(): void {
  body.value?.querySelector<HTMLElement>(`[name="${firstField.value}"]`)?.focus();
}
</script>

<template>
  <PopoverRoot open @update:open="emit('cancel', isPressedElsewhere)">
    <PopoverPortal>
      <PopoverContent
        :reference="anchor"
        :aria-label="messages.editor.title(item.key)"
        :aria-labelledby="undefined"
        data-place-editor
        align="start"
        :side-offset="4"
        :collision-padding="8"
        class="workspace menu-surface z-50 max-h-(--reka-popover-content-available-height) w-72 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-2xl bg-popover p-3 text-sm text-popover-foreground shadow-menu outline-none"
        @open-auto-focus.prevent="focusFirst"
        @close-auto-focus.prevent
        @pointer-down-outside="handlePressOutside"
      >
        <form ref="body" class="space-y-3" @submit.prevent="save">
          <p class="font-medium wrap-anywhere">{{ nameWorkItem(item) }}</p>
          <template v-for="field in visibleFields" :key="field">
            <TextField
              v-if="canEdit(field)"
              :model-value="dates[field] ?? ''"
              :label="itemTexts.fields[field]"
              :name="field"
              type="date"
              :error="isOrderWrong && field === firstField ? itemTexts.dateOrder : undefined"
              @update:model-value="change({ [field]: $event })"
            />
            <div v-else class="space-y-1">
              <p class="font-medium">{{ itemTexts.fields[field] }}</p>
              <p>{{ dates[field] ? formatCalendarDate(dates[field]) : itemTexts.none }}</p>
            </div>
          </template>
          <div v-if="canMove" class="space-y-1">
            <div role="group" :aria-label="messages.editor.move" class="grid grid-cols-2 gap-1">
              <Button
                v-for="(days, step) in STEPS"
                :key="step"
                type="button"
                variant="outline"
                size="sm"
                class="touch-target"
                @click="moveBy(days)"
              >
                {{ messages.editor.steps[step] }}
              </Button>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              class="touch-target"
              @click="
                change(clearDates(dates));
                focusFirst();
              "
            >
              {{ messages.editor.clear }}
            </Button>
          </div>
          <p role="status" class="sr-only">{{ movedText }}</p>
          <div class="flex flex-wrap justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="touch-target"
              @click="emit('cancel', false)"
            >
              {{ messages.editor.cancel }}
            </Button>
            <Button type="submit" size="sm" class="touch-target">
              {{ messages.editor.save }}
            </Button>
          </div>
        </form>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
