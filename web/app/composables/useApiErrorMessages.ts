import { apiErrorMessages } from "~/messages/apiErrors";

interface ApiErrorMessages {
  /** Explains a failure that any request can have. Handle the codes specific to a page before this. */
  describeApiError(error: unknown): string;
  /** Says that passwords do not work here, before or after a request. */
  localSignInDisabled: ComputedRef<string>;
  /** The message for an `email` field, or `undefined` when the API did not reject its format. */
  describeEmailRejection(error: unknown): string | undefined;
}

/** Explains failed requests in the current language. */
export function useApiErrorMessages(): ApiErrorMessages {
  const messages = useMessages(apiErrorMessages);

  return {
    describeApiError(error) {
      if (!(error instanceof ApiError)) return messages.value.unreachable;

      switch (error.errorCode) {
        case "RATE_LIMITED":
          return messages.value.rateLimited;
        case "AUTH_REGISTRATION_CLOSED":
          return messages.value.registrationClosed;
        case "AUTH_LOCAL_SIGN_IN_DISABLED":
          return messages.value.localSignInDisabled;
        case "AUTH_FORBIDDEN":
          return messages.value.forbidden;
        case "AUTH_IDENTITY_UNAVAILABLE":
          return messages.value.identityUnavailable;
        case "AUTH_IDENTITY_REQUIRED":
          return messages.value.identityRequired;
        case "USER_LAST_ADMINISTRATOR":
          return messages.value.lastAdministrator;
        case "WORKSPACE_OWNER_PROTECTED":
          return messages.value.workspaceOwnerProtected;
        case "DELEGATION_EXCEEDED":
          return messages.value.delegationExceeded;
        case "PROJECT_ARCHIVED":
          return messages.value.projectArchived;
        case "WORK_ITEM_ARCHIVED":
          return messages.value.workItemArchived;
        case "WORK_ITEM_HIDDEN_SUB_ITEMS":
          return messages.value.hiddenSubItems;
        case "PAGE_HIDDEN_SUB_PAGES":
          return messages.value.hiddenSubpages;
        case "PAGE_OWNER_EXCLUDED":
          return messages.value.pageOwnerExcluded;
        case "PUBLIC_SHARING_DISABLED":
          return messages.value.publicSharingDisabled;
        case "SAVED_VIEW_NOT_PUBLISHABLE":
          return messages.value.viewNotPublishable;
        case "NOT_FOUND":
          return messages.value.notFound;
        default:
          return messages.value.unexpected;
      }
    },
    localSignInDisabled: computed(() => messages.value.localSignInDisabled),
    describeEmailRejection(error) {
      return rejectedFields(error).includes("email") ? messages.value.invalidEmail : undefined;
    },
  };
}
