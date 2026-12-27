import { customFieldMessages } from "~/messages/customFields";

interface CustomFieldErrors {
  /** What is wrong with each part of the definition. */
  fields: ComputedRef<Partial<Record<keyof CustomFieldContent, string>>>;
  /** What is wrong with single options, by their place. */
  options: ComputedRef<ReadonlyMap<number, string>>;
}

/** Explains why the API refused the definition of a custom field, for what only that has. */
export function useCustomFieldErrors(
  readRefusal: () => unknown,
  readKey: () => string,
): CustomFieldErrors {
  const messages = useMessages(customFieldMessages);
  const rejected = computed(() => rejectedFields(readRefusal()));

  function describeKeyRefusal(): string | undefined {
    const { keyInvalid, keyStandard, keyTaken } = messages.value.definition;
    if (isRefusal(readRefusal(), "CUSTOM_FIELD_KEY_TAKEN")) return keyTaken;
    if (!rejected.value.includes("key")) return undefined;
    return isStandardFieldKey(readKey()) ? keyStandard : keyInvalid;
  }

  return {
    fields: computed(() => {
      const texts = messages.value.definition;
      return dropMissing<Record<keyof CustomFieldContent, string>>({
        key: describeKeyRefusal(),
        options: rejected.value.includes("config.options") ? texts.optionsMissing : undefined,
        currency: rejected.value.includes("config.currency") ? texts.currencyInvalid : undefined,
        min: rejected.value.includes("config.min") ? texts.limitInvalid : undefined,
        max: rejected.value.includes("config.max") ? texts.maxInvalid : undefined,
      });
    }),
    options: computed(() => {
      const places = rejected.value.flatMap(
        (path) => /^config\.options\.(\d+)\./.exec(path)?.[1] ?? [],
      );
      const { optionInvalid } = messages.value.definition;
      return new Map(places.map((place) => [Number(place), optionInvalid]));
    }),
  };
}
