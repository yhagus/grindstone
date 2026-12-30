interface IntakeSubmission extends Omit<IntakeDraft, "attempt" | "renew"> {
  /** Whether files follow, before the request is handed over. */
  hasFiles: WritableComputedRef<boolean>;
  /** Makes the request, once. After a failure, everything stays as it was. */
  send(): Promise<IntakeRequest>;
}

/** Fills in an intake form as a member, who adds files after `request` made the request. */
export function useIntakeSubmission(
  readForm: () => IntakeForm,
  request: (body: NewIntakeRequest) => Promise<IntakeRequest>,
): IntakeSubmission {
  const profile = useLoadedProfile();
  const {
    attempt,
    renew: _renew,
    ...draft
  } = useIntakeDraft(
    `intake-draft:${profile.value?.id ?? ""}:${readForm().id}`,
    () => readForm().questions,
  );
  const hasFiles = computed({
    get: () => {
      const { attachments } = readForm();
      return attachments === "required" || (attachments === "optional" && draft.hasFiles.value);
    },
    set: (chosen) => {
      draft.hasFiles.value = chosen;
    },
  });

  return {
    ...draft,
    hasFiles,
    send: () => attempt((body) => request({ ...body, withAttachments: hasFiles.value })),
  };
}
