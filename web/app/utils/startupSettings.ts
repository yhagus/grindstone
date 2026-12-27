/**
 * What the startup script and the application share. `nuxt.config.ts` loads this file too, so it imports
 * nothing. Local storage holds JSON under each of the keys.
 */

/** Which sign-in is open, see `sharedSession.ts`. */
export const SESSION_RECORD_KEY = "session";

/** What visitors chose on this device without signing in here. */
export const DEVICE_PREFERENCES_KEY = "preferences";

/** The device's copies of settings of the account are below this. */
export const ACCOUNT_COPY_PREFIX = "account:";
export const ACCOUNT_PREFERENCES_NAME = "preferences";

/** The preferences that `main.css` reads from attributes of `<html>`, such as `data-font-size`. */
export const APPEARANCE_FIELDS = [
  "theme",
  "accent",
  "density",
  "fontSize",
  "motion",
  "sidebarAppearance",
] as const;
