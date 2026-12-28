import type { components } from "../generated/api";

/** A meaning that a link between two work items can have. Its names confer nothing. */
export type RelationshipKind = components["schemas"]["v1RelationshipKindView"];
export type RelationshipKindContent = Pick<
  RelationshipKind,
  "name" | "inverseName" | "isDirectional"
>;

/** The links of a work item as it reads them. Of those with hidden work items, it has only the number. */
export type ItemRelationships = components["schemas"]["v1Relationships"];
/** A link with the work item at its other end. */
export type Relationship = components["schemas"]["v1RelationshipView"];
export type NewRelationship = components["schemas"]["RelationshipServiceCreateRelationshipBody"];

/** What a work item at one end of a relationship reads. A kind that is not directional has only one. */
export interface RelationshipReading extends Pick<NewRelationship, "kindId" | "direction"> {
  /** Names the reading in requirements of transitions, whatever people call it. */
  key: string;
  name: string;
}

/** How many kinds of relationships a workspace can have. */
export const MOST_RELATIONSHIP_KINDS = 50;

export function listReadings(kinds: readonly RelationshipKind[]): RelationshipReading[] {
  return kinds.flatMap(({ id, name, inverseName, isDirectional, outwardKey, inwardKey }) => {
    const outward: RelationshipReading = {
      kindId: id,
      direction: "outward",
      key: outwardKey,
      name,
    };
    if (!isDirectional) return [outward];
    return [outward, { kindId: id, direction: "inward", key: inwardKey, name: inverseName }];
  });
}

/** Whether the work item has a relationship that it reads as `key`, also with a hidden work item. */
export function hasRelationship(
  relationships: ItemRelationships | undefined,
  key: string | undefined,
): boolean {
  return Boolean(relationships?.groups.some((group) => group.key === key));
}
