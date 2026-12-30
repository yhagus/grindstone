import type { components } from "../generated/api";
import type { IntakeQuestion } from "./intake";

/** What everybody with its link sees of a published intake form. */
export type PublicIntakeForm = components["schemas"]["v1ReadPublicIntakeFormResponse"];
export type PublicFileLimits = NonNullable<PublicIntakeForm["fileLimits"]>;

/** A question of a public form as the inputs of members take it. */
export function toIntakeQuestion(question: PublicIntakeForm["questions"][number]): IntakeQuestion {
  const { options, currency, decimals, min, max, ...others } = question;
  return { ...others, isAsked: true, config: { options, currency, decimals, min, max } };
}

/**
 * Names the storage of the tab for the form behind `token`, so that the input for one form never gets into another one.
 * It is a hash (FNV-1a) of 32 bits, from which nobody gets the token back.
 */
export function namePublicDraft(token: string): string {
  let hash = 0x811c9dc5;
  for (const character of token) {
    hash = Math.imul(hash ^ (character.codePointAt(0) ?? 0), 0x01000193) >>> 0;
  }
  return `intake-draft:public:${hash.toString(16)}`;
}
