import { statusCategoryMessages } from "~/messages/statusCategories";
import { workflowMessages } from "~/messages/workflows";

/** What is wrong with each field of a status. */
export type StatusFieldErrors = Partial<Record<keyof WorkflowStatusContent, string>>;

interface WorkflowStatusErrors {
  fields: ComputedRef<StatusFieldErrors>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/** Explains why the API refused to add or change a status, beside the field it is about. */
export function useWorkflowStatusErrors(error: Ref<unknown>): WorkflowStatusErrors {
  const messages = useMessages(workflowMessages);
  const { describeApiError } = useApiErrorMessages();
  const { describeStatusFields } = useStatusFieldTexts();

  const fields = computed<StatusFieldErrors>(() =>
    isRefusal(error.value, "STATUS_NAME_TAKEN")
      ? { name: messages.value.status.nameTaken }
      : describeStatusFields(rejectedFields(error.value)),
  );
  const problem = computed(() => {
    if (!error.value || Object.keys(fields.value).length > 0) return undefined;
    return isRefusal(error.value, "WORKFLOW_CHANGED")
      ? messages.value.changedMeanwhile
      : describeApiError(error.value);
  });

  return { fields, problem };
}

/** Says for the names of rejected fields of a status what is wrong with each. */
export function useStatusFieldTexts(): {
  describeStatusFields(rejected: string[]): StatusFieldErrors;
} {
  const messages = useMessages(workflowMessages);
  const categoryMessages = useMessages(statusCategoryMessages);

  return {
    describeStatusFields(rejected) {
      return dropMissing<Required<StatusFieldErrors>>({
        name: rejected.includes("name") ? messages.value.fields.nameInvalid : undefined,
        color: rejected.includes("color") ? categoryMessages.value.fields.colorInvalid : undefined,
        categoryId: rejected.includes("categoryId")
          ? messages.value.status.categoryGone
          : undefined,
      });
    },
  };
}
