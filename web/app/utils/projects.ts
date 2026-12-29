import type { components } from "../generated/api";
import { dropMissing, isSame } from "./storedValue";

export type Project = components["schemas"]["v1ProjectView"];
export type ProjectVisibility = Project["visibility"];

/** What the settings of a project edit. */
export type ProjectSettings = Pick<
  Project,
  | "name"
  | "identifier"
  | "description"
  | "icon"
  | "leadId"
  | "defaultAssigneeId"
  | "timeZone"
  | "visibility"
  | "workflowId"
  | "timeTracking"
> & { features: components["schemas"]["v1FeatureSetting"][] };

export function readProjectSettings(project: Project): ProjectSettings {
  const {
    name,
    identifier,
    description,
    icon,
    leadId,
    defaultAssigneeId,
    timeZone,
    visibility,
    workflowId,
    timeTracking,
  } = project;
  return {
    name,
    identifier,
    description,
    icon,
    leadId,
    defaultAssigneeId,
    timeZone,
    visibility,
    workflowId,
    timeTracking,
    features: project.features.map(({ key, enabled }) => ({ key, enabled })),
  };
}

/** The fields of `edited` that differ from `original`. */
export function findProjectEdits(
  original: ProjectSettings,
  edited: ProjectSettings,
): Partial<ProjectSettings> {
  function changed<Field extends keyof ProjectSettings>(
    field: Field,
  ): ProjectSettings[Field] | undefined {
    return isSame(original[field], edited[field]) ? undefined : edited[field];
  }

  return dropMissing<ProjectSettings>({
    name: changed("name"),
    identifier: changed("identifier"),
    description: changed("description"),
    icon: changed("icon"),
    leadId: changed("leadId"),
    defaultAssigneeId: changed("defaultAssigneeId"),
    timeZone: changed("timeZone"),
    visibility: changed("visibility"),
    workflowId: changed("workflowId"),
    timeTracking: changed("timeTracking"),
    features: changed("features"),
  });
}

const LONGEST_IDENTIFIER = 10;
const LETTERS_FROM_ONE_WORD = 3;

/**
 * An identifier for a project called `name`: the first letters of its words, such as VID for "VNT IT
 * Development", or the start of a single word, such as ATL for "Atlas". Empty when the name has too few
 * Latin letters for one.
 */
export function suggestIdentifier(name: string): string {
  const words = name
    .normalize("NFD")
    // The marks of accented letters.
    .replaceAll(/\p{M}/gu, "")
    .toUpperCase()
    .split(/[^A-Z0-9]+/)
    .filter(Boolean);
  const initials = words.map((word) => word.charAt(0)).join("");
  const letters = words.length > 1 ? initials : (words[0] ?? "").slice(0, LETTERS_FROM_ONE_WORD);
  // An identifier starts with a letter.
  const identifier = letters.replace(/^[0-9]+/, "").slice(0, LONGEST_IDENTIFIER);
  return identifier.length > 1 ? identifier : "";
}
