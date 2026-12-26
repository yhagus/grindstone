import type { components } from "../generated/api";

/** The identity that a dashboard belongs to. Each dashboard acts under its own. */
export type DashboardIdentity = components["schemas"]["UserViewIdentity"]["identityType"];

/** What a session acts under. It has no access to either dashboard until its user chooses one. */
export type SessionIdentity = DashboardIdentity | "not-chosen";

/** Where the user of a session starts, by the identity it acts under. */
export const HOME_PATHS: Record<SessionIdentity, string> = {
  staff: "/",
  administrator: "/admin",
  "not-chosen": "/choose",
};

/** The API leaves the active identity of a session empty before a choice. */
export function toSessionIdentity(activeIdentity: "" | DashboardIdentity): SessionIdentity {
  return activeIdentity || "not-chosen";
}

export function isSessionIdentity(value: unknown): value is SessionIdentity {
  return typeof value === "string" && Object.hasOwn(HOME_PATHS, value);
}
