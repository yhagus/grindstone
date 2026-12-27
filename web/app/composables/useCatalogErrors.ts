import type { CatalogTexts } from "~/messages/catalogs";

interface CatalogErrorOptions {
  refusals: Catalog<CatalogEntry, CatalogContent>["refusals"];
  readTexts: () => CatalogTexts;
  /** Explains what only this catalog refuses. */
  explain?: (error: unknown) => string | undefined;
}

interface CatalogErrors {
  /** What is wrong with each field, by its name. */
  fields: ComputedRef<Partial<Record<string, string>>>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/** Explains why the API refused to create or change an entry of a catalog, beside the field it is about. */
export function useCatalogErrors(
  error: Ref<unknown>,
  { refusals, readTexts, explain }: CatalogErrorOptions,
): CatalogErrors {
  const { describeApiError } = useApiErrorMessages();

  const fields = computed(() => {
    const texts = readTexts().fields;
    if (refusals.nameTaken && isRefusal(error.value, refusals.nameTaken)) {
      return { name: texts.nameTaken };
    }
    const rejected = rejectedFields(error.value);
    return dropMissing<Record<string, string>>({
      name: rejected.includes("name") ? texts.nameInvalid : undefined,
      color: rejected.includes("color") ? texts.colorInvalid : undefined,
      description: rejected.includes("description") ? texts.descriptionInvalid : undefined,
    });
  });
  const problem = computed(() => {
    if (!error.value || Object.keys(fields.value).length > 0) return undefined;
    if (isRefusal(error.value, refusals.changed)) return readTexts().edit.changedMeanwhile;
    return explain?.(error.value) ?? describeApiError(error.value);
  });

  return { fields, problem };
}
