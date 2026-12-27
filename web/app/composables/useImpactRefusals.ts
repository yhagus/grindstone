import { workflowImpactMessages } from "~/messages/workflowImpact";

/** Explains why the API refused a change because of what it touches, or returns `undefined`. */
export function useImpactRefusals(): {
  describeImpactRefusal(error: unknown): string | undefined;
} {
  const messages = useMessages(workflowImpactMessages);

  return {
    describeImpactRefusal(error) {
      const { impactChanged, replacementRequired, replacementGone, effectMismatch } =
        messages.value.refusals;
      if (isRefusal(error, "IMPACT_CHANGED")) return impactChanged;
      if (isRefusal(error, "STATUS_REPLACEMENT_REQUIRED")) return replacementRequired;
      if (isRefusal(error, "STATUS_EFFECT_MISMATCH")) return effectMismatch;
      return isReplacementRejected(error) ? replacementGone : undefined;
    },
  };
}
