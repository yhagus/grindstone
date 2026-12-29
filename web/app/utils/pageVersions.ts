import type { components } from "../generated/api";
import { toNodePath } from "./workspaceTree";

/** A retained state of a page, without its content. */
export type PageVersion = components["schemas"]["v1PageVersionView"];
export type PageVersionContent = components["schemas"]["v1PageVersionContentView"];
export type PageVersionSettings = components["schemas"]["v1PageVersionSettings"];

/** The most characters that the API takes as the name of a version. */
export const LONGEST_VERSION_NAME = 200;

/** The states that a comparison is about. Without `to`, it is the page as it is now. */
export interface ComparedVersions {
  from: string;
  to?: string;
}

export function toVersionsPath(slug: string, pageId: string): string {
  return `${toNodePath(slug, "page", pageId)}/versions`;
}

/** The address of a comparison, below that of the versions. */
export function toComparisonPath(versionsPath: string, { from, to }: ComparedVersions): string {
  const query = new URLSearchParams(to === undefined ? { from } : { from, to });
  return `${versionsPath}/compare?${query}`;
}

/** Compares two versions from the earlier to the later one, whichever the user chose first. */
export function orderVersions(one: PageVersion, other: PageVersion): ComparedVersions {
  const isOneEarlier = Date.parse(one.createdAt) <= Date.parse(other.createdAt);
  return isOneEarlier ? { from: one.id, to: other.id } : { from: other.id, to: one.id };
}
