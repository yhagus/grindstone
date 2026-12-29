import type { components } from "../generated/api";
import type { CatalogContent } from "./catalogs";

/** What new pages can start with, in one project or in the whole workspace. */
export type PageTemplate = components["schemas"]["v1PageTemplateView"];

/** What the form of a template edits. */
export type PageTemplateContent = CatalogContent & {
  description: string;
  /** The page whose text the template takes over when it is saved. Empty to leave the text as it is. */
  pageId: string;
};

/** How many templates a workspace can have for itself, and each of its projects. */
export const MOST_PAGE_TEMPLATES = 100;

export function readPageTemplate({ name, description }: PageTemplate): PageTemplateContent {
  return { name, description, pageId: "" };
}
