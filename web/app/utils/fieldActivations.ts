import type { components } from "../generated/api";
import { readFieldValue } from "./customFields";
import type { CustomField, CustomFieldValue } from "./customFields";

/** What counts for the custom fields of a project or list, as far as the user may know. */
export type FieldConfiguration = components["schemas"]["v1FieldConfiguration"];
export type ConfiguredField = components["schemas"]["FieldConfigurationField"];
export type StoredActivation = components["schemas"]["v1FieldActivation"];

/** A project or list that has custom fields. */
export interface FieldPlace {
  kind: "project" | "list";
  id: string;
}

/**
 * What a place decides about a field: to have it, to go without it, or nothing. A list then follows its
 * project, and a project goes without the field.
 */
export type FieldDecision = "inherited" | "on" | "off";

/** The decision of a place about one field. The rest counts only while that is `on`. */
export type FieldActivation = {
  decision: FieldDecision;
  isRequired: boolean;
  defaultValue: CustomFieldValue;
};

/** A field as the form for a work item shows it. */
export interface FormField {
  field: CustomField;
  isRequired: boolean;
  defaultValue: CustomFieldValue;
}

export const UNDECIDED_FIELD: FieldActivation = {
  decision: "inherited",
  isRequired: false,
  defaultValue: null,
};

/** What a place itself decides, from what counts there for a field. */
export function readActivation(
  kind: FieldPlace["kind"],
  configured: ConfiguredField | undefined,
): FieldActivation {
  if (!configured || configured.source !== kind) return UNDECIDED_FIELD;
  if (!configured.isEnabled) {
    return kind === "list" ? { ...UNDECIDED_FIELD, decision: "off" } : UNDECIDED_FIELD;
  }
  const { isRequired, defaultValue } = toFormField(configured);
  return { decision: "on", isRequired, defaultValue };
}

export function toFormField({ field, isRequired, defaultValue }: ConfiguredField): FormField {
  return { field, isRequired, defaultValue: readFieldValue(defaultValue) };
}

/** The fields that a new work item gets, in their order. */
export function listFormFields({ fields }: FieldConfiguration): FormField[] {
  return fields.filter(({ isEnabled }) => isEnabled).map(toFormField);
}
