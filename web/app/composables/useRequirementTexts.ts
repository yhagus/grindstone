import { transitionRequirementMessages } from "~/messages/transitionRequirements";

interface RequirementTexts {
  /** What a work item needs, such as "A value in Priority". A hidden field stays unnamed. */
  describeRequirement(requirement: DescribedRequirement): string;
  /** The name of a standard field, or the key itself when this build does not know it. */
  nameField(key: string): string;
  /** The name that the workspace gave to what a work item reads in a relationship. */
  nameRelationship(key: string): string;
}

/**
 * Puts requirements of transitions into words, in the current language. Use it wherever one is shown, also
 * for a refused change of a real work item.
 */
export function useRequirementTexts(workspaceId: string): RequirementTexts {
  const messages = useMessages(transitionRequirementMessages);

  const nameField = (key: string): string => describe(messages.value.fields, key);
  const { entries: relationshipKinds } = useRelationshipKinds(workspaceId);
  const relationshipNames = computed(
    () => new Map(listReadings(relationshipKinds.value ?? []).map(({ key, name }) => [key, name])),
  );

  return {
    nameField,
    nameRelationship: (key) =>
      relationshipNames.value.get(key) ?? messages.value.unnamedRelationship,
    describeRequirement({ kind, key = "", name = key, isHidden }) {
      const { needs } = messages.value;
      if (isHidden) return needs.hidden;
      switch (kind) {
        case "field":
          return needs.field(nameField(key));
        case "custom_field":
          return needs.customField(name);
        case "relationship": {
          const relationship = relationshipNames.value.get(key);
          return relationship ? needs.relationship(relationship) : needs.unnamedRelationship;
        }
        case "review_link":
          return needs.reviewLink;
        case "children_finished":
          return needs.childrenFinished;
      }
    },
  };
}

/** The API can be newer than this build. What it added then keeps its own name. */
function describe(texts: Record<string, string | undefined>, key: string): string {
  return texts[key] ?? key;
}
