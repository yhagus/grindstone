/** What the property of a work item says about its plans, such as its cycles, whatever kind they are. */
export const workItemPlanMessages = defineMessages({
  en: {
    none: "None",
    remove: "Remove",
    removed: (name: string) => `Removed from ${name}.`,
    close: "Close form",
    submit: "Add",
    submitting: "Adding",
    added: (name: string) => `Added to ${name}.`,
  },
  id: {
    none: "Tidak ada",
    remove: "Keluarkan",
    removed: (name: string) => `Sudah dikeluarkan dari ${name}.`,
    close: "Tutup formulir",
    submit: "Tambahkan",
    submitting: "Menambahkan",
    added: (name: string) => `Sudah ditambahkan ke ${name}.`,
  },
});
