import type { components } from "../generated/api";
import type { CatalogContent } from "./catalogs";
import { findDifferences, rebaseContent } from "./edits";
import type { Locale } from "./locale";
import { arrangeLike, isSameOrder } from "./order";
import { STANDARD_FIELDS } from "./transitionRequirements";

/** A property of work items that the workspace defines. */
export type CustomField = components["schemas"]["v1CustomFieldView"];
export type CustomFieldType = CustomField["type"];
export type CustomFieldOption = components["schemas"]["v1CustomFieldViewOption"];

/**
 * A value as the API takes and gives it. `null` is none. Numbers are decimal strings, a date is
 * `YYYY-MM-DD`, a time RFC 3339, and options and people are IDs.
 */
export type CustomFieldValue = string | boolean | string[] | null;

/** What the form of a custom field edits. The key and the type are fixed once the field exists. */
export type CustomFieldContent = CatalogContent & {
  key: string;
  description: string;
  type: CustomFieldType;
  /** One that the API does not know yet has an ID from `startOption()`. */
  options: CustomFieldOption[];
  currency: string;
  /** Empty for as many decimals as the API allows. */
  decimals: string;
  /** Empty without a limit, like `max`. */
  min: string;
  max: string;
};

/** How many custom fields a workspace can have, and options a field. */
export const MOST_CUSTOM_FIELDS = 200;
export const MOST_FIELD_OPTIONS = 100;
/** How many work items a value can refer to. */
export const MOST_REFERENCES = 20;
/** How many decimals a number can have at most. */
export const MOST_DECIMALS = 6;
const LONGEST_KEY = 64;

export const BLANK_CUSTOM_FIELD: CustomFieldContent = {
  name: "",
  key: "",
  description: "",
  type: "text",
  options: [],
  currency: "",
  decimals: "",
  min: "",
  max: "",
};

export function hasOptions(type: CustomFieldType): boolean {
  return type === "select" || type === "multi_select";
}

export function isNumeric(type: CustomFieldType): boolean {
  return type === "number" || type === "currency" || type === "percentage";
}

/** Whether a value of this type is a list of IDs. */
export function holdsSeveral(type: CustomFieldType): boolean {
  return type === "multi_select" || type === "users" || type === "work_items";
}

/** Whether a user chooses the whole value of this type at once, instead of typing it. */
export function isSingleChoice(type: CustomFieldType): boolean {
  return type === "select" || type === "checkbox" || type === "user";
}

/** Whether a project or list can give new work items a value of this type. */
export function canHaveDefault(type: CustomFieldType): boolean {
  return type !== "work_items";
}

export function readCustomFieldContent(field: CustomField): CustomFieldContent {
  const { name, key, description, type, config } = field;
  const { options, currency = "", decimals, min = "", max = "" } = config;
  return {
    name,
    key,
    description,
    type,
    options,
    currency,
    decimals: decimals === undefined ? "" : String(decimals),
    min,
    max,
  };
}

/** The configuration for the API, without what the type does not have. */
export function toFieldConfig(
  content: CustomFieldContent,
): components["schemas"]["v1CustomFieldConfig"] {
  const { type, options, currency, decimals, min, max } = content;
  return {
    options: hasOptions(type) ? options.map(toStoredOption) : undefined,
    currency: type === "currency" ? currency : undefined,
    ...(isNumeric(type) && {
      decimals: decimals === "" ? undefined : Number(decimals),
      min: min.trim() || undefined,
      max: max.trim() || undefined,
    }),
  };
}

/** The keys under which every work item shows something. The API gives none of them to a custom field. */
const RESERVED_KEYS: readonly string[] = [
  ...STANDARD_FIELDS,
  "title",
  "review_link",
  "status",
  "list",
  "project",
  "key",
  "parent",
  "sub_items",
  "relationships",
  "created_by",
  "created_at",
  "updated_at",
  "archived_at",
];

export function isReservedFieldKey(key: string): boolean {
  return RESERVED_KEYS.includes(key);
}

/**
 * A key for a new field with this name, which is neither reserved nor one of `takenKeys`. An empty text when
 * the name has no letter for one.
 */
export function suggestFieldKey(name: string, takenKeys: readonly string[]): string {
  const base = toFieldKey(name);
  const isFree = (key: string): boolean => !isReservedFieldKey(key) && !takenKeys.includes(key);
  let key = base;
  for (let number = 2; key !== "" && !isFree(key); number += 1) {
    const ending = `_${number}`;
    key = base.slice(0, LONGEST_KEY - ending.length) + ending;
  }
  return key;
}

function toFieldKey(name: string): string {
  return name
    .normalize("NFKD")
    .replaceAll(/\p{Mark}/gu, "")
    .toLowerCase()
    .replaceAll(/[^a-z0-9]+/g, "_")
    .replace(/^[^a-z]+/, "")
    .slice(0, LONGEST_KEY)
    .replace(/_+$/, "");
}

const DRAFT_PREFIX = "draft-";
let draftCount = 0;

/** A new option, which gets its real ID from the API. */
export function startOption(color: string): CustomFieldOption {
  draftCount += 1;
  return { id: `${DRAFT_PREFIX}${draftCount}`, name: "", color };
}

function isDraft({ id }: CustomFieldOption): boolean {
  return id.startsWith(DRAFT_PREFIX);
}

function toStoredOption(
  option: CustomFieldOption,
): components["schemas"]["v1CustomFieldConfigOption"] {
  const { id, name, color } = option;
  return { id: isDraft(option) ? undefined : id, name: name.trim(), color };
}

/** Puts the edit of a definition on top of another state, option by option. */
export function rebaseCustomField(
  before: CustomFieldContent,
  edited: CustomFieldContent,
  stored: CustomFieldContent,
): CustomFieldContent {
  return {
    ...rebaseContent(before, edited, stored),
    options: rebaseOptions(before.options, edited.options, stored.options),
  };
}

/**
 * Makes the changes that lead from `before` to `edited` in `stored`. Options that somebody else added or
 * deleted follow `stored`.
 */
function rebaseOptions(
  before: readonly CustomFieldOption[],
  edited: readonly CustomFieldOption[],
  stored: readonly CustomFieldOption[],
): CustomFieldOption[] {
  // A new option of a saved edit has got its real ID. Its name tells which one it is.
  const storedIds = new Map(
    before.filter(isDraft).map((draft) => {
      const saved = stored.find(({ name }) => name === draft.name.trim());
      return [draft.id, saved?.id ?? draft.id];
    }),
  );
  const adoptId = (option: CustomFieldOption): CustomFieldOption => ({
    ...option,
    id: storedIds.get(option.id) ?? option.id,
  });
  const original = before.map(adoptId);
  const wanted = edited.map(adoptId);
  const originalById = new Map(original.map((option) => [option.id, option]));
  const wantedById = new Map(wanted.map((option) => [option.id, option]));

  const kept = stored.flatMap((option) => {
    const start = originalById.get(option.id);
    if (!start) return [option];
    const own = wantedById.get(option.id);
    return own ? [{ ...option, ...findDifferences(start, own) }] : [];
  });
  const added = wanted.filter(({ id }) => !originalById.has(id));
  const merged = [...kept, ...added];

  const orderBefore = original.map(({ id }) => id).filter((id) => wantedById.has(id));
  const wantedOrder = wanted.map(({ id }) => id);
  if (isSameOrder(wantedOrder, [...orderBefore, ...added.map(({ id }) => id)])) return merged;
  const mergedById = new Map(merged.map((option) => [option.id, option]));
  return arrangeLike([...mergedById.keys()], wantedOrder).flatMap((id) => mergedById.get(id) ?? []);
}

/** Reads a value of the API, which can be of a type that this build does not know. */
export function readFieldValue(raw: unknown): CustomFieldValue {
  if (typeof raw === "string" || typeof raw === "boolean") return raw;
  if (!Array.isArray(raw)) return null;
  const ids = raw.filter((id) => typeof id === "string");
  return ids.length > 0 ? ids : null;
}

/** The IDs in a value, for a type that holds several. */
export function listValueIds(value: CustomFieldValue): string[] {
  return Array.isArray(value) ? value : [];
}

/** `value` without the options that the field no longer has. */
export function dropUnknownOptions(
  { type, config }: CustomField,
  value: CustomFieldValue,
): CustomFieldValue {
  if (!hasOptions(type)) return value;
  const isKnown = (id: string): boolean => config.options.some((option) => option.id === id);
  if (typeof value === "string") return isKnown(value) ? value : null;
  const ids = listValueIds(value).filter(isKnown);
  return ids.length > 0 ? ids : null;
}

export function sortByName(fields: readonly CustomField[]): CustomField[] {
  return fields.toSorted((one, other) => one.name.localeCompare(other.name));
}

/** The name of every currency by its ISO 4217 code, also of `selected` when this browser lacks it. */
export function nameCurrencies(locale: Locale, selected: string): Record<string, string> {
  const names = new Intl.DisplayNames(locale, { type: "currency" });
  const codes = new Set([...Intl.supportedValuesOf("currency"), selected]);
  codes.delete("");
  return Object.fromEntries([...codes].map((code) => [code, `${code} (${names.of(code)})`]));
}
