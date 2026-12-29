import { pageContentMessages } from "~/messages/pageContent";
import { pageVersionMessages } from "~/messages/pageVersions";
import type { ChangeTexts } from "~/utils/pageChangeMarks";
import type { FormatChange, FormerSetting, PageChange } from "~/utils/pageComparison";
import { listFormerSettings, readFormatChange } from "~/utils/pageComparison";
import { CODE_LANGUAGES } from "~/utils/pageHighlighting";

/** Returns the text of `texts` for a name from the document, which can be one that nobody foresaw. */
function findText(texts: Readonly<Record<string, string>>, name: unknown): string | undefined {
  return typeof name === "string" && Object.hasOwn(texts, name) ? texts[name] : undefined;
}

/** Says in words what a change in a comparison is. */
export function usePageChangeTexts(): (change: PageChange) => ChangeTexts {
  const messages = useMessages(pageVersionMessages);
  const contentTexts = useMessages(pageContentMessages);

  function describeAttribute(name: string, value: unknown): string {
    const { settings } = messages.value.comparison;
    switch (name) {
      case "checked":
        return value === true ? settings.checked : settings.unchecked;
      case "open":
        return value === true ? settings.open : settings.closed;
      case "kind":
        return findText(contentTexts.value.callouts, value) ?? settings.other;
      case "language":
        return typeof value === "string" && value !== ""
          ? settings.language(findText(CODE_LANGUAGES, value) ?? value)
          : settings.noLanguage;
      case "align":
        return findText(settings.aligned, value) ?? settings.aligned.default;
      case "attachmentId":
        return settings.file;
      case "alt":
        return typeof value === "string" ? settings.described(value) : settings.notDescribed;
      case "width":
        return typeof value === "number" ? settings.width(value) : settings.fullWidth;
      default:
        return settings.other;
    }
  }

  function describeSetting(setting: FormerSetting): string {
    if (setting.kind === "attribute") return describeAttribute(setting.name, setting.value);
    const { heading, types, settings } = messages.value.comparison;
    if (setting.level !== undefined) return heading(setting.level);
    return findText(types, setting.type) ?? settings.other;
  }

  function describeFormat({ gained, lost, formerAddress }: FormatChange): string {
    const { formats } = messages.value.comparison;
    const nameAll = (names: string[]): string =>
      names.map((name) => findText(formats.names, name) ?? name).join(", ");
    const parts = [
      ...(gained.length > 0 ? [formats.gained(nameAll(gained))] : []),
      ...(lost.length > 0 ? [formats.lost(nameAll(lost))] : []),
      ...(formerAddress === undefined ? [] : [formats.address(formerAddress)]),
    ];
    return parts.length > 0 ? parts.join("; ") : formats.other;
  }

  return ({ change, isText, node, former }) => {
    const { changes, ends, formatChanged, before } = messages.value.comparison;
    if (isText) {
      return {
        label: change === "changed" ? formatChanged : changes[change],
        end: ends[change],
        note: former && describeFormat(readFormatChange(node, former)),
      };
    }
    const settings = former
      ? [...new Set(listFormerSettings(node, former).map(describeSetting))].join(", ")
      : "";
    return { label: changes[change], note: settings ? before(settings) : undefined };
  };
}
