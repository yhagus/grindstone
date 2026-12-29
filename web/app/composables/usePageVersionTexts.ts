import { pageVersionMessages } from "~/messages/pageVersions";

interface PageVersionTexts {
  /** Its name, or when it was made. */
  nameVersion(version: Pick<PageVersion, "name" | "createdAt">): string;
  /** Until when it stays. */
  describeEnd(version: PageVersion): string;
  /** Explains a refusal that is about versions. `undefined` for any other. */
  explainRefusal(error: unknown): string | undefined;
}

export function usePageVersionTexts(): PageVersionTexts {
  const messages = useMessages(pageVersionMessages);
  const { formatDate, formatDateTime } = useDates();

  return {
    nameVersion: ({ name, createdAt }) => name ?? messages.value.unnamed(formatDateTime(createdAt)),
    describeEnd({ name, expiresAt }) {
      const { expires, expiresSoon, keptByName, keptAsLatest } = messages.value;
      if (expiresAt === undefined) return name === undefined ? keptAsLatest : keptByName;
      return Date.parse(expiresAt) > Date.now() ? expires(formatDate(expiresAt)) : expiresSoon;
    },
    explainRefusal(error) {
      const { naming, restore, gone } = messages.value;
      if (rejectedFields(error).includes("name")) return naming.invalid(LONGEST_VERSION_NAME);
      if (isRefusal(error, "PAGE_VERSION_NAMED")) return naming.alreadyNamed;
      if (isRefusal(error, "PAGE_VERSION_UNUSABLE")) return restore.unusable;
      if (isRefusal(error, "PAGE_CHANGED")) return restore.changed;
      return isRefusal(error, "NOT_FOUND") ? `${gone.title}. ${gone.detail}` : undefined;
    },
  };
}
