import { defineMessages } from "../utils/locale";

/**
 * What the browser shows before the application runs. `nuxt.config.ts` writes these messages into the
 * HTML shell, outside the application, so this file imports what others get automatically.
 */
export const startupMessages = defineMessages({
  en: { loading: "Loading", needsJavaScript: "This application needs JavaScript to run." },
  id: { loading: "Memuat", needsJavaScript: "Aplikasi ini memerlukan JavaScript." },
});
