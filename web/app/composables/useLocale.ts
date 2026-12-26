interface LocaleControl {
  locale: Readonly<Ref<Locale>>;
  /** Changes the language of the interface and remembers it in this browser. */
  setLocale(locale: Locale): void;
}

/** The language of the interface. */
export function useLocale(): LocaleControl {
  const locale = useState<Locale>("locale", readPreferredLocale);

  return {
    locale: readonly(locale),
    setLocale(chosen) {
      locale.value = chosen;
      storeLocale(chosen);
    },
  };
}
