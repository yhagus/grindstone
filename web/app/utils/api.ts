import createClient from "openapi-fetch";
import type { Client } from "openapi-fetch";
import type { Ref } from "vue";

import type { components, paths } from "../generated/api";
import type { Locale } from "./locale";

export type ApiClient = Client<paths>;

type ErrorResponse = components["schemas"]["ErrorResponse"];

/** The status of a request that something refused for its size, with whatever answer. */
export const PAYLOAD_TOO_LARGE = 413;

/** The API's own codes, and one for an answer that came from something else, such as a proxy. */
export type ApiErrorCode = ErrorResponse["errorCode"] | "UNEXPECTED_RESPONSE";

/** The API refused the request. Branch on `errorCode`, never on `message`. */
export class ApiError extends Error {
  override readonly name = "ApiError";
  readonly status: number;
  readonly errorCode: ApiErrorCode;
  /** One entry per field that failed validation. Empty for every other error. */
  readonly details: NonNullable<ErrorResponse["details"]>;

  constructor(status: number, body: unknown) {
    const envelope = isErrorResponse(body) ? body : undefined;
    super(envelope?.message ?? `Unexpected response with status ${status}`);
    this.status = status;
    this.errorCode = envelope?.errorCode ?? "UNEXPECTED_RESPONSE";
    this.details = envelope?.details ?? [];
  }
}

/** Whether the API refused a request for the reason that `errorCode` names. */
export function isRefusal(error: unknown, errorCode: ApiErrorCode): error is ApiError {
  return error instanceof ApiError && error.errorCode === errorCode;
}

/**
 * Whether the API found nothing for this user at an address. It refuses an address that nothing can have
 * as invalid.
 */
export function isUnavailableAddress(error: unknown): boolean {
  return (
    isRefusal(error, "NOT_FOUND") ||
    isRefusal(error, "VALIDATION_FAILED") ||
    isRefusal(error, "BAD_REQUEST")
  );
}

/** Whether the user lost the right to something, or cannot see it any more. */
export function isAccessRefused(error: unknown): boolean {
  return isRefusal(error, "AUTH_FORBIDDEN") || isRefusal(error, "NOT_FOUND");
}

/** Reads the refusal in an answer, for middleware. The body stays readable for the caller. */
export async function readRefusal(response: Response): Promise<ApiError | undefined> {
  if (response.ok) return undefined;
  const body: unknown = await response
    .clone()
    .json()
    .catch(() => undefined);
  return new ApiError(response.status, body);
}

/**
 * Whether `failure` is a decision of the API about the request. A network failure, a server error, a
 * throttled request and the answer of something in between, such as a proxy, say nothing about it.
 */
export function isVerdict(failure: unknown): failure is ApiError {
  return (
    failure instanceof ApiError &&
    failure.errorCode !== "UNEXPECTED_RESPONSE" &&
    failure.status !== 429 &&
    failure.status < 500
  );
}

/**
 * Whether nothing handled the request: the API cannot now, for want of the storage or of patience, or it is too large
 * for the API or a proxy.
 */
export function isTurnedAway(error: unknown): boolean {
  if (error instanceof ApiError && error.status === PAYLOAD_TOO_LARGE) return true;
  return isRefusal(error, "SERVICE_UNAVAILABLE") || isRefusal(error, "RATE_LIMITED");
}

/**
 * The answer to a request about something that a page may show already. When the API gives no verdict,
 * that is still what `readKnown` returns, so that the open page stays.
 */
export async function keepWithoutVerdict<Answer>(
  request: Promise<Answer>,
  readKnown: () => Answer | undefined,
): Promise<Answer> {
  try {
    return await request;
  } catch (failure) {
    const known = isVerdict(failure) ? undefined : readKnown();
    if (known === undefined) throw failure;
    return known;
  }
}

/** The names of the fields the API rejected. Its messages vary, so pages supply their own. */
export function rejectedFields(error: unknown): string[] {
  return isRefusal(error, "VALIDATION_FAILED") ? error.details.map((detail) => detail.field) : [];
}

function isErrorResponse(body: unknown): body is ErrorResponse {
  return typeof body === "object" && body !== null && "errorCode" in body && "message" in body;
}

interface ApiClientOptions {
  baseUrl: string;
  /** The language of the interface. The API writes the emails that a request causes in it. */
  locale: Readonly<Ref<Locale>>;
  customFetch?: (request: Request) => Promise<Response>;
}

/**
 * Sends the refresh cookie and the language of the interface with every request. `customFetch` can
 * do the rest.
 */
export function createApiClient({ baseUrl, locale, customFetch }: ApiClientOptions): ApiClient {
  const client = createClient<paths>({ baseUrl, credentials: "include", fetch: customFetch });
  client.use({
    onRequest({ request }) {
      request.headers.set("Accept-Language", locale.value);
    },
  });
  return client;
}

type SuccessfulResult = { data: unknown; error?: never; response: Response };
type FailedResult = { data?: never; error: unknown; response: Response };

/**
 * Returns the body of a successful response, or `undefined` when it has none. Throws `ApiError` when
 * the API refuses the request, and the error from `fetch` when no answer arrives.
 */
export function unwrap<Result extends SuccessfulResult | FailedResult>(
  request: Promise<Result>,
): Promise<Extract<Result, SuccessfulResult>["data"]>;
export async function unwrap(request: Promise<SuccessfulResult | FailedResult>): Promise<unknown> {
  const result = await request;
  if ("error" in result) throw new ApiError(result.response.status, result.error);
  return result.data;
}
