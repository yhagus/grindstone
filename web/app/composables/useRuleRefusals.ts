import { automationMessages } from "~/messages/automations";

interface RuleRefusals {
  /** What the API refused last in the rule or in its preview. */
  refusal: Readonly<ShallowRef<RefusedRule | undefined>>;
  /** Whether the user would pass on more than they may, until they edit the permissions. */
  isDelegationRefused: ComputedRef<boolean>;
  /** Runs `request` with the rule as it is now, and notes what the API refuses in it. */
  send(request: (sent: AutomationContent) => Promise<void>): Promise<void>;
  /** The work items that the rule would find if it was saved like this in `place`. */
  previewDraft(
    place: AutomationRulePlace,
    exclusions: readonly AutomationRulePlace[],
  ): Promise<AutomationMatches>;
  /** Why the rule is not saved. */
  explain(error: unknown): string;
  clear(): void;
}

/** Keeps and explains what the API refuses in a rule while somebody writes or changes it. */
export function useRuleRefusals(
  workspaceId: string,
  readContent: () => AutomationContent,
): RuleRefusals {
  const messages = useMessages(automationMessages);
  const { describeApiError } = useApiErrorMessages();
  const requests = useAutomationRequests(workspaceId);
  const refusal = shallowRef<RefusedRule>();
  const refusedGrants = shallowRef<readonly WorkspaceGrant[]>();

  async function noteRefusal<Result>(
    request: (sent: AutomationContent) => Promise<Result>,
  ): Promise<Result> {
    const sent = readContent();
    refusal.value = undefined;
    try {
      return await request(sent);
    } catch (failure) {
      refusal.value = readRefusedRule(failure, sent);
      throw failure;
    }
  }

  return {
    refusal,
    isDelegationRefused: computed(() => refusedGrants.value === readContent().grants),
    async send(request) {
      const { grants } = readContent();
      refusedGrants.value = undefined;
      try {
        await noteRefusal(request);
      } catch (failure) {
        if (isRefusal(failure, "DELEGATION_EXCEEDED")) refusedGrants.value = grants;
        throw failure;
      }
    },
    previewDraft: (place, exclusions) =>
      noteRefusal(({ filter, timeZone, grants }) =>
        requests.previewDraft(place, {
          filter,
          timeZone,
          grants,
          exclusions: exclusions.map(toBranch),
        }),
      ),
    explain(error) {
      if (isRefusal(error, "VALIDATION_FAILED")) return messages.value.edit.invalid;
      if (isRefusal(error, "DELEGATION_EXCEEDED")) return messages.value.edit.delegation;
      return describeApiError(error);
    },
    clear() {
      refusal.value = undefined;
      refusedGrants.value = undefined;
    },
  };
}
