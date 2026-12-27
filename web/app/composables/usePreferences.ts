interface PreferencesControl {
  preferences: ComputedRef<Preferences>;
  /**
   * Applies `changes` at once. Signed in, they follow the account of the user. Otherwise they stay on
   * this device.
   */
  setPreferences(changes: Partial<Preferences>): void;
}

/** How the user likes the application to look and to write dates. */
export function usePreferences(): PreferencesControl {
  const { sessionId, accountPreferences, devicePreferences } = useNuxtApp().$settings;

  return {
    preferences: computed(() =>
      sessionId.value ? accountPreferences.values.value : devicePreferences.current.value,
    ),
    setPreferences(changes) {
      if (sessionId.value) accountPreferences.change(changes);
      else devicePreferences.update((latest) => ({ ...latest, ...changes }));
    },
  };
}
