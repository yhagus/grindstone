import { cycleMessages } from "~/messages/cycles";

type CycleField = keyof CycleContent;

/** What is wrong with each field of the form. */
export type CycleFieldErrors = Partial<Record<CycleField, string>>;

/** Explains why the API refused to create or change a cycle, beside the field it is about. */
export function useCycleErrors(error: Ref<unknown>): {
  fields: ComputedRef<CycleFieldErrors>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
} {
  const messages = useMessages(cycleMessages);
  const { describeCycleRefusal } = useCycleRefusals();

  const fields = computed<CycleFieldErrors>(() =>
    keepFields(messages.value.invalid, (field) => rejectedFields(error.value).includes(field)),
  );
  const problem = computed(() =>
    error.value && Object.keys(fields.value).length === 0
      ? describeCycleRefusal(error.value)
      : undefined,
  );
  return { fields, problem };
}
