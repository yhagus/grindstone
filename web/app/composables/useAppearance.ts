interface AppearanceControl {
  appearance: Readonly<Ref<Appearance>>;
  /** Applies the choices in `change` at once and remembers them in this browser. */
  setAppearance(change: Partial<Appearance>): void;
}

/** How the interface looks. `main.css` turns each choice into tokens. */
export function useAppearance(): AppearanceControl {
  const appearance = useState<Appearance>("appearance", readStoredAppearance);

  return {
    appearance: readonly(appearance),
    setAppearance(change) {
      appearance.value = { ...appearance.value, ...change };
      storeAppearance(appearance.value);
    },
  };
}
