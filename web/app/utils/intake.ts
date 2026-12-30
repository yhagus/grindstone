import type { components } from "../generated/api";
import { rejectedFields } from "./api";
import {
  BLANK_CUSTOM_FIELD,
  dropUnknownOptions,
  hasOptions,
  isNumeric,
  readFieldValue,
  toFieldConfig,
} from "./customFields";
import type {
  CustomField,
  CustomFieldOption,
  CustomFieldType,
  CustomFieldValue,
} from "./customFields";
import { isDraftEntry, rebaseEntries, startDraftId } from "./draftEntries";
import { rebaseContent } from "./edits";
import { toProjectPath } from "./planning";
import type { AddressedProject } from "./planning";
import { isSame } from "./storedValue";

/** What a project asks of those who send it a request. */
export type IntakeForm = components["schemas"]["v1IntakeFormView"];
export type IntakeQuestion = components["schemas"]["v1IntakeQuestionView"];
export type IntakeAttachments = IntakeForm["attachments"];
/** A request as the lists have it. */
export type IntakeRequestSummary = components["schemas"]["v1IntakeRequestSummary"];
/** A request in full, as it was made. */
export type IntakeRequest = components["schemas"]["v1IntakeRequestView"];
export type IntakeRequestPage = components["schemas"]["v1ListIntakeRequestsResponse"];
export type IntakeAnswer = IntakeRequest["answers"][number];
export type NewIntakeRequest = components["schemas"]["IntakeRequestServiceCreateIntakeRequestBody"];
export type IntakeFormEdits = Omit<
  components["schemas"]["IntakeFormServiceUpdateIntakeFormBody"],
  "updatedAt"
>;
type NewIntakeQuestion = components["schemas"]["v1IntakeQuestion"];
type OwnQuestionType = NonNullable<NewIntakeQuestion["type"]>;

export const MOST_INTAKE_QUESTIONS = 50;

/** The types of a question that belongs to its form alone. */
export const OWN_QUESTION_TYPES = [
  "text",
  "long_text",
  "select",
  "number",
  "date",
] as const satisfies readonly OwnQuestionType[];

/** The API asks for none of these, because their choices would tell about people and work items. */
const UNASKABLE_TYPES: readonly CustomFieldType[] = ["user", "users", "work_items"];

export function isAskable({ type }: CustomField): boolean {
  return !UNASKABLE_TYPES.includes(type);
}

/** A question while somebody edits it. */
export interface QuestionDraft {
  /** One that the API does not know yet has an ID from `startDraftId()`. */
  id: string;
  /** The custom field whose type and configuration count. Absent for a question of the form alone. */
  fieldId?: string;
  type: CustomFieldType;
  label: string;
  help: string;
  isRequired: boolean;
  defaultValue: CustomFieldValue;
  options: CustomFieldOption[];
  /** Empty for as many decimals as the API allows. */
  decimals: string;
  /** Empty without a limit, like `max`. */
  min: string;
  max: string;
  currency: string;
}

/** What the API refused last in a form. */
export interface RefusedForm {
  content: IntakeFormContent;
  paths: readonly string[];
}

/** What users edit of a form. */
export type IntakeFormContent = {
  name: string;
  description: string;
  /** Empty while there is no list that the user can open. */
  listId: string;
  questions: readonly QuestionDraft[];
  attachments: IntakeAttachments;
};

export const BLANK_INTAKE_FORM: IntakeFormContent = {
  name: "",
  description: "",
  listId: "",
  questions: [],
  attachments: "none",
};

const BLANK_QUESTION: Omit<QuestionDraft, "id"> = {
  type: "text",
  label: "",
  help: "",
  isRequired: false,
  defaultValue: null,
  options: [],
  decimals: "",
  min: "",
  max: "",
  currency: "",
};

/** A new question of the form alone. */
export function startQuestion(): QuestionDraft {
  return { ...BLANK_QUESTION, id: startDraftId() };
}

/** A new question whose answer is for `field`. */
export function startFieldQuestion(field: CustomField): QuestionDraft {
  return {
    ...startQuestion(),
    ...readConfig(field),
    fieldId: field.id,
    type: field.type,
    label: field.name,
    help: field.description,
  };
}

type QuestionConfig = Pick<QuestionDraft, "options" | "decimals" | "min" | "max" | "currency">;

function readConfig({ config }: Pick<IntakeQuestion, "config">): QuestionConfig {
  const { options, decimals, min = "", max = "", currency = "" } = config;
  return {
    options,
    decimals: decimals === undefined ? "" : String(decimals),
    min,
    max,
    currency,
  };
}

function toQuestionDraft(question: IntakeQuestion): QuestionDraft {
  const { id, fieldId, type, label, help, isRequired, defaultValue } = question;
  return {
    ...readConfig(question),
    id,
    // Absent instead of `undefined`, so that it compares as the edited question does.
    ...(fieldId !== undefined && { fieldId }),
    type,
    label,
    help,
    isRequired,
    defaultValue: readFieldValue(defaultValue),
  };
}

export function readIntakeFormContent(form: IntakeForm): IntakeFormContent {
  const { name, description, destination, questions, attachments } = form;
  return {
    name,
    description,
    listId: destination?.id ?? "",
    questions: questions.map(toQuestionDraft),
    attachments,
  };
}

/** Puts the edit of a form on top of another state, question by question. */
export function rebaseIntakeForm(
  before: IntakeFormContent,
  edited: IntakeFormContent,
  stored: IntakeFormContent,
): IntakeFormContent {
  return {
    ...rebaseContent(before, edited, stored),
    questions: rebaseEntries(
      before.questions,
      edited.questions,
      stored.questions,
      ({ label }) => label,
    ),
  };
}

/** Whether somebody sets the options or the limits of the question in its form. */
export function hasOwnConfig({ fieldId, type }: QuestionDraft): boolean {
  return fieldId === undefined && (hasOptions(type) || isNumeric(type));
}

function toStoredQuestion(draft: QuestionDraft): NewIntakeQuestion {
  const { id, fieldId, label, help, isRequired, defaultValue } = draft;
  return {
    id: isDraftEntry(draft) ? undefined : id,
    ...(fieldId === undefined ? toOwnDefinition(draft) : { fieldId }),
    label: label.trim(),
    help: help.trim(),
    isRequired,
    defaultValue: dropUnknownOptions(toDraftField(draft), defaultValue),
  };
}

function toOwnDefinition(draft: QuestionDraft): Pick<NewIntakeQuestion, "type" | "config"> {
  return {
    type: OWN_QUESTION_TYPES.find((type) => type === draft.type),
    config: toFieldConfig({ ...BLANK_CUSTOM_FIELD, ...toConfigOf(draft), type: draft.type }),
  };
}

function toConfigOf({ options, decimals, min, max, currency }: QuestionDraft): QuestionConfig {
  return { options, decimals, min, max, currency };
}

/** What a changed form sends. The API replaces all questions at once. */
export function toIntakeFormEdits(edits: Partial<IntakeFormContent>): IntakeFormEdits {
  const { name, description, listId, questions, attachments } = edits;
  return {
    name: name?.trim(),
    description: description?.trim(),
    // The API takes no form without a list, and says so itself for a new one.
    listId: listId || undefined,
    questions: questions?.map(toStoredQuestion),
    attachments,
  };
}

/** A question as `<CustomFieldInput>` and `useFieldValueTexts()` take the field that they are about. */
export function toQuestionField(
  question: Pick<IntakeQuestion, "config" | "label" | "help"> & { type: CustomFieldType },
  id: string,
): CustomField {
  const { type, config, label, help } = question;
  const common = { id, key: `question-${id}`, createdAt: "", updatedAt: "" };
  return { ...common, name: label, description: help, type, config };
}

/** The same for a question that somebody edits, with the options that can be an answer already. */
export function toDraftField(draft: QuestionDraft): CustomField {
  const { id, options, decimals, min, max, currency } = draft;
  const config: CustomField["config"] = {
    options: options.filter((option) => !isDraftEntry(option)),
    ...(decimals !== "" && { decimals: Number(decimals) }),
    ...(min.trim() !== "" && { min: min.trim() }),
    ...(max.trim() !== "" && { max: max.trim() }),
    ...(currency !== "" && { currency }),
  };
  return toQuestionField({ ...draft, config }, id);
}

/**
 * What the API refused in `draft`, by the path below it. Nothing once the user edited the question.
 */
export function findQuestionPaths(
  refused: RefusedForm | undefined,
  draft: QuestionDraft,
): string[] {
  if (!refused) return [];
  const place = refused.content.questions.findIndex((sent) => isSame(sent, draft));
  if (place < 0) return [];
  return refused.paths.flatMap((path) => {
    const [, index, part] = /^questions\.(\d+)\.?(.*)$/.exec(path) ?? [];
    return Number(index) === place && part !== undefined ? [part] : [];
  });
}

/** Values by the ID of the question. */
export type IntakeAnswers = Readonly<Record<string, CustomFieldValue>>;

/** What the API refused last in the answers of a request. */
export interface RefusedAnswers {
  /** As they were sent. */
  answers: IntakeAnswers;
  questionIds: readonly string[];
}

export function readRefusedAnswers(error: unknown, answers: IntakeAnswers): RefusedAnswers {
  const questionIds = rejectedFields(error).flatMap(
    (path) => /^answers\.(.+)$/.exec(path)?.[1] ?? [],
  );
  return { answers, questionIds };
}

/**
 * The answer to each of `questions`: what the user entered, or the default until they do. An option that is
 * gone is no answer.
 */
export function completeAnswers(
  questions: readonly IntakeQuestion[],
  entered: IntakeAnswers,
): IntakeAnswers {
  return Object.fromEntries(
    questions.map((question) => {
      const { id, defaultValue } = question;
      const answer = entered[id];
      const value = answer === undefined ? readFieldValue(defaultValue) : answer;
      return [id, dropUnknownOptions(toQuestionField(question, id), value)];
    }),
  );
}

/**
 * Whether the user has something to do with the forms themselves. The right to publish them alone does not lead to any,
 * because it needs another one of the intake.
 */
export function mayOpenIntakeForms(permissions: readonly string[]): boolean {
  if (permissions.includes("intake.manage")) return true;
  const mayFindForms = permissions.includes("intake.view") || permissions.includes("intake.submit");
  return mayFindForms && permissions.includes("intake.publish");
}

/** The address of the intake of a project. */
export function toIntakePath(slug: string, project: AddressedProject): string {
  return `${toProjectPath(slug, project)}/intake`;
}

/** The address of a request whose project is known only by its ID. The page of the project shows a better one. */
export function toIntakeRequestPath(
  slug: string,
  { id, projectId }: Pick<IntakeRequest, "id" | "projectId">,
): string {
  return `${toIntakePath(slug, { id: projectId })}/requests/${id}`;
}
