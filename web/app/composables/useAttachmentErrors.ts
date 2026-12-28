import { attachmentMessages } from "~/messages/attachments";

/** Explains why a file was not attached, in the current language. */
export function useAttachmentErrors(): { describeUploadFailure(error: unknown): string } {
  const messages = useMessages(attachmentMessages);
  const { describeApiError } = useApiErrorMessages();

  return {
    describeUploadFailure(error) {
      const { failed } = messages.value;
      if (error instanceof TransferError) return failed.interrupted;
      if (!(error instanceof ApiError)) return describeApiError(error);

      switch (error.errorCode) {
        case "ATTACHMENT_TYPE_NOT_ALLOWED":
          return failed.typeNotAllowed;
        case "ATTACHMENT_TOO_LARGE":
          return failed.tooLarge;
        case "ATTACHMENT_QUOTA_EXCEEDED":
          return failed.quotaExceeded;
        case "ATTACHMENT_LIMIT":
          return failed.limit;
        case "ATTACHMENT_NOT_UPLOADED":
          return failed.notUploaded;
        case "ATTACHMENT_MISMATCH":
          return failed.mismatch;
        // The cleanup removes a reservation some time after it expired.
        case "ATTACHMENT_EXPIRED":
        case "NOT_FOUND":
          return failed.expired;
        case "SERVICE_UNAVAILABLE":
          return failed.storageUnavailable;
        case "AUTH_FORBIDDEN":
          return failed.forbidden;
        default:
          return describeApiError(error);
      }
    },
  };
}
