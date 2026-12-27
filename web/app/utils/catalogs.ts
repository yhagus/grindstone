/**
 * An entry of a catalog, which is what work items and workflows choose from, such as a priority or a
 * label. Its name confers nothing.
 */
export interface CatalogEntry {
  id: string;
  name: string;
  updatedAt: string;
}

/** What the form of an entry edits. `icon` and `description` are absent where entries have none. */
export type CatalogContent = {
  name: string;
  color: string;
  icon?: string;
  description?: string;
};
