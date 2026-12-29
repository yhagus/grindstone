import type { components } from "~/generated/api";
import { automationMessages } from "~/messages/automations";

interface AutomationPlaces {
  /** The name of a place, or what it is when the user cannot open it, within a sentence. */
  namePlace(place: AutomationRulePlace): string;
  /** The names of the places that a rule leaves out, with the number of those that the user cannot open. */
  nameExclusions(rule: AutomationRule): string;
  /** The address of the rules of a place, or `undefined` for one that the user cannot open. */
  findRulesPath(place: AutomationRulePlace): string | undefined;
  /** Whether to offer changes of the rules there. The API checks every request itself. */
  canManage(place: AutomationRulePlace): boolean;
  isArchived(place: AutomationRulePlace): boolean;
}

/** Knows the places of the open workspace at which there can be automation rules. */
export function useAutomationPlaces(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
): AutomationPlaces {
  const messages = useMessages(automationMessages);
  const { can } = useWorkspacePermissions(workspace);
  const { tree } = useWorkspaceTree();
  const { namePlace: nameEntryPlace } = useTreeNames();

  function findEntry({ id }: AutomationRulePlace): TreeEntry | undefined {
    const entry = id ? tree.value?.find(id) : undefined;
    return entry?.isPathOnly ? undefined : entry;
  }

  function namePlace(place: AutomationRulePlace): string {
    if (place.kind === "workspace") return toValue(workspace).name;
    const entry = findEntry(place);
    if (tree.value && entry) return nameEntryPlace(tree.value, entry);
    return place.name ?? messages.value.closedPlace[place.kind];
  }

  return {
    namePlace,
    nameExclusions({ exclusions, hiddenExclusions }) {
      const names = exclusions.map(namePlace);
      if (hiddenExclusions > 0) names.push(messages.value.list.hiddenExclusions(hiddenExclusions));
      return names.join(", ");
    },
    findRulesPath(place) {
      const { slug } = toValue(workspace);
      if (place.kind === "workspace") return `/${slug}/automation`;
      const entry = findEntry(place);
      const path = entry && findEntryPath(slug, entry);
      return path && `${path}/automation`;
    },
    canManage(place) {
      if (place.kind === "workspace") return can("automation.manage");
      const entry = findEntry(place);
      return Boolean(tree.value && entry && isPermitted(tree.value, entry, "automation.manage"));
    },
    isArchived(place) {
      const entry = findEntry(place);
      return Boolean(tree.value && entry && findArchivedProject(tree.value, entry));
    },
  };
}
