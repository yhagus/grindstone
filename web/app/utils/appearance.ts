/** How the interface looks. The first value of each list is the default. */
export const APPEARANCE_CHOICES = {
  theme: ["system", "light", "dark"],
  density: ["standard", "compact", "comfortable"],
  fontSize: ["medium", "small", "large"],
  motion: ["system", "reduced"],
} as const;

type Choices = typeof APPEARANCE_CHOICES;
export type Appearance = { [Name in keyof Choices]: Choices[Name][number] };

/** Local storage holds the choices of this browser here, as JSON. */
export const APPEARANCE_STORAGE_KEY = "appearance";

/** The choices made in this browser before, and the default for every other one. */
export function readStoredAppearance(): Appearance {
  const stored = readStoredObject();
  return {
    theme: readChoice(APPEARANCE_CHOICES.theme, stored.theme),
    density: readChoice(APPEARANCE_CHOICES.density, stored.density),
    fontSize: readChoice(APPEARANCE_CHOICES.fontSize, stored.fontSize),
    motion: readChoice(APPEARANCE_CHOICES.motion, stored.motion),
  };
}

export function storeAppearance(appearance: Appearance): void {
  try {
    localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(appearance));
  } catch {
    // The browser blocks site data. The choices then last until the page is reloaded.
  }
}

/** Hands the choices to `main.css`, as attributes of `<html>` such as `data-font-size`. */
export function showAppearance(appearance: Appearance): void {
  Object.assign(document.documentElement.dataset, appearance);
}

function readChoice<Choice extends string>(
  choices: readonly [Choice, ...Choice[]],
  value: unknown,
): Choice {
  return choices.find((choice) => choice === value) ?? choices[0];
}

function readStoredObject(): Partial<Record<keyof Appearance, unknown>> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(APPEARANCE_STORAGE_KEY) ?? "{}");
    return typeof stored === "object" && stored !== null ? stored : {};
  } catch {
    return {};
  }
}
