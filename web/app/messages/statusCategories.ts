import type { CategoryEffect } from "~/utils/statusCategories";

import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

/** How reports count each category. The names of the categories say nothing about it. */
const effects = defineMessages<Record<CategoryEffect, string>>({
  en: {
    not_started: "Not started",
    in_progress: "In progress",
    completed: "Completed",
    cancelled: "Cancelled",
  },
  id: {
    not_started: "Belum dimulai",
    in_progress: "Sedang berjalan",
    completed: "Selesai",
    cancelled: "Dibatalkan",
  },
});

/** The setting of a category that causes each effect. */
const flags = defineMessages<Record<CategoryEffect, string>>({
  en: {
    not_started: "No flag",
    in_progress: "Flag: Started",
    completed: "Flag: Completed",
    cancelled: "Flag: Cancelled",
  },
  id: {
    not_started: "Tanpa penanda",
    in_progress: "Penanda: Dimulai",
    completed: "Penanda: Selesai",
    cancelled: "Penanda: Dibatalkan",
  },
});

const texts = {
  en: describeCatalogInEnglish("category", "categories", "workspace"),
  id: describeCatalogInIndonesian("kategori", "workspace"),
};

/** The status categories of a workspace. */
export const statusCategoryMessages = defineMessages({
  en: {
    ...texts.en,
    title: "Status categories",
    detail: (workspace: string) =>
      `Categories group the statuses of the workflows in ${workspace} and decide how reports count the work in them.`,
    effects: effects.en,
    flags: flags.en,
    countsAs: (effect: string) => `Counts as: ${effect}`,
    list: {
      ...texts.en.list,
      title: "All categories",
      empty: "This workspace has no status categories.",
    },
    fields: {
      ...texts.en.fields,
      effect: "Counts in reports as",
      effectHint: "Only this choice decides how the work counts, whatever the name says.",
      effectInvalid:
        "Nothing was saved. A category can count in only one way. Choose one, then save again.",
    },
    remove: {
      ...texts.en.remove,
      /** For the refusal STATUS_CATEGORY_IN_USE. */
      inUse: "This category is in use. Give the statuses in it another category first.",
    },
  },
  id: {
    ...texts.id,
    title: "Kategori status",
    detail: (workspace: string) =>
      `Kategori mengelompokkan status alur kerja di ${workspace} dan menentukan bagaimana laporan menghitung pekerjaan di dalamnya.`,
    effects: effects.id,
    flags: flags.id,
    countsAs: (effect: string) => `Dihitung sebagai: ${effect}`,
    list: {
      ...texts.id.list,
      title: "Semua kategori",
      empty: "Ruang kerja ini tidak memiliki kategori status.",
    },
    fields: {
      ...texts.id.fields,
      effect: "Dihitung dalam laporan sebagai",
      effectHint: "Hanya pilihan ini yang menentukan cara pekerjaan dihitung, apa pun namanya.",
      effectInvalid:
        "Tidak ada yang disimpan. Sebuah kategori hanya dapat dihitung dengan satu cara. Pilih satu, lalu simpan lagi.",
    },
    remove: {
      ...texts.id.remove,
      inUse: "Kategori ini sedang dipakai. Beri dahulu status di dalamnya kategori lain.",
    },
  },
});
