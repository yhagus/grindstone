import { workflowMessages } from "~/messages/workflows";

interface WorkflowErrors {
  name: ComputedRef<string | undefined>;
  description: ComputedRef<string | undefined>;
  /** What concerns no field of the workflow itself. */
  problem: ComputedRef<string | undefined>;
}

/** Explains why the API refused to create or change a workflow, beside the field it is about. */
export function useWorkflowErrors(error: Ref<unknown>): WorkflowErrors {
  const messages = useMessages(workflowMessages);
  const { describeApiError } = useApiErrorMessages();

  const name = computed(() => {
    const { nameTaken, nameInvalid } = messages.value.fields;
    if (isRefusal(error.value, "WORKFLOW_NAME_TAKEN")) return nameTaken;
    return rejectedFields(error.value).includes("name") ? nameInvalid : undefined;
  });
  const description = computed(() =>
    rejectedFields(error.value).includes("description")
      ? messages.value.fields.descriptionInvalid
      : undefined,
  );
  const problem = computed(() => {
    if (!error.value || name.value || description.value) return undefined;
    if (isRefusal(error.value, "WORKFLOW_CHANGED")) return messages.value.changedMeanwhile;
    if (isRefusal(error.value, "STATUS_NAME_TAKEN")) return messages.value.create.sameStatusName;
    if (rejectedFields(error.value).some((field) => field.startsWith("statuses"))) {
      return messages.value.create.statusesInvalid;
    }
    return describeApiError(error.value);
  });

  return { name, description, problem };
}
