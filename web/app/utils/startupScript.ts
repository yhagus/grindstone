import { startupMessages } from "../messages/startup";
import { APPEARANCE_STORAGE_KEY } from "./appearance";
import { DEFAULT_LOCALE, LOCALE_STORAGE_KEY } from "./locale";

interface StartupSettings {
  languageKey: string;
  appearanceKey: string;
  defaultLanguage: string;
  /** The loading text in every language of the interface. */
  loading: Record<string, string>;
}

/**
 * Sets the language and the appearance on `<html>` before the first paint, so that no other theme
 * flashes. The browser runs a copy of this function without the rest of the module, so it uses
 * nothing from outside. It copies unknown choices too: `main.css` ignores them, and the application
 * replaces them when it starts.
 */
function prepareFirstPaint(settings: StartupSettings): void {
  const root = document.documentElement;
  let chosenLanguage = "";
  let appearance = "{}";
  try {
    chosenLanguage = localStorage.getItem(settings.languageKey) ?? chosenLanguage;
    appearance = localStorage.getItem(settings.appearanceKey) ?? appearance;
  } catch {
    // The browser blocks site data.
  }

  const candidates = [chosenLanguage, ...navigator.languages.map((tag) => tag.split("-")[0] ?? "")];
  const isTranslated = (language: string) => Object.hasOwn(settings.loading, language);
  root.lang = candidates.find(isTranslated) ?? settings.defaultLanguage;
  // spa-loading-template.html shows it.
  root.dataset.loadingText = settings.loading[root.lang];

  try {
    Object.assign(root.dataset, JSON.parse(appearance));
  } catch {
    // Not written by this application. The defaults apply.
  }
}

/** The script that `nuxt.config.ts` puts in the head of the HTML shell. */
export function buildStartupScript(): string {
  const settings: StartupSettings = {
    languageKey: LOCALE_STORAGE_KEY,
    appearanceKey: APPEARANCE_STORAGE_KEY,
    defaultLanguage: DEFAULT_LOCALE,
    loading: Object.fromEntries(
      Object.entries(startupMessages).map(([language, { loading }]) => [language, loading]),
    ),
  };
  return `(${prepareFirstPaint})(${JSON.stringify(settings)})`;
}
