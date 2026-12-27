import { statusCategoryMessages } from "~/messages/statusCategories";

interface StatusCategoryErrors {
  name: ComputedRef<string | undefined>;
  color: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/** Explains why the API refused to create or change a status category, beside the field it is about. */
export function useStatusCategoryErrors(error: Ref<unknown>): StatusCategoryErrors {
  const messages = useMessages(statusCategoryMessages);
  const { describeApiError } = useApiErrorMessages();

  const name = computed(() => {
    const { nameTaken, nameInvalid } = messages.value.fields;
    if (isRefusal(error.value, "STATUS_CATEGORY_NAME_TAKEN")) return nameTaken;
    return rejectedFields(error.value).includes("name") ? nameInvalid : undefined;
  });
  const color = computed(() =>
    rejectedFields(error.value).includes("color") ? messages.value.fields.colorInvalid : undefined,
  );
  const problem = computed(() => {
    if (!error.value || name.value || color.value) return undefined;
    if (isRefusal(error.value, "STATUS_CATEGORY_CHANGED")) {
      return messages.value.edit.changedMeanwhile;
    }
    const isAmbiguous = ["isStarted", "isCompleted", "isCancelled"].some((flag) =>
      rejectedFields(error.value).includes(flag),
    );
    return isAmbiguous ? messages.value.fields.effectInvalid : describeApiError(error.value);
  });

  return { name, color, problem };
}
