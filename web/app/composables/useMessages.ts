/** The messages of `catalogue`, from `defineMessages`, in the current language. */
export function useMessages<Messages>(catalogue: Record<Locale, Messages>): ComputedRef<Messages> {
  const { locale } = useLocale();
  return computed(() => catalogue[locale.value]);
}
