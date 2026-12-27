interface PropertyOrder<Property> {
  /** The properties as the user arranged them. Those that they never moved come last. */
  arranged: ComputedRef<Property[]>;
  /** Whether the user moved any. */
  isArranged: ComputedRef<boolean>;
  /** Puts a property in the place of its neighbour, which is `step` places further on. */
  move(id: string, step: -1 | 1): void;
  reset(): void;
}

/**
 * The order in which the user likes to see the properties of every work item in the workspace. An ID is a
 * key that the API knows for a property. What the open work item does not have keeps its place.
 */
export function usePropertyOrder<Property extends { id: string }>(
  workspaceId: string,
  readProperties: () => readonly Property[],
): PropertyOrder<Property> {
  const { display, changeDisplay } = useWorkItemDisplay(workspaceId);
  const arranged = computed(() => {
    const byId = new Map(readProperties().map((property) => [property.id, property]));
    const ids = arrangeLike([...byId.keys()], display.value.propertyOrder);
    return ids.flatMap((id) => byId.get(id) ?? []);
  });

  return {
    arranged,
    isArranged: computed(() => display.value.propertyOrder.length > 0),
    move(id, step) {
      const visible = arranged.value.map((property) => property.id);
      changeDisplay({ propertyOrder: moveAmong(display.value.propertyOrder, visible, id, step) });
    },
    reset: () => changeDisplay({ propertyOrder: [] }),
  };
}
