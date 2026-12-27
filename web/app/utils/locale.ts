/** The languages of the interface, each under its own name. */
export const LOCALE_NAMES = { en: "English", id: "Bahasa Indonesia" } as const;

export type Locale = keyof typeof LOCALE_NAMES;

export const DEFAULT_LOCALE: Locale = "en";
export const LOCALE_STORAGE_KEY = "language";

/**
 * Declares the messages of one part of the interface in every language. English sets the shape, so a
 * message that another language lacks fails `pnpm typecheck`.
 */
export function defineMessages<Messages>(catalogue: {
  en: Messages;
  id: NoInfer<Messages>;
}): Record<Locale, Messages> {
  return catalogue;
}

export function isLocale(value: unknown): value is Locale {
  return typeof value === "string" && Object.hasOwn(LOCALE_NAMES, value);
}

/** The language chosen here before, else the first one of the browser that has a translation. */
export function readPreferredLocale(): Locale {
  const stored = readStoredLocale();
  if (stored) return stored;

  // A browser lists regions too, such as "id-ID".
  const languages = navigator.languages.map((tag) => tag.split("-")[0]);
  return languages.find(isLocale) ?? DEFAULT_LOCALE;
}

export function storeLocale(locale: Locale): void {
  try {
    localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // The browser blocks site data. The choice then lasts until the page is reloaded.
  }
}

function readStoredLocale(): Locale | undefined {
  try {
    const stored = localStorage.getItem(LOCALE_STORAGE_KEY);
    return isLocale(stored) ? stored : undefined;
  } catch {
    return undefined;
  }
}
