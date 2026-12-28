/** The columns and cards of a Board: moving a card, and creating one in its column. */
export const workItemBoardMessages = defineMessages({
  en: {
    newestFirst: "Each column shows the newest work items first. Sort the view to change that.",
    sortedBy: (fields: string) => `The view sorts each column by ${fields}.`,
    ascending: (field: string) => `${field}, ascending`,
    descending: (field: string) => `${field}, descending`,
    movable:
      "To move a card, drag it to another column, use its menu, or press Shift with the left or right arrow key.",
    unmovable: "Cards cannot move between these columns.",
    move: (key: string) => `Move ${key} to`,
    notAllowed: "Not allowed",
    moved: (key: string, column: string) => `${key} is now in ${column}.`,
    stays: (key: string, column: string, reason: string) => `${key} stays in ${column}. ${reason}`,
    forbidden: (column: string) => `You may not move it to ${column}.`,
    changed:
      "Somebody changed this work item in the meantime, so your move did not happen. You see its present state.",
    impossible: "It cannot be moved to this column.",
    dismiss: "Close this message",
    create: "Add work item",
    createIn: (column: string) => `Add work item in ${column}`,
    submitHint: "Enter creates it, Escape closes.",
    created: (key: string) => `${key} was created.`,
    createdHidden: "The work item was created. You may not view it.",
    needsMore: "The list needs more than a title. Fill in the rest in the form.",
    openForm: "Open the form",
  },
  id: {
    newestFirst:
      "Setiap kolom menampilkan item kerja terbaru lebih dulu. Urutkan tampilan untuk mengubahnya.",
    sortedBy: (fields: string) => `Tampilan mengurutkan setiap kolom menurut ${fields}.`,
    ascending: (field: string) => `${field}, naik`,
    descending: (field: string) => `${field}, turun`,
    movable:
      "Untuk memindahkan kartu, seret ke kolom lain, gunakan menunya, atau tekan Shift dengan tombol panah kiri atau kanan.",
    unmovable: "Kartu tidak dapat dipindahkan antarkolom ini.",
    move: (key: string) => `Pindahkan ${key} ke`,
    notAllowed: "Tidak diizinkan",
    moved: (key: string, column: string) => `${key} sekarang ada di ${column}.`,
    stays: (key: string, column: string, reason: string) => `${key} tetap di ${column}. ${reason}`,
    forbidden: (column: string) => `Anda tidak boleh memindahkannya ke ${column}.`,
    changed:
      "Seseorang sudah mengubah item kerja ini sementara itu, jadi pemindahan Anda tidak terjadi. Anda melihat keadaan terbarunya.",
    impossible: "Item kerja ini tidak dapat dipindahkan ke kolom ini.",
    dismiss: "Tutup pesan ini",
    create: "Tambah item kerja",
    createIn: (column: string) => `Tambah item kerja di ${column}`,
    submitHint: "Enter membuatnya, Escape menutup.",
    created: (key: string) => `${key} sudah dibuat.`,
    createdHidden: "Item kerja sudah dibuat. Anda tidak dapat melihatnya.",
    needsMore: "Daftar ini memerlukan lebih dari judul. Isi sisanya di formulir.",
    openForm: "Buka formulir",
  },
});
