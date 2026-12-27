import { workspaceMessages } from "~/messages/workspaces";

interface WorkspaceFormErrors {
  name: ComputedRef<string | undefined>;
  address: ComputedRef<string | undefined>;
  owner: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/**
 * Explains why the API refused to create or change a workspace, beside the field it is about.
 * `ownerInvalid` is what a form with an owner says when that is missing or malformed.
 */
export function useWorkspaceFormErrors(
  error: Ref<unknown>,
  ownerInvalid?: () => string,
): WorkspaceFormErrors {
  const messages = useMessages(workspaceMessages);
  const { describeApiError } = useApiErrorMessages();

  const name = computed(() =>
    rejectedFields(error.value).includes("name") ? messages.value.fields.nameInvalid : undefined,
  );
  const address = computed(() => {
    const { addressInvalid, addressReserved, addressTaken } = messages.value.fields;
    if (isRefusal(error.value, "WORKSPACE_SLUG_RESERVED")) return addressReserved;
    if (isRefusal(error.value, "WORKSPACE_SLUG_TAKEN")) return addressTaken;
    return rejectedFields(error.value).includes("slug") ? addressInvalid : undefined;
  });
  const owner = computed(() => {
    if (isRefusal(error.value, "WORKSPACE_OWNER_INELIGIBLE")) {
      return messages.value.fields.ownerIneligible;
    }
    return rejectedFields(error.value).includes("ownerEmail") ? ownerInvalid?.() : undefined;
  });
  const problem = computed(() => {
    if (!error.value || name.value || address.value || owner.value) return undefined;
    if (isRefusal(error.value, "WORKSPACE_CHANGED"))
      return messages.value.settings.changedMeanwhile;
    return describeApiError(error.value);
  });

  return { name, address, owner, problem };
}
