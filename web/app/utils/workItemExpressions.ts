import type { components } from "../generated/api";
import { rejectedFields } from "./api";
import { parseJson, toRecord } from "./storedValue";
import { listOperators } from "./workItemQueryFields";
import type { QueryField, QueryKind } from "./workItemQueryFields";

/** Selects work items by nested conditions, as the API takes and stores it. */
export type WorkItemExpression = components["schemas"]["v1WorkItemExpression"];
export type WorkItemCondition = components["schemas"]["WorkItemExpressionCondition"];
export type ConditionOperator = WorkItemCondition["operator"];
/** What a field is compared with. It has exactly one of its members. */
export type ConditionOperand = components["schemas"]["WorkItemExpressionOperand"];
export type RelativeDate = components["schemas"]["WorkItemExpressionRelativeDate"];
export type WorkItemSort = components["schemas"]["QueryWorkItemsRequestSort"];

/** How many groups can be around a condition. */
export const MOST_NESTED_GROUPS = 5;
export const MOST_CONDITIONS = 100;
export const MOST_SORTS = 3;
/** How many units away a relative date can be. */
export const LARGEST_DATE_OFFSET = 10_000;

/** A condition while somebody edits it. Its ID stays the same through every edit. */
export interface FilterCondition {
  id: string;
  /** Empty until the user chooses one. */
  field: string;
  operator: ConditionOperator;
  operands: readonly ConditionOperand[];
}

/** Conditions and further groups of which all or any have to hold. */
export interface FilterGroup {
  id: string;
  match: "all" | "any";
  nodes: readonly FilterNode[];
}

export type FilterNode = FilterCondition | FilterGroup;

export function isFilterGroup(node: FilterNode): node is FilterGroup {
  return "nodes" in node;
}

let nodeCount = 0;

function createNodeId(): string {
  nodeCount += 1;
  return `node-${nodeCount}`;
}

/** A condition for which the user still has to choose the field. */
export function createCondition(): FilterCondition {
  return { id: createNodeId(), field: "", operator: "is_any_of", operands: [] };
}

export function createGroup(match: FilterGroup["match"], nodes: FilterNode[] = []): FilterGroup {
  return { id: createNodeId(), match, nodes };
}

/** What a comparison with a field of this kind starts with. */
const FIRST_OPERANDS: Record<QueryKind, readonly ConditionOperand[]> = {
  text: [{ text: "" }],
  number: [{ text: "" }],
  date: [{ relativeDate: { unit: "day", offset: 0 } }],
  moment: [{ relativeDate: { unit: "day", offset: 0 } }],
  flag: [{ boolean: true }],
  choice: [],
  person: [],
  work_item: [],
};

/** The condition about another field. Nothing of the former comparison stays, because it can mean something else there. */
export function changeField({ id }: FilterCondition, field: QueryField): FilterCondition {
  const [operator = "is_not_empty"] = listOperators(field);
  return { id, field: field.key, operator, operands: FIRST_OPERANDS[field.kind] };
}

/** The condition with another operator, and as many of its operands as that one needs. */
export function changeOperator(
  condition: FilterCondition,
  operator: ConditionOperator,
  kind: QueryKind,
): FilterCondition {
  const first = FIRST_OPERANDS[kind];
  const kept = condition.operands.length > 0 ? condition.operands : first;
  if (operator === "is_empty" || operator === "is_not_empty") {
    return { ...condition, operator, operands: [] };
  }
  if (operator === "between")
    return { ...condition, operator, operands: [...kept, ...first].slice(0, 2) };
  const isList = operator === "is_any_of" || operator === "is_none_of";
  return { ...condition, operator, operands: isList ? kept : kept.slice(0, 1) };
}

/**
 * The operands to edit. A link can have more or fewer than its operator needs, which the API refuses. Then all
 * are empty, so that there is a control for each one that the user has to enter.
 */
export function listEditableOperands({
  operator,
  operands,
}: FilterCondition): readonly ConditionOperand[] {
  if (operator === "is_any_of" || operator === "is_none_of") return operands;
  const needed = operator === "between" ? 2 : 1;
  return operands.length === needed
    ? operands
    : Array.from({ length: needed }, () => ({ text: "" }));
}

export function countConditions(node: FilterNode): number {
  if (!isFilterGroup(node)) return 1;
  return node.nodes.reduce((count, child) => count + countConditions(child), 0);
}

export function findFilterNode(root: FilterNode, id: string): FilterNode | undefined {
  if (root.id === id) return root;
  if (!isFilterGroup(root)) return undefined;
  for (const node of root.nodes) {
    const found = findFilterNode(node, id);
    if (found) return found;
  }
  return undefined;
}

/** The expression to edit. It is always a group, so that something can be added beside a single condition. */
export function startFilter(expression: WorkItemExpression | undefined): FilterGroup {
  const root = expression && toFilterNode(expression);
  if (!root) return createGroup("all");
  return isFilterGroup(root) ? root : createGroup("all", [root]);
}

function toFilterNode({ all, any, condition }: WorkItemExpression): FilterNode {
  if (condition) return { id: createNodeId(), ...condition, operands: condition.operands ?? [] };
  return createGroup(any ? "any" : "all", (any ?? all ?? []).map(toFilterNode));
}

/** The filter for the API, or `undefined` without any condition. */
export function toExpression(root: FilterGroup): WorkItemExpression | undefined {
  return root.nodes.length > 0 ? toExpressionNode(root) : undefined;
}

function toExpressionNode(node: FilterNode): WorkItemExpression {
  if (isFilterGroup(node)) return { [node.match]: node.nodes.map(toExpressionNode) };
  const { field, operator, operands } = node;
  return { condition: { field, operator, operands: [...operands] } };
}

/** What is wrong with a condition or a group. Without a part, it is the group itself. */
export interface FilterProblem {
  nodeId: string;
  part?: "field" | "operator" | "operands";
}

/** The parts of a query that the API refused, by their paths. */
export interface QueryProblems {
  /** Paths within the expression, such as `all.0.any.1.condition.field`. Empty for the whole one. */
  filter: readonly string[];
  /** The positions of the refused fields in the order. */
  sorts: readonly number[];
  groupBy: boolean;
}

/** Which parts of a query are to blame for a refusal, or `undefined` when it has another reason. */
export function readQueryProblems(error: unknown): QueryProblems | undefined {
  const paths = rejectedFields(error).map((path) => path.split("."));
  const filter = paths.filter(([part]) => part === "filter").map((path) => path.slice(1).join("."));
  const sorts = paths.filter(([part]) => part === "sorts").map(([, index]) => Number(index));
  const groupBy = paths.some(([part]) => part === "groupBy");
  return groupBy || filter.length + sorts.length > 0 ? { filter, sorts, groupBy } : undefined;
}

/**
 * The expression that also asks for `condition`, which the page decides and nobody can edit. `readProblemsBeside()`
 * knows where each part of it is.
 */
export function addFixedCondition(
  condition: WorkItemCondition,
  expression: WorkItemExpression | undefined,
): WorkItemExpression {
  return { all: [{ condition }, ...(expression ? [expression] : [])] };
}

/** The problems of the expression that `addFixedCondition()` got, by the paths within that. */
export function readProblemsBeside(problems: QueryProblems): QueryProblems {
  return { ...problems, filter: problems.filter.map((path) => path.replace(/^all\.1\.?/, "")) };
}

/** Whether the API refused the condition of the page, as for a user who may view its field nowhere. */
export function isFixedConditionRefused(error: unknown): boolean {
  return Boolean(readQueryProblems(error)?.filter.some((path) => path.startsWith("all.0.")));
}

/** Finds the node that a path leads to in the filter that `startFilter()` made of the refused expression. */
export function locateProblem(root: FilterGroup, path: string): FilterProblem {
  // The empty path stands for the whole filter.
  if (path === "") return { nodeId: root.id };
  const steps = path.split(".");
  let node: FilterNode = root;
  for (const [index, step] of steps.entries()) {
    if (step === "condition") {
      const part = steps[index + 1];
      // `startFilter()` put a group around a single condition.
      const { id: nodeId } = isFilterGroup(node) ? (node.nodes[0] ?? node) : node;
      return { nodeId, part: part === "field" || part === "operator" ? part : "operands" };
    }
    const child: FilterNode | undefined = isFilterGroup(node)
      ? node.nodes[Number(step)]
      : undefined;
    if (child) node = child;
  }
  return { nodeId: node.id };
}

/** The filter as the address holds it. */
export function writeExpression(expression: WorkItemExpression | undefined): string | undefined {
  return expression && JSON.stringify(expression);
}

/**
 * Reads what `writeExpression()` wrote. `undefined` for anything else, such as a link that was cut off. A field
 * that nobody knows is no reason for that, because the user can repair its condition.
 */
export function readExpression(text: string): WorkItemExpression | undefined {
  return readExpressionNode(parseJson(text));
}

function readExpressionNode(raw: unknown): WorkItemExpression | undefined {
  const { all, any, condition } = toRecord(raw);
  if (condition !== undefined) {
    const read = readCondition(condition);
    return read && { condition: read };
  }
  const nodes = readEvery(any ?? all, readExpressionNode);
  return nodes && (any === undefined ? { all: nodes } : { any: nodes });
}

function readCondition(raw: unknown): WorkItemCondition | undefined {
  const { field, operator, operands = [] } = toRecord(raw);
  const read = readEvery(operands, readOperand);
  if (typeof field !== "string" || !isOperator(operator) || !read) return undefined;
  return { field, operator, operands: read };
}

function readOperand(raw: unknown): ConditionOperand | undefined {
  const { text, boolean, me, relativeDate } = toRecord(raw);
  if (typeof text === "string") return { text };
  if (typeof boolean === "boolean") return { boolean };
  if (me === true) return { me };
  const { unit, offset = 0 } = toRecord(relativeDate);
  const isPeriod = unit === "day" || unit === "week" || unit === "month";
  return isPeriod && Number.isInteger(offset)
    ? { relativeDate: { unit, offset: Number(offset) } }
    : undefined;
}

/** Every entry of a list, or `undefined` when one of them cannot be read. */
function readEvery<Entry>(
  raw: unknown,
  read: (entry: unknown) => Entry | undefined,
): Entry[] | undefined {
  if (!Array.isArray(raw)) return undefined;
  const entries = raw.map(read).filter((entry) => entry !== undefined);
  return entries.length === raw.length ? entries : undefined;
}

const OPERATORS: Record<ConditionOperator, true> = {
  is_any_of: true,
  is_none_of: true,
  contains: true,
  does_not_contain: true,
  equals: true,
  does_not_equal: true,
  less_than: true,
  less_than_or_equal: true,
  greater_than: true,
  greater_than_or_equal: true,
  before: true,
  after: true,
  on_or_before: true,
  on_or_after: true,
  between: true,
  is_empty: true,
  is_not_empty: true,
};

function isOperator(raw: unknown): raw is ConditionOperator {
  return typeof raw === "string" && raw in OPERATORS;
}

/** The order as the address holds it, such as `priority,-due_date`, where the dash means descending. */
export function writeSorts(sorts: readonly WorkItemSort[]): string | undefined {
  return (
    sorts.map(({ field, descending }) => (descending ? `-${field}` : field)).join(",") || undefined
  );
}

export function readSorts(text: string): WorkItemSort[] {
  return text
    .split(",")
    .map((entry) => ({ field: entry.replace(/^-/, ""), descending: entry.startsWith("-") }))
    .filter(({ field }) => field !== "")
    .slice(0, MOST_SORTS);
}
