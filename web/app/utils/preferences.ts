import type { components } from "../generated/api";

/** How the user likes the application to look and to write dates. An empty text means: as the device. */
export type Preferences = components["schemas"]["v1Preferences"];

/** The values of each preference with a fixed list, in the order shown. */
export const PREFERENCE_CHOICES = {
  theme: ["light", "dark", "system"],
  accent: ["black", "indigo", "violet", "blue", "teal", "green", "orange", "rose"],
  density: ["compact", "standard", "comfortable"],
  fontSize: ["small", "medium", "large"],
  motion: ["system", "reduced"],
  sidebarAppearance: ["neutral", "accent"],
  language: ["", "en", "id"],
  dateFormat: ["medium", "dmy", "mdy", "iso"],
  timeFormat: ["24h", "12h"],
  firstWeekday: ["monday", "saturday", "sunday"],
} as const satisfies { [Name in keyof Preferences]?: readonly Preferences[Name][] };

/** The same as in internal/biz/preferences.go. */
export const DEFAULT_PREFERENCES: Preferences = {
  theme: "light",
  accent: "black",
  density: "standard",
  fontSize: "medium",
  motion: "system",
  sidebarAppearance: "neutral",
  language: "",
  timeZone: "",
  dateFormat: "medium",
  timeFormat: "24h",
  firstWeekday: "monday",
  singleKeyShortcuts: true,
};

export const PREFERENCE_FIELDS = [
  "theme",
  "accent",
  "density",
  "fontSize",
  "motion",
  "sidebarAppearance",
  "language",
  "timeZone",
  "dateFormat",
  "timeFormat",
  "firstWeekday",
  "singleKeyShortcuts",
] as const satisfies (keyof Preferences)[];

/** The preferences in `stored` that this version of the application knows. */
export function readPreferences(stored: unknown): Partial<Preferences> {
  const { timeZone, singleKeyShortcuts, ...choices } = toRecord(stored);
  return dropMissing<Preferences>({
    theme: findChoice(PREFERENCE_CHOICES.theme, choices.theme),
    accent: findChoice(PREFERENCE_CHOICES.accent, choices.accent),
    density: findChoice(PREFERENCE_CHOICES.density, choices.density),
    fontSize: findChoice(PREFERENCE_CHOICES.fontSize, choices.fontSize),
    motion: findChoice(PREFERENCE_CHOICES.motion, choices.motion),
    sidebarAppearance: findChoice(PREFERENCE_CHOICES.sidebarAppearance, choices.sidebarAppearance),
    language: findChoice(PREFERENCE_CHOICES.language, choices.language),
    dateFormat: findChoice(PREFERENCE_CHOICES.dateFormat, choices.dateFormat),
    timeFormat: findChoice(PREFERENCE_CHOICES.timeFormat, choices.timeFormat),
    firstWeekday: findChoice(PREFERENCE_CHOICES.firstWeekday, choices.firstWeekday),
    timeZone: typeof timeZone === "string" ? timeZone : undefined,
    singleKeyShortcuts: typeof singleKeyShortcuts === "boolean" ? singleKeyShortcuts : undefined,
  });
}

/** Hands the look of the interface to `main.css`. */
export function showAppearance(preferences: Preferences): void {
  for (const field of APPEARANCE_FIELDS) {
    document.documentElement.dataset[field] = preferences[field];
  }
}

function findChoice<Choice extends string>(
  choices: readonly Choice[],
  value: unknown,
): Choice | undefined {
  return choices.find((choice) => choice === value);
}
