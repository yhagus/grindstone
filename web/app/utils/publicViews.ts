import type { components } from "../generated/api";
import { readDefaultGroup } from "./savedViews";
import type { SavedView } from "./savedViews";
import type { WorkItemCondition, WorkItemExpression } from "./workItemExpressions";
import { listStandardProperties } from "./workItemProperties";
import type { QueryField } from "./workItemQueryFields";

/** A published view, as readers without an account get it. */
export type PublicView = components["schemas"]["v1ReadPublicViewResponse"];
export type PublicColumn = PublicView["columns"][number];
export type PublicItem = PublicView["items"][number];
export type PublicValue = PublicItem["values"][string];

/**
 * The fields that a view shows to its members: those that readers without an account see too, as the API says, and those
 * that stay out.
 */
export function splitPublicColumns<Field extends QueryField>(
  { layout, definition, listId, publicColumns }: SavedView,
  fields: readonly Field[],
): { shown: Field[]; withheld: Field[] } {
  const groupBy = definition.groupBy ?? "";
  const memberKeys = [
    ...(definition.properties ?? listStandardProperties(layout, groupBy, listId !== "")),
    groupBy || readDefaultGroup(layout),
  ];
  const find = (keys: readonly string[]): Field[] =>
    [...new Set(keys)].flatMap((key) => fields.find((field) => field.key === key) ?? []);
  return {
    shown: find(publicColumns),
    withheld: find(memberKeys.filter((key) => !publicColumns.includes(key))),
  };
}

/** The part of a view that keeps it from being public. */
export type PublicationProblem<Field extends QueryField> =
  | { part: "visibility" | "place" | "archived" | "other" }
  | {
      part: "filter" | "sorts" | "groupBy";
      /** `undefined` when the field is gone. */
      field: Field | undefined;
      /** Only what the filter compares the field with is wrong, such as an option that is gone. */
      isValue: boolean;
    };

/** Reads one of the `publicationProblems` of a view, such as `definition.sorts.0.field`. */
export function readPublicationProblem<Field extends QueryField>(
  { definition }: SavedView,
  position: string,
  fields: readonly Field[],
): PublicationProblem<Field> {
  const find = (key?: string): Field | undefined => fields.find((field) => field.key === key);
  const [start, part, ...path] = position.split(".");
  if (start === "visibility" || start === "place") return { part: start };
  switch (part) {
    case "archived":
      return { part };
    case "groupBy":
      return { part, field: find(definition.groupBy), isValue: false };
    case "sorts":
      return { part, field: find(definition.sorts?.[Number(path[0])]?.field), isValue: false };
    case "filter": {
      const condition = definition.filter && findCondition(definition.filter, path);
      if (!condition) return { part: "other" };
      return { part, field: find(condition.field), isValue: path.at(-1) !== "field" };
    }
    default:
      return { part: "other" };
  }
}

/** The condition that a path such as `all.0.any.1.condition.field` leads to. */
function findCondition(
  expression: WorkItemExpression,
  [step, index, ...rest]: readonly string[],
): WorkItemCondition | undefined {
  if (step === "condition") return expression.condition;
  const nodes = step === "any" ? expression.any : expression.all;
  const node = nodes?.[Number(index)];
  return node && findCondition(node, rest);
}
