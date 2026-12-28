import { moduleMessages } from "~/messages/modules";

/** What is wrong with each field of the form. */
export type ModuleFieldErrors = Partial<Record<keyof ModuleContent, string>>;

/**
 * Explains why the API refused to create or change a module, beside the field it is about. `<ModuleLinks>`
 * explains what is wrong with a single link.
 */
export function useModuleErrors(error: Ref<unknown>): {
  fields: ComputedRef<ModuleFieldErrors>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
} {
  const messages = useMessages(moduleMessages);
  const { describeModuleRefusal } = useModuleRefusals();

  const rejected = computed(() => rejectedFields(error.value));
  const fields = computed<ModuleFieldErrors>(() =>
    keepFields(messages.value.invalid, (field) => rejected.value.includes(field)),
  );
  const isExplained = computed(
    () =>
      Object.keys(fields.value).length > 0 ||
      rejected.value.some((field) => field.startsWith("links.")),
  );
  const problem = computed(() =>
    error.value && !isExplained.value ? describeModuleRefusal(error.value) : undefined,
  );
  return { fields, problem };
}
