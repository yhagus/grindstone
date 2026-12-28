import { estimationMessages } from "~/messages/estimation";

/** Puts an estimation scale into words, in the current language. */
export function useEstimationTexts(): {
  /** Its kind and its values, such as "Hours: 0.5, 1, 2". */
  describeScale(scale: EstimationScale): string;
} {
  const messages = useMessages(estimationMessages);
  const { locale } = useLocale();

  function describeValue({ label, amount }: EstimationScale["values"][number]): string {
    if (amount === undefined || amount === label) return label;
    return messages.value.values.withAmount(label, formatAmount(locale.value, amount));
  }

  return {
    describeScale: ({ kind, values }) =>
      `${messages.value.kinds[kind]}: ${values.map(describeValue).join(", ")}`,
  };
}
