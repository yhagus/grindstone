import { intakeMessages } from "~/messages/intake";

interface IntakeRefusals {
  /** What only an intake form or request refuses, or `undefined` for anything else. */
  describeIntakeRefusal(error: unknown): string | undefined;
}

/** Explains the refusals of the API that belong to the intake of a project, in the current language. */
export function useIntakeRefusals(): IntakeRefusals {
  const messages = useMessages(intakeMessages);

  return {
    describeIntakeRefusal(error) {
      if (!(error instanceof ApiError)) return undefined;
      const { refused } = messages.value;
      switch (error.errorCode) {
        case "INTAKE_FORM_CHANGED":
          return refused.changedMeanwhile;
        case "INTAKE_FORM_ARCHIVED":
          return refused.archived;
        case "INTAKE_DESTINATION_UNAVAILABLE":
          return refused.destinationGone;
        case "INTAKE_ATTACHMENT_REQUIRED":
          return refused.fileMissing;
        default:
          return undefined;
      }
    },
  };
}
