import { statusCategoryMessages } from "~/messages/statusCategories";
import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemViewMessages } from "~/messages/workItemViews";
import type { CategoryEffect } from "~/utils/statusCategories";

/** What `<WorkItemGroupName>` shows of a group. */
type GroupLook = Pick<WorkItemGroup, "name" | "color" | "status">;

/** Writes what a public view holds in the language and the formats of the reader, without asking the API. */
export function usePublicViewTexts(): {
  nameColumn(column: PublicColumn): string;
  /** A value without choices. `undefined` when there is none. */
  describeValue(column: PublicColumn, value: PublicValue | undefined): string | undefined;
  /** The name and the look of a group by `column`. */
  describeGroup(column: PublicColumn, part: PublicViewPart): GroupLook;
} {
  const viewTexts = useMessages(workItemViewMessages);
  const filterTexts = useMessages(workItemFilterMessages);
  const statusTexts = useMessages(statusCategoryMessages);
  const { nameStandardField } = useWorkItemFieldNames();
  const { formatCalendarDate, formatDateTime } = useDates();

  function describeText({ kind, currency, isPercentage }: PublicColumn, text: string): string {
    if (kind === "date") return formatCalendarDate(text);
    if (kind === "moment") return formatDateTime(text);
    if (isEffect(text)) return statusTexts.value.effects[text];
    if (isPercentage) return `${text}%`;
    return currency ? `${text} ${currency}` : text;
  }
  const describeFlag = (flag: boolean): string => filterTexts.value[flag ? "yes" : "no"];

  /** The name of a value that no choice names. */
  function nameValue(column: PublicColumn, value: string | undefined): string {
    if (!value) return viewTexts.value.groupBy.noValue;
    return column.kind === "flag" ? describeFlag(value === "true") : describeText(column, value);
  }

  return {
    nameColumn: ({ key, name }) => name ?? nameStandardField(key),
    describeValue(column, value) {
      if (value?.flag !== undefined) return describeFlag(value.flag);
      return value?.text ? describeText(column, value.text) : undefined;
    },
    describeGroup(column, { value, choice }) {
      if (!choice) return { name: nameValue(column, value) };
      const { name, color, effect } = choice;
      return { name, color, status: effect && color ? { name, color, effect } : undefined };
    },
  };
}

function isEffect(text: string): text is CategoryEffect {
  return ["not_started", "in_progress", "completed", "cancelled"].includes(text);
}
