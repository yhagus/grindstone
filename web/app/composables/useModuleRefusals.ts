import { moduleMessages } from "~/messages/modules";

interface ModuleRefusals {
  /** Explains any refused request about modules that concerns no single field. */
  describeModuleRefusal(error: unknown): string;
}

/** Explains in the current language why the API refused something about modules. */
export function useModuleRefusals(): ModuleRefusals {
  const messages = useMessages(moduleMessages);
  const { describeApiError } = useApiErrorMessages();

  return {
    describeModuleRefusal(error) {
      const { refused } = messages.value;
      if (rejectedFields(error).includes("itemIds")) return refused.itemsUnavailable;
      if (isRefusal(error, "MODULE_CHANGED")) return refused.changedMeanwhile;
      if (isRefusal(error, "MODULE_ARCHIVED")) return refused.archived;
      return describeApiError(error);
    },
  };
}
