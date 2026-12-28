<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { estimationMessages } from "~/messages/estimation";

/**
 * The values of an estimation scale of this `kind`, in the order in which people find them. `refusal` is
 * why the API refused the scale last, and `stored` says which values it has now after somebody else
 * changed them too.
 */
const props = defineProps<{ kind: EstimationKind; refusal: unknown; stored?: string }>();
const values = defineModel<EstimationValueContent[]>({ required: true });

const messages = useMessages(estimationMessages);
const list = useTemplateRef("list");
const errorId = useId();
const { isFull, add, change, remove, move, findRefusedPlace } = useEditableList(values, {
  most: MOST_ESTIMATION_VALUES,
  start: startEstimationValue,
  readRefusal: () => props.refusal,
  frame: list,
  firstField: "value-label",
});

const items = computed(() =>
  values.value.map((value, index) => ({
    id: value.id,
    label: value.label.trim() || messages.value.values.unnamed(index + 1),
    value,
  })),
);
const amountLabel = computed(() => {
  const { amount, amountIn, amountOptional } = messages.value.values;
  if (props.kind === "CUSTOM") return amountOptional;
  const unit = findUnit(props.kind);
  return unit ? amountIn(messages.value.units[unit]) : amount;
});

const rejected = computed(() => rejectedFields(props.refusal));
const listError = computed(() =>
  rejected.value.includes("values") ? messages.value.values.invalid : undefined,
);
function isRejected(valueId: string, part: "label" | "amount"): boolean {
  return rejected.value.includes(`values.${findRefusedPlace(valueId)}.${part}`);
}

function explainAmount(valueId: string): string | undefined {
  if (!isRejected(valueId, "amount")) return undefined;
  const { amountInvalid, customAmountInvalid } = messages.value.values;
  return props.kind === "CUSTOM" ? customAmountInvalid : amountInvalid;
}
</script>

<template>
  <div ref="list" class="space-y-3">
    <ArrangeableList
      :title="messages.values.title"
      :items="items"
      :empty="messages.values.none"
      @move="move"
    >
      <template #default="{ item }">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.values.removeNamed(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.values.remove }}
        </Button>
      </template>
      <template #below="{ item }">
        <div
          role="group"
          :aria-label="item.label"
          class="grid items-start gap-4 py-2 sm:grid-cols-2"
        >
          <TextField
            :model-value="item.value.label"
            :label="messages.values.label"
            name="value-label"
            autocomplete="off"
            :error="isRejected(item.id, 'label') ? messages.values.labelTaken : undefined"
            @update:model-value="change(item.id, { label: $event })"
          />
          <TextField
            v-if="canHaveAmounts(kind)"
            :model-value="item.value.amount"
            :label="amountLabel"
            name="value-amount"
            inputmode="decimal"
            autocomplete="off"
            :error="explainAmount(item.id)"
            @update:model-value="change(item.id, { amount: $event })"
          />
        </div>
      </template>
    </ArrangeableList>
    <p v-if="stored" class="text-sm wrap-anywhere text-muted-foreground">{{ stored }}</p>
    <p class="text-sm text-muted-foreground">{{ messages.values.hint }}</p>
    <p v-if="listError" :id="errorId" class="text-sm text-destructive">{{ listError }}</p>
    <p v-if="isFull" class="text-sm">{{ messages.values.full(MOST_ESTIMATION_VALUES) }}</p>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isFull"
      :aria-invalid="listError ? true : undefined"
      :aria-describedby="listError ? errorId : undefined"
      @click="add"
    >
      <Plus aria-hidden="true" />
      {{ messages.values.add }}
    </Button>
  </div>
</template>
