interface LocaleControl {
  locale: ComputedRef<Locale>;
  /** Changes the language of the interface and remembers it, see `usePreferences()`. */
  setLocale(locale: Locale): void;
}

/** The language of the interface. The account decides, then this device, then the browser. */
export function useLocale(): LocaleControl {
  const { devicePreferences } = useNuxtApp().$settings;
  const { preferences, setPreferences } = usePreferences();

  return {
    locale: computed(
      () =>
        preferences.value.language ||
        devicePreferences.current.value.language ||
        readBrowserLocale(),
    ),
    setLocale(language) {
      setPreferences({ language });
    },
  };
}
