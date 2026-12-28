/** The hierarchy of work items: the parent of the open one, its sub-items, and what keeps them from changing. */
export const subItemMessages = defineMessages({
  en: {
    title: "Sub-items",
    loading: "Loading the sub-items",
    none: "No sub-items.",
    progress: (finished: number, all: number) => `${finished} of ${all} finished`,
    hidden: (count: number) =>
      count === 1 ? "1 sub-item that you may not view" : `${count} sub-items that you may not view`,
    /** Those that a list of names leaves out. */
    more: (count: number) => (count === 1 ? "1 more sub-item" : `${count} more sub-items`),
    show: "Show the sub-items",
    create: {
      open: "Create sub-item",
      title: "Create a sub-item",
      list: "List",
      listHint:
        "A sub-item can be in any list of the project. What you entered stays when you choose another one.",
      created: (item: string) => `Created: ${item}`,
      createdHidden: "The sub-item is created, but you may not view it.",
      discard: "Discard sub-item",
      discardQuestion: "Discard what you entered for the new sub-item?",
      permissionLost: "You can no longer create sub-items here, so your input is not saved.",
    },
    add: {
      open: "Add existing work item",
      item: "Work item of this project",
      submit: "Add as sub-item",
      submitting: "Adding the sub-item",
      missing: "Choose a work item.",
      /** The work item leaves its present parent. */
      moves: (parent: string) => `It leaves its present parent: ${parent}`,
      movesFromHidden: "It leaves its present parent, which you may not view.",
      added: (item: string) => `Added: ${item}`,
      permissionLost: "You can no longer add sub-items here, so your choice is not saved.",
    },
    remove: {
      submit: "Take out",
      question: (item: string) =>
        `Take ${item} out of this work item? It stays in its list, without a parent.`,
      removed: (item: string) => `Taken out: ${item}`,
      gone: (item: string) => `This is no longer available to you: ${item}`,
    },
    parent: {
      title: "Parent",
      of: "Sub-item of",
      hidden: "Sub-item of a work item that you may not view",
      choose: "Choose parent",
      change: "Change parent",
      item: "Parent, from this project",
      submit: "Save parent",
      submitting: "Saving the parent",
      missing: "Choose a work item.",
      saved: (parent: string) => `The parent is now ${parent}.`,
      remove: "No parent",
      removeQuestion: "Take this work item out of its parent? It stays in its list.",
      removed: "The work item has no parent now.",
      permissionLost:
        "You can no longer change the parent of this work item, so your choice is not saved.",
    },
    close: "Close form",
    discardInput: "Discard my input",
    refused: {
      cycle:
        "Nothing was changed. The one that would be the parent is already somewhere below the other, and no work item can be below itself.",
      changed:
        "Nothing was changed, because somebody changed the work item in the meantime. Check the current state, then try again.",
      forbidden:
        "Nothing was changed, because you may not change the sub-items of every work item involved: the one that moves, its present parent and its new one.",
      parentRefused:
        "Nothing was changed. The one that would be the parent is no longer available to you, or the two are in different projects.",
    },
  },
  id: {
    title: "Subitem",
    loading: "Memuat subitem",
    none: "Tidak ada subitem.",
    progress: (finished: number, all: number) => `${finished} dari ${all} selesai`,
    hidden: (count: number) => `${count} subitem yang tidak dapat Anda lihat`,
    more: (count: number) => `${count} subitem lainnya`,
    show: "Tampilkan subitem",
    create: {
      open: "Buat subitem",
      title: "Buat subitem baru",
      list: "Daftar",
      listHint:
        "Subitem dapat berada di daftar mana pun dalam proyek. Isian Anda tetap ada saat Anda memilih daftar lain.",
      created: (item: string) => `Dibuat: ${item}`,
      createdHidden: "Subitem sudah dibuat, tetapi Anda tidak dapat melihatnya.",
      discard: "Buang subitem",
      discardQuestion: "Buang isian Anda untuk subitem baru ini?",
      permissionLost:
        "Anda tidak lagi dapat membuat subitem di sini, jadi isian Anda tidak disimpan.",
    },
    add: {
      open: "Tambah item kerja yang ada",
      item: "Item kerja dalam proyek ini",
      submit: "Tambahkan sebagai subitem",
      submitting: "Menambahkan subitem",
      missing: "Pilih item kerja.",
      moves: (parent: string) => `Item ini meninggalkan induknya sekarang: ${parent}`,
      movesFromHidden: "Item ini meninggalkan induknya sekarang, yang tidak dapat Anda lihat.",
      added: (item: string) => `Ditambahkan: ${item}`,
      permissionLost:
        "Anda tidak lagi dapat menambah subitem di sini, jadi pilihan Anda tidak disimpan.",
    },
    remove: {
      submit: "Keluarkan",
      question: (item: string) =>
        `Keluarkan ${item} dari item kerja ini? Item itu tetap berada di daftarnya, tanpa induk.`,
      removed: (item: string) => `Dikeluarkan: ${item}`,
      gone: (item: string) => `Item ini tidak lagi tersedia bagi Anda: ${item}`,
    },
    parent: {
      title: "Induk",
      of: "Subitem dari",
      hidden: "Subitem dari item kerja yang tidak dapat Anda lihat",
      choose: "Pilih induk",
      change: "Ubah induk",
      item: "Induk, dari proyek ini",
      submit: "Simpan induk",
      submitting: "Menyimpan induk",
      missing: "Pilih item kerja.",
      saved: (parent: string) => `Induknya sekarang ${parent}.`,
      remove: "Tanpa induk",
      removeQuestion: "Keluarkan item kerja ini dari induknya? Item ini tetap berada di daftarnya.",
      removed: "Item kerja ini sekarang tidak memiliki induk.",
      permissionLost:
        "Anda tidak lagi dapat mengubah induk item kerja ini, jadi pilihan Anda tidak disimpan.",
    },
    close: "Tutup formulir",
    discardInput: "Buang isian saya",
    refused: {
      cycle:
        "Tidak ada yang diubah. Item kerja yang akan menjadi induk sudah berada di bawah item yang lain, dan item kerja tidak dapat berada di bawah dirinya sendiri.",
      changed:
        "Tidak ada yang diubah, karena seseorang sudah mengubah item kerja itu sementara itu. Periksa keadaan terbarunya, lalu coba lagi.",
      forbidden:
        "Tidak ada yang diubah, karena Anda tidak dapat mengubah subitem setiap item kerja yang terlibat: yang dipindahkan, induknya sekarang, dan induk barunya.",
      parentRefused:
        "Tidak ada yang diubah. Item kerja yang akan menjadi induk tidak lagi tersedia bagi Anda, atau keduanya berada di proyek yang berbeda.",
    },
  },
});
