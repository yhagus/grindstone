import { projectMessages } from "~/messages/projects";

interface ProjectFormErrors {
  name: ComputedRef<string | undefined>;
  identifier: ComputedRef<string | undefined>;
  description: ComputedRef<string | undefined>;
  timeZone: ComputedRef<string | undefined>;
  lead: ComputedRef<string | undefined>;
  defaultAssignee: ComputedRef<string | undefined>;
  workflow: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/**
 * Explains why the API refused to create or change a project, beside the field it is about.
 * `visibility` is what the refused request asked for.
 */
export function useProjectFormErrors(
  error: Ref<unknown>,
  visibility: () => ProjectVisibility,
): ProjectFormErrors {
  const messages = useMessages(projectMessages);
  const { describeApiError } = useApiErrorMessages();
  const { describeImpactRefusal } = useImpactRefusals();

  function explain(field: string, readText: () => string): ComputedRef<string | undefined> {
    return computed(() => (rejectedFields(error.value).includes(field) ? readText() : undefined));
  }

  /** A private project is closed to people who have roles only in the workspace. */
  function explainPerson(): string {
    const { personOutsidePrivate, personWithoutAccess } = messages.value.fields;
    return visibility() === "private" ? personOutsidePrivate : personWithoutAccess;
  }

  const name = explain("name", () => messages.value.fields.nameInvalid);
  const identifierInvalid = explain("identifier", () => messages.value.fields.identifierInvalid);
  const identifier = computed(() =>
    isRefusal(error.value, "PROJECT_IDENTIFIER_TAKEN")
      ? messages.value.fields.identifierTaken
      : identifierInvalid.value,
  );
  const description = explain("description", () => messages.value.fields.descriptionInvalid);
  const timeZone = explain("timeZone", () => messages.value.fields.timeZoneInvalid);
  const lead = explain("leadId", explainPerson);
  const defaultAssignee = explain("defaultAssigneeId", explainPerson);

  const workflow = explain("workflowId", () => messages.value.fields.workflowGone);

  const fields = [name, identifier, description, timeZone, lead, defaultAssignee, workflow];
  const problem = computed(() => {
    if (!error.value || fields.some((field) => field.value)) return undefined;
    if (isRefusal(error.value, "PROJECT_CHANGED")) return messages.value.settings.changedMeanwhile;
    if (isRefusal(error.value, "DELEGATION_EXCEEDED"))
      return messages.value.settings.openingExceeds;
    return describeImpactRefusal(error.value) ?? describeApiError(error.value);
  });

  return { name, identifier, description, timeZone, lead, defaultAssignee, workflow, problem };
}
