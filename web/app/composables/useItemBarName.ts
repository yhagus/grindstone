/** Returns a function that says everything about the bar of a work item: its key, title, status and dates. */
export function useItemBarName(): (item: WorkItem) => string {
  const { describeProperty } = useWorkItemContext();
  const describeDates = useItemDateTexts();

  return (item) =>
    [nameWorkItem(item), describeProperty(item, "status"), describeDates(item)]
      .filter(Boolean)
      .join(", ");
}
