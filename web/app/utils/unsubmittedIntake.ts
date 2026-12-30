import { createStoredValue, toRecord } from "./storedValue";
import type { StoredValue } from "./storedValue";

/**
 * An intake request that waits for its files. The API names it in no list, so this device keeps where it is,
 * and nothing of what it says.
 */
export interface UnsubmittedRequest {
  userId: string;
  workspaceId: string;
  projectId: string;
  requestId: string;
}

/** The cleanup of the API removes older ones, so there are never many. */
const MOST_REMEMBERED = 50;

function readRequest(raw: unknown): UnsubmittedRequest[] {
  const { userId, workspaceId, projectId, requestId } = toRecord(raw);
  const isComplete =
    typeof userId === "string" &&
    typeof workspaceId === "string" &&
    typeof projectId === "string" &&
    typeof requestId === "string";
  return isComplete ? [{ userId, workspaceId, projectId, requestId }] : [];
}

const requests: StoredValue<readonly UnsubmittedRequest[]> = createStoredValue(
  "unsubmitted-intake-requests",
  (stored) => (Array.isArray(stored) ? stored.flatMap(readRequest) : []),
);

export const unsubmittedRequests = requests.current;

export function rememberUnsubmittedRequest(request: UnsubmittedRequest): void {
  requests.update((latest) =>
    [request, ...latest.filter(({ requestId }) => requestId !== request.requestId)].slice(
      0,
      MOST_REMEMBERED,
    ),
  );
}

export function forgetUnsubmittedRequest(id: string): void {
  requests.update((latest) => latest.filter(({ requestId }) => requestId !== id));
}
