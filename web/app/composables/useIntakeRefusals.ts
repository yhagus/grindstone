import { intakeMessages } from "~/messages/intake";

interface IntakeRefusals {
  /** What only an intake form or request refuses, or `undefined` for anything else. */
  describeIntakeRefusal(error: unknown): string | undefined;
  /** Why a request was not made. `refused` is what the API refused in the answers to `questions`. */
  describeSubmissionRefusal(
    error: unknown,
    refused: RefusedAnswers | undefined,
    questions: readonly IntakeQuestion[],
  ): string;
}

/** Explains the refusals of the API that belong to the intake of a project, in the current language. */
export function useIntakeRefusals(): IntakeRefusals {
  const messages = useMessages(intakeMessages);
  const { describeApiError } = useApiErrorMessages();

  function describeIntakeRefusal(error: unknown): string | undefined {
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
  }

  return {
    describeIntakeRefusal,
    describeSubmissionRefusal(error, refused, questions) {
      if (isRefusal(error, "SERVICE_UNAVAILABLE")) return messages.value.refused.withoutStorage;
      if (!isRefusal(error, "VALIDATION_FAILED")) {
        return describeIntakeRefusal(error) ?? describeApiError(error);
      }
      const isAnswerShown = questions.some(({ id }) => refused?.questionIds.includes(id));
      const { answersRefused, formChanged } = messages.value.submission;
      return isAnswerShown ? answersRefused : formChanged;
    },
  };
}
