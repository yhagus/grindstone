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

/** The answers that have no place in the form of the list, so that somebody can put them into the description. */
export function listUnplacedAnswers(form: WorkItemForm, request: IntakeRequest): IntakeAnswer[] {
  return request.answers.filter((answer) => isAnswered(answer) && !findPlace(form, answer));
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
 * What the acceptance sends. It names every answered field, because the answer would count otherwise, and besides
 * these only what differs from the defaults of the list. `definedFields` are all of the workspace: an answer whose
 * field the list does not take has to be left out by its key.
 */
export function toAcceptanceValues(
  listId: string,
  form: WorkItemForm,
  request: IntakeRequest,
  definedFields: readonly CustomField[],
  { title, statusId, description, ...values }: NewWorkItem,
): IntakeAcceptanceValues {
  const answeredIds = request.answers.filter(isAnswered).flatMap(({ fieldId }) => fieldId ?? []);
  const customFields: Record<string, CustomFieldValue> = Object.fromEntries(
    definedFields.filter(({ id }) => answeredIds.includes(id)).map(({ key }) => [key, null]),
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
