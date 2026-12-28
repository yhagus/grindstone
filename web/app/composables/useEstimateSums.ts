import { estimationMessages } from "~/messages/estimation";

interface EstimateSum {
  /** What the numbers count, such as points. */
  name: string;
  text: string;
}

/** Writes how much of the estimated work is completed. Estimates without amounts have no sum. */
export function useEstimateSums(): {
  describeSum(estimates: NonNullable<ItemProgress["estimates"]>): EstimateSum | undefined;
} {
  const { locale } = useLocale();
  const messages = useMessages(estimationMessages);

  return {
    describeSum({ unit, total, completed }) {
      if (total === undefined || completed === undefined) return undefined;
      const { estimated, completedOf } = messages.value.progress;
      return {
        name: estimated[unit ?? "none"],
        text: completedOf(formatAmount(locale.value, completed), formatAmount(locale.value, total)),
      };
    },
  };
}
