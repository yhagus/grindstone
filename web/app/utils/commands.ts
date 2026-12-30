import type { Component } from "vue";

/** Opens the list of commands together with Cmd or Ctrl. */
export const COMMANDS_KEY = "k";

/**
 * What a command is about. It is offered only while that is there, and never runs for another one than
 * it was offered for.
 */
export type CommandScope = "identity" | "workspace" | "selection";

/** Something that the user can run from the list of commands and, with a key, from anywhere. */
export interface Command {
  /** Differs from that of every other command. */
  id: string;
  label: string;
  icon: Component;
  /**
   * Set it for everything that needs a permission or a membership: the API is then asked again before
   * the command runs. Without it, the command changes only the interface of this user.
   */
  scope?: CommandScope;
  /** Set it to `false` while the user may not or cannot run it. The command is then not offered. */
  isAvailable?: boolean;
  /** The command is listed but does nothing, because its result is what the user has already. */
  isCurrent?: boolean;
  /** Tells apart what the label alone does not, for example the section of a screen. */
  hint?: string;
  /** A current excerpt from a workspace search. */
  snippet?: string;
  /** A result of a search needs the API to look it up by ID before opening it. */
  recheck?(): Promise<Command | undefined>;
  /**
   * Runs it with one press while nobody types, in lower case, such as `j` or `escape`. Users can turn
   * these keys off.
   */
  singleKey?: string;
  /** Keeps `singleKey` for those who turned such keys off, for a key that nobody presses by accident. */
  hasFixedKey?: boolean;
  /** Runs it together with Cmd or Ctrl, outside editors, in lower case. */
  modifiedKey?: string;
  run(): unknown;
}

export interface CommandGroup {
  id: string;
  title: string;
  /** Shown only in answer to a search, because there can be hundreds. */
  isSearchOnly?: boolean;
  commands: Command[];
}

/** What keyboards print on the keys that do not type a character. */
const KEY_NAMES: Partial<Record<string, string>> = { enter: "Enter", escape: "Esc" };

/** The names of the keys that run `command`. Empty when it has none. */
export function nameKeys({ singleKey, modifiedKey }: Command): string[] {
  if (modifiedKey) return nameModifiedPress(modifiedKey);
  return singleKey ? [KEY_NAMES[singleKey] ?? singleKey.toUpperCase()] : [];
}
