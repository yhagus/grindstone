/**
 * Options for a request about something published. It goes without the session and its cookie, so that a member gets
 * what everybody else gets, and a session that has ended is not in the way.
 */
export const WITHOUT_SESSION = {
  credentials: "omit",
  fetch: (request: Request) => fetch(request),
} as const;
