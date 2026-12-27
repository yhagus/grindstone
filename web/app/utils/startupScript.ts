import { startupMessages } from "../messages/startup";
import { DEFAULT_LOCALE } from "./locale";
import {
  ACCOUNT_COPY_PREFIX,
  ACCOUNT_PREFERENCES_NAME,
  APPEARANCE_FIELDS,
  DEVICE_PREFERENCES_KEY,
  SESSION_RECORD_KEY,
} from "./startupSettings";

interface StartupSettings {
  sessionKey: string;
  accountKey: string;
  deviceKey: string;
  appearanceFields: readonly string[];
  defaultLanguage: string;
  /** The loading text in every language of the interface. */
  loading: Record<string, string>;
}

/** What local storage can hold under any of the keys. */
interface StoredParts {
  /** Of the session. */
  id?: string;
  status?: string;
  /** Of the copy of the account. */
  sessionId?: string;
  saved?: Record<string, string>;
  unsaved?: Record<string, string>;
}

/**
 * Sets the language and the appearance on `<html>` before the first paint, so that no other theme
 * flashes. It chooses between the account and the device as `usePreferences()` does. The browser runs a
 * copy of this function without the rest of the module, so it uses nothing from outside. It copies
 * unknown choices too: `main.css` ignores them, and the application replaces them when it starts.
 */
function prepareFirstPaint(settings: StartupSettings): void {
  const root = document.documentElement;
  const read = (key: "sessionKey" | "accountKey" | "deviceKey") => {
    try {
      return JSON.parse(localStorage.getItem(settings[key]) ?? "{}") ?? {};
    } catch {
      // The browser blocks site data, or something else wrote this.
      return {};
    }
  };

  const session: StoredParts = read("sessionKey");
  const copy: StoredParts = read("accountKey");
  const device: Record<string, string> = read("deviceKey");
  const isSignedIn = session.status === "open" && session.id === copy.sessionId;
  const account = isSignedIn ? { ...(copy.saved ?? device), ...copy.unsaved } : device;

  const candidates = [
    account.language,
    device.language,
    ...navigator.languages.map((tag) => tag.split("-")[0]),
  ];
  const isTranslated = (language = "") => Object.hasOwn(settings.loading, language);
  root.lang = candidates.find(isTranslated) ?? settings.defaultLanguage;
  // spa-loading-template.html shows it.
  root.dataset.loadingText = settings.loading[root.lang];

  for (const field of settings.appearanceFields) {
    if (account[field]) root.dataset[field] = account[field];
  }
}

/** The script that `nuxt.config.ts` puts in the head of the HTML shell. */
export function buildStartupScript(): string {
  const settings: StartupSettings = {
    sessionKey: SESSION_RECORD_KEY,
    accountKey: ACCOUNT_COPY_PREFIX + ACCOUNT_PREFERENCES_NAME,
    deviceKey: DEVICE_PREFERENCES_KEY,
    appearanceFields: APPEARANCE_FIELDS,
    defaultLanguage: DEFAULT_LOCALE,
    loading: Object.fromEntries(
      Object.entries(startupMessages).map(([language, { loading }]) => [language, loading]),
    ),
  };
  return `(${prepareFirstPaint})(${JSON.stringify(settings)})`;
}
