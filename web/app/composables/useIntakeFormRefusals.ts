import { intakeMessages } from "~/messages/intake";

interface IntakeFormRefusals {
  /** What the API refused last in the form. */
  refused: Readonly<ShallowRef<RefusedForm | undefined>>;
  /** Runs `request` and notes what the API refuses in the content that it sends. */
  note<Result>(request: () => Promise<Result>): Promise<Result>;
  /** Why the form is not saved. */
  explain(error: unknown): string;
  clear(): void;
}

/** Keeps and explains what the API refuses in an intake form while somebody writes or changes it. */
export function useIntakeFormRefusals(readContent: () => IntakeFormContent): IntakeFormRefusals {
  const messages = useMessages(intakeMessages);
  const { describeApiError } = useApiErrorMessages();
  const { describeIntakeRefusal } = useIntakeRefusals();
  const refused = shallowRef<RefusedForm>();

  return {
    refused,
    async note(request) {
      const content = readContent();
      refused.value = undefined;
      try {
        return await request();
      } catch (failure) {
        refused.value = { content, paths: rejectedFields(failure) };
        throw failure;
      }
    },
    explain(error) {
      if (isRefusal(error, "VALIDATION_FAILED")) return messages.value.refused.invalid;
      return describeIntakeRefusal(error) ?? describeApiError(error);
    },
    clear() {
      refused.value = undefined;
    },
  };
}
