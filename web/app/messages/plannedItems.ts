/** The work items of something that a project plans with, such as a cycle, which goes by its name here. */
export const plannedItemMessages = defineMessages({
  en: {
    title: "Work items",
    remove: "Remove",
    removed: (item: string) => `${item} is removed.`,
    add: {
      open: "Add work items",
      close: "Close form",
      choose: (plan: string) => `Work items to add to ${plan}`,
      hint: "The search offers the work items of every list in the project that you may add and that are not here yet.",
      submit: "Add chosen work items",
      submitting: "Adding",
      missing: "Choose at least one work item.",
      added: (count: number) =>
        count === 1 ? "1 work item is added." : `${count} work items are added.`,
      permissionLost: "You can no longer add work items here, so your choice is not saved.",
      discard: "Discard my choice",
    },
  },
  id: {
    title: "Item kerja",
    remove: "Keluarkan",
    removed: (item: string) => `${item} sudah dikeluarkan.`,
    add: {
      open: "Tambahkan item kerja",
      close: "Tutup formulir",
      choose: (plan: string) => `Item kerja untuk ditambahkan ke ${plan}`,
      hint: "Pencarian menawarkan item kerja dari setiap daftar di proyek ini yang dapat Anda tambahkan dan belum ada di sini.",
      submit: "Tambahkan yang dipilih",
      submitting: "Menambahkan",
      missing: "Pilih paling sedikit satu item kerja.",
      added: (count: number) => `${count} item kerja sudah ditambahkan.`,
      permissionLost:
        "Anda tidak lagi dapat menambahkan item kerja di sini, jadi pilihan Anda tidak disimpan.",
      discard: "Buang pilihan saya",
    },
  },
});
