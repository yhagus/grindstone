/** The choice of other work items, wherever something refers to them. */
export const workItemPickerMessages = defineMessages({
  en: {
    search: "Search by title or key",
    searching: "Searching",
    noMatch: "No work items match.",
    /** `shown` of the `total` matches are on offer. */
    more: (shown: number, total: number) =>
      `The first ${shown} of ${total} matches. Type more to narrow them down.`,
    results: "Matches",
    chosen: "Chosen work items",
    choose: (item: string) => `Choose ${item}`,
    remove: "Remove",
    removeNamed: (item: string) => `Remove ${item}`,
    full: (most: number) => `You can choose at most ${most}. Remove one to choose another.`,
    loading: "Loading a work item",
    unnamed: "A work item that cannot be shown",
  },
  id: {
    search: "Cari menurut judul atau kunci",
    searching: "Mencari",
    noMatch: "Tidak ada item kerja yang cocok.",
    more: (shown: number, total: number) =>
      `${shown} pertama dari ${total} yang cocok. Ketik lebih banyak untuk mempersempitnya.`,
    results: "Yang cocok",
    chosen: "Item kerja yang dipilih",
    choose: (item: string) => `Pilih ${item}`,
    remove: "Hapus",
    removeNamed: (item: string) => `Hapus ${item}`,
    full: (most: number) =>
      `Anda dapat memilih paling banyak ${most}. Hapus satu untuk memilih yang lain.`,
    loading: "Memuat item kerja",
    unnamed: "Item kerja yang tidak dapat ditampilkan",
  },
});
