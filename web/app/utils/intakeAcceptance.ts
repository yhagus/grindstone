import { dropUnknownOptions, readFieldValue } from "./customFields";
import type { CustomField, CustomFieldValue } from "./customFields";
import { toFormField } from "./fieldActivations";
import type { IntakeAnswer, IntakeRequest } from "./intake";
import { escapeMarkdown } from "./richText";
import { isSame } from "./storedValue";
import type { IntakeAcceptanceValues } from "./triage";
import { canSetInForm, toCustomFieldPath } from "./workItems";
import type { NewWorkItem, WorkItemForm } from "./workItems";

/** An answer whose field the form of the list has, with the value as it can be there. */
interface FittingAnswer {
  field: CustomField;
  value: CustomFieldValue;
}

/** Finds the place for `answer` in the form of a list, if the user can fill it in there. */
function findPlace(form: WorkItemForm, answer: IntakeAnswer): FittingAnswer | undefined {
  const place = form.fields.map(toFormField).find(({ field }) => field.id === answer.fieldId);
  if (!place || !canSetInForm(form, toCustomFieldPath(place.field.key))) return undefined;
  const { field } = place;
  const answered = readFieldValue(answer.value);
  const value = dropUnknownOptions(field, answered);
  // The request keeps an option that the field no longer has.
  return field.type === answer.type && isSame(value, answered) ? { field, value } : undefined;
}

function isAnswered({ value }: IntakeAnswer): boolean {
  return readFieldValue(value) !== null;
}

/** Why an answer stays in the request alone: its field is closed to the user, or the description is. */
export type KeptReason = "notViewable" | "notEditable" | "noDescription";

/** An answer without a place among the custom fields of the form. */
export interface UnplacedAnswer {
  answer: IntakeAnswer;
  /**
   * The key of its custom field, when the user cannot fill that in here. The API refuses the acceptance until this
   * leaves the answer out.
   */
  fieldKey: string | undefined;
  /** Absent for an answer that somebody can put into the description. */
  keptReason: KeptReason | undefined;
}

/**
 * The answers that have no place in the form of the list. `definedFields` are all of the workspace. More people can read
 * a description than a field, so an answer whose field is closed to the user never goes there.
 */
export function listUnplacedAnswers(
  form: WorkItemForm,
  request: IntakeRequest,
  definedFields: readonly CustomField[],
): UnplacedAnswer[] {
  return request.answers
    .filter((answer) => isAnswered(answer) && !findPlace(form, answer))
    .map((answer) => {
      const key = definedFields.find(({ id }) => id === answer.fieldId)?.key;
      const isClosed = key !== undefined && !canSetInForm(form, toCustomFieldPath(key));
      return {
        answer,
        fieldKey: isClosed ? key : undefined,
        keptReason:
          findClosedField(form, answer) ??
          (canSetInForm(form, "description") ? undefined : "noDescription"),
      };
    });
}

/** What the user may not do with the custom field of `answer`. `undefined` when the list only goes without it. */
function findClosedField(
  form: WorkItemForm,
  { fieldId, canViewField, canEditField }: IntakeAnswer,
): KeptReason | undefined {
  const shown = form.fields.find(({ field }) => field.id === fieldId)?.field;
  if (shown) return canSetInForm(form, toCustomFieldPath(shown.key)) ? undefined : "notEditable";
  // The form names neither what the list goes without nor what the user may not view, unlike the request.
  if (canViewField === false) return "notViewable";
  return canEditField === false ? "notEditable" : undefined;
}

/** What the form for the work item starts with, besides the defaults of the list. */
export function readAcceptance(
  form: WorkItemForm,
  request: IntakeRequest,
  description: string,
): Partial<NewWorkItem> {
  const values: Partial<NewWorkItem> = { title: request.title, description };
  for (const answer of request.answers.filter(isAnswered)) {
    const place = findPlace(form, answer);
    if (place) values[toCustomFieldPath(place.field.key)] = place.value;
  }
  return values;
}

/** Writes `text` so that Markdown shows the same words and lines. */
function toPlainMarkdown(text: string): string {
  const paragraphs = text.trim().split(/\n\s*\n/);
  return paragraphs.map((lines) => lines.split("\n").map(toPlainLine).join("\\\n")).join("\n\n");
}

/** At the start of a line, some characters would begin a heading or a list. */
function toPlainLine(line: string): string {
  return escapeMarkdown(line.trim())
    .replace(/^[#+=-]/, "\\$&")
    .replace(/^(\d+)([.)])/, "$1\\$2");
}

/** A description of `answers`, each below its question. */
export function describeAnswers(answers: readonly { label: string; text: string }[]): string {
  return answers
    .map(({ label, text }) => `**${escapeMarkdown(label.trim())}**\n\n${toPlainMarkdown(text)}`)
    .join("\n\n");
}

/**
 * What the acceptance sends. It names every answered field of the form, because the answer would count otherwise, and
 * besides these only what differs from the defaults of the list. `leftOutKeys` are of the custom fields whose answers do
 * not become a value, because they are in the description or the user left them out.
 */
export function toAcceptanceValues(
  listId: string,
  form: WorkItemForm,
  request: IntakeRequest,
  leftOutKeys: readonly string[],
  { title, statusId, description, ...values }: NewWorkItem,
): IntakeAcceptanceValues {
  const answeredIds = request.answers.filter(isAnswered).flatMap(({ fieldId }) => fieldId ?? []);
  const customFields: Record<string, CustomFieldValue> = Object.fromEntries(
    leftOutKeys.map((key) => [key, null]),
  );
  for (const { field, defaultValue } of form.fields.map(toFormField)) {
    const path = toCustomFieldPath(field.key);
    if (!canSetInForm(form, path)) continue;
    const value = values[path] ?? null;
    const isNamed = answeredIds.includes(field.id) || !isSame(value, defaultValue);
    if (isNamed) customFields[field.key] = value;
  }
  return {
    title: title.trim(),
    listId,
    statusId: statusId || undefined,
    description: description && canSetInForm(form, "description") ? description : undefined,
    customFields,
  };
}
