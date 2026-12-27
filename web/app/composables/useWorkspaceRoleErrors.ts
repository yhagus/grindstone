import { workspaceRoleMessages } from "~/messages/workspaceRoles";

interface WorkspaceRoleErrors {
  name: ComputedRef<string | undefined>;
  description: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/** Explains why the API refused to create or change a role, beside the field it is about. */
export function useWorkspaceRoleErrors(error: Ref<unknown>): WorkspaceRoleErrors {
  const messages = useMessages(workspaceRoleMessages);
  const { describeApiError } = useApiErrorMessages();

  const name = computed(() => {
    if (isRefusal(error.value, "ROLE_NAME_TAKEN")) return messages.value.fields.nameTaken;
    return rejectedFields(error.value).includes("name")
      ? messages.value.fields.nameInvalid
      : undefined;
  });
  const description = computed(() =>
    rejectedFields(error.value).includes("description")
      ? messages.value.fields.descriptionInvalid
      : undefined,
  );
  const problem = computed(() => {
    if (!error.value || name.value || description.value) return undefined;
    const { changedMeanwhile, unavailable, grantsInvalid } = messages.value.role;
    if (isRefusal(error.value, "ROLE_CHANGED")) return changedMeanwhile;
    if (isRefusal(error.value, "PERMISSION_UNAVAILABLE")) return unavailable;
    if (rejectedFields(error.value).some((field) => field.startsWith("grants"))) {
      return grantsInvalid;
    }
    return describeApiError(error.value);
  });

  return { name, description, problem };
}
