/** What takes keys for itself: text, a choice from a list or its own shortcuts. */
const FIELD = "input, textarea, select, [role=textbox], [role=searchbox], [role=combobox]";
/** An open work item can be a dialog too. The shortcuts are about it then. */
const DIALOG =
  "dialog[open], [role=dialog]:not([data-keeps-shortcuts]), [role=alertdialog], [role=menu]";
/** What Enter activates by itself. */
const CONTROL = "a[href], button, summary, [role=button]";

/** The key that an input method reports in place of the real one, in browsers without `isComposing`. */
const COMPOSING_KEY_CODE = 229;

/** Whether the press belongs to an input method, which is putting a character together. */
export function isComposing(event: KeyboardEvent): boolean {
  return event.isComposing || event.keyCode === COMPOSING_KEY_CODE;
}

/** Whether the press goes to an editor with formatting, which has shortcuts such as Ctrl+B of its own. */
export function isInEditor(event: KeyboardEvent): boolean {
  const target = readTarget(event);
  return target instanceof HTMLElement && target.isContentEditable;
}

/** Whether the press opens the menu of what has the focus, on a keyboard without a key for that. */
export function isMenuPress(event: KeyboardEvent): boolean {
  return event.key === "F10" && event.shiftKey && !event.ctrlKey && !event.altKey && !event.metaKey;
}

/** Whether the press goes to anything that the user types or chooses in. */
export function isInField(event: KeyboardEvent): boolean {
  return isInEditor(event) || Boolean(readTarget(event)?.closest(FIELD));
}

/** Whether the press goes to a link or button, which Enter activates. */
export function isOnControl(event: KeyboardEvent): boolean {
  return Boolean(readTarget(event)?.closest(CONTROL));
}

/** A menu counts too, because letters choose something in it. */
export function hasOpenDialog(): boolean {
  return document.querySelector(DIALOG) !== null;
}

/**
 * Whether the press is `key` with nothing held down. Shift counts only for letters, because many
 * keyboards need it to type a character such as `?`.
 */
export function isSinglePress(event: KeyboardEvent, key: string): boolean {
  if (event.ctrlKey || event.metaKey || event.altKey || event.key.toLowerCase() !== key) {
    return false;
  }
  const isLetter = key.toUpperCase() !== key;
  return !(isLetter && event.shiftKey);
}

/** Whether the press is `key` together with Cmd on an Apple device, and with Ctrl on any other. */
export function isModifiedPress(event: KeyboardEvent, key: string): boolean {
  // Ctrl moves the cursor in every field of an Apple device, for example back with B.
  const [modifier, other] = hasCommandKey()
    ? [event.metaKey, event.ctrlKey]
    : [event.ctrlKey, event.metaKey];
  const isAlone = modifier && !other && !event.altKey && !event.shiftKey;
  return isAlone && event.key.toLowerCase() === key;
}

/** The names of the keys to press together, for example `["Ctrl", "K"]`. */
export function nameModifiedPress(key: string): string[] {
  return [nameModifier(), key.toUpperCase()];
}

/** What a key does in the text of a page, together with Alt and Ctrl or Cmd. Tiptap has none of these. */
const PASSAGE_KEYS = {
  comment: { code: "KeyM", name: "M" },
  createItem: { code: "KeyN", name: "N" },
  /** Leads from the text to the menu for the selection, and back. Tab is not free in tables and lists. */
  menu: { code: "Enter", name: "Enter" },
};
export type PassageAction = keyof typeof PASSAGE_KEYS;

/** What the press does with the selected text of a page. `undefined` for any other press. */
export function findPassageAction(event: KeyboardEvent): PassageAction | undefined {
  const hasModifier = event.ctrlKey || event.metaKey;
  // AltGr counts as Ctrl+Alt too, and types a character.
  if (!hasModifier || !event.altKey || event.getModifierState("AltGraph")) return undefined;
  // Together with Alt, `key` is another character on many keyboards.
  return (["comment", "createItem", "menu"] as const).find(
    (action) => PASSAGE_KEYS[action].code === event.code,
  );
}

/** The names of the keys to press together, for example `["Ctrl", "Alt", "M"]`. */
export function namePassageKeys(action: PassageAction): string[] {
  return [nameModifier(), "Alt", PASSAGE_KEYS[action].name];
}

/** The same within a sentence, for example `Ctrl+Alt+M`. */
export function joinPassageKeys(action: PassageAction): string {
  return namePassageKeys(action).join("+");
}

function nameModifier(): string {
  return hasCommandKey() ? "⌘" : "Ctrl";
}

function hasCommandKey(): boolean {
  return /^(Mac|iPhone|iPad)/.test(navigator.platform);
}

/** The element that has the focus, also when it is in a shadow tree. */
function readTarget(event: KeyboardEvent): Element | undefined {
  const [target] = event.composedPath();
  return target instanceof Element ? target : undefined;
}
