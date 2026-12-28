/** The section with the relationships of the open work item. */
export const relationshipMessages = defineMessages({
  en: {
    title: "Relationships",
    loading: "Loading the relationships",
    none: "No relationships.",
    hidden: (count: number) =>
      count === 1
        ? "1 work item that you may not view"
        : `${count} work items that you may not view`,
    add: {
      open: "Add relationship",
      close: "Close form",
      reading: "This work item",
      choose: "Choose one",
      item: "Other work item",
      loadingKinds: "Loading the kinds of relationships",
      noKinds: "The workspace has no kinds of relationships.",
      submit: "Link work item",
      submitting: "Linking work item",
      /** `relationship` is a name that a team gave, such as "Blocks". */
      linked: (relationship: string, item: string) => `Linked: ${relationship} – ${item}`,
      chooseReading: "Choose how the two are related.",
      chooseItem: "Choose a work item.",
      kindGone: "This kind of relationship no longer exists. Choose another one.",
      itemRefused:
        "This work item cannot be linked. It is no longer available to you, or one of the two has as many relationships as it can have.",
      exists: "The two are linked like that already.",
      permissionLost:
        "You can no longer change the relationships of this work item, so your input is not saved.",
      discard: "Discard my input",
    },
    remove: {
      submit: "Remove",
      question: (relationship: string, item: string) =>
        `Remove this relationship? ${relationship} – ${item}`,
      unlinked: (relationship: string, item: string) => `Removed: ${relationship} – ${item}`,
      gone: (relationship: string, item: string) =>
        `This relationship was no longer there: ${relationship} – ${item}`,
    },
    forbidden:
      "Nothing was changed, because you may not change the relationships of both work items.",
    archived: "Nothing was changed, because the project of one of the two work items is archived.",
  },
  id: {
    title: "Hubungan",
    loading: "Memuat hubungan",
    none: "Tidak ada hubungan.",
    hidden: (count: number) => `${count} item kerja yang tidak dapat Anda lihat`,
    add: {
      open: "Tambah hubungan",
      close: "Tutup formulir",
      reading: "Item kerja ini",
      choose: "Pilih satu",
      item: "Item kerja lain",
      loadingKinds: "Memuat jenis hubungan",
      noKinds: "Ruang kerja ini tidak memiliki jenis hubungan.",
      submit: "Tautkan item kerja",
      submitting: "Menautkan item kerja",
      linked: (relationship: string, item: string) => `Ditautkan: ${relationship} – ${item}`,
      chooseReading: "Pilih hubungan di antara keduanya.",
      chooseItem: "Pilih item kerja.",
      kindGone: "Jenis hubungan ini sudah tidak ada. Pilih yang lain.",
      itemRefused:
        "Item kerja ini tidak dapat ditautkan. Item ini tidak lagi tersedia bagi Anda, atau salah satu dari keduanya sudah memiliki hubungan sebanyak yang dimungkinkan.",
      exists: "Keduanya sudah ditautkan seperti itu.",
      permissionLost:
        "Anda tidak lagi dapat mengubah hubungan item kerja ini, jadi isian Anda tidak disimpan.",
      discard: "Buang isian saya",
    },
    remove: {
      submit: "Hapus",
      question: (relationship: string, item: string) =>
        `Hapus hubungan ini? ${relationship} – ${item}`,
      unlinked: (relationship: string, item: string) => `Dihapus: ${relationship} – ${item}`,
      gone: (relationship: string, item: string) =>
        `Hubungan ini sudah tidak ada: ${relationship} – ${item}`,
    },
    forbidden:
      "Tidak ada yang diubah, karena Anda tidak dapat mengubah hubungan kedua item kerja itu.",
    archived:
      "Tidak ada yang diubah, karena proyek salah satu dari kedua item kerja itu diarsipkan.",
  },
});
