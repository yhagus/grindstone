<script setup lang="ts">
import { workItemFilterMessages } from "~/messages/workItemFilters";

/**
 * Chooses a date for a condition: a certain day, or a period around the day on which somebody looks at the work
 * items, such as last week. With `hasTime` it can be a moment too.
 */
defineProps<{ label: string; hasTime: boolean; problemId?: string }>();
const operand = defineModel<ConditionOperand>({ required: true });

/** The periods with a name, and those that the user counts, before or after the present one. */
const PERIODS = {
  "day:0": { unit: "day", offset: 0 },
  "day:-1": { unit: "day", offset: -1 },
  "day:1": { unit: "day", offset: 1 },
  "week:0": { unit: "week", offset: 0 },
  "week:-1": { unit: "week", offset: -1 },
  "week:1": { unit: "week", offset: 1 },
  "month:0": { unit: "month", offset: 0 },
  "month:-1": { unit: "month", offset: -1 },
  "month:1": { unit: "month", offset: 1 },
  "day:ago": { unit: "day", direction: -1 },
  "week:ago": { unit: "week", direction: -1 },
  "month:ago": { unit: "month", direction: -1 },
  "day:ahead": { unit: "day", direction: 1 },
  "week:ahead": { unit: "week", direction: 1 },
  "month:ahead": { unit: "month", direction: 1 },
} as const satisfies Record<
  string,
  { unit: RelativeDate["unit"] } & ({ offset: number } | { direction: -1 | 1 })
>;
type Period = keyof typeof PERIODS;
type Mode = Period | "day" | "moment";

interface ShownDate {
  mode: Mode;
  /** How many units away, while the user counts them. */
  amount: string;
  /** The day or the moment, for these two modes. */
  text: string;
}

const messages = useMessages(workItemFilterMessages);

/** What the controls show. The operand cannot tell "1 day ago", on the way to 14, from yesterday. */
const shown = ref(readOperand(operand.value));

watch(operand, (current) => {
  if (!isSame(toOperand(shown.value), current)) shown.value = readOperand(current);
});

function isPeriod(mode: string): mode is Period {
  return mode in PERIODS;
}

const isCounted = computed(() => {
  const { mode } = shown.value;
  return isPeriod(mode) && "direction" in PERIODS[mode];
});

function readOperand({ text = "", relativeDate }: ConditionOperand): ShownDate {
  if (!relativeDate) return { mode: text.includes("T") ? "moment" : "day", amount: "2", text };
  const { unit, offset = 0 } = relativeDate;
  const named = `${unit}:${offset}`;
  const amount = String(Math.abs(offset));
  if (isPeriod(named)) return { mode: named, amount: "2", text: "" };
  return { mode: offset < 0 ? `${unit}:ago` : `${unit}:ahead`, amount, text: "" };
}

function toOperand({ mode, amount, text }: ShownDate): ConditionOperand {
  if (!isPeriod(mode)) return { text };
  const period = PERIODS[mode];
  if ("offset" in period) return { relativeDate: { unit: period.unit, offset: period.offset } };
  const count = Number(amount);
  // The API refuses an empty text, which marks this condition.
  if (amount.trim() === "" || !Number.isInteger(count) || count < 0) return { text: "" };
  return { relativeDate: { unit: period.unit, offset: period.direction * count } };
}

function change(changes: Partial<ShownDate>): void {
  shown.value = { ...shown.value, ...changes };
  operand.value = toOperand(shown.value);
}
</script>

<template>
  <div role="group" :aria-label="label" class="flex min-w-0 flex-1 basis-40 flex-wrap gap-2">
    <NativeSelect
      :model-value="shown.mode"
      class="flex-1 basis-32"
      :aria-label="label"
      @update:model-value="change({ mode: $event, text: '' })"
    >
      <option value="day">{{ messages.periods.day }}</option>
      <option v-if="hasTime || shown.mode === 'moment'" value="moment">
        {{ messages.periods.moment }}
      </option>
      <option v-for="(_, period) in PERIODS" :key="period" :value="period">
        {{ messages.periods[period] }}
      </option>
    </NativeSelect>
    <Input
      v-if="isCounted"
      :model-value="shown.amount"
      type="number"
      min="0"
      :max="LARGEST_DATE_OFFSET"
      step="1"
      class="w-20"
      :aria-label="messages.amount"
      :aria-invalid="problemId ? true : undefined"
      :aria-describedby="problemId"
      @update:model-value="change({ amount: String($event) })"
    />
    <Input
      v-else-if="shown.mode === 'day'"
      :model-value="shown.text"
      type="date"
      class="flex-1 basis-36"
      :aria-label="messages.date"
      :aria-invalid="problemId ? true : undefined"
      :aria-describedby="problemId"
      @update:model-value="change({ text: String($event) })"
    />
    <CustomFieldDateTime
      v-else-if="shown.mode === 'moment'"
      :model-value="shown.text"
      :label="messages.moment"
      :problem-id="problemId"
      @update:model-value="change({ text: $event })"
    />
  </div>
</template>
