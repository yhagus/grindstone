/** The move of a work item to another status, and why it did not happen. */
export const workItemStatusMessages = defineMessages({
  en: {
    target: "Move to",
    choose: "Choose a status",
    submit: "Move",
    submitting: "Moving",
    unmet: "The work item stays in its status, because something is missing.",
    allMet: "Everything that you can see is filled in now. Move the work item again.",
    fillIn: "Fill in",
    fillInFor: (requirement: string) => `Fill in: ${requirement}`,
    cannotFillIn: "You cannot fill this in here.",
    confirm: (status: string) =>
      `Some sub-items are not finished. Move the work item to ${status} anyway?`,
    confirmSubmit: "Move anyway",
    cancel: "Cancel",
    statusChanged: (status: string) =>
      `Somebody moved this work item in the meantime. It is now in ${status}, and your move did not happen.`,
    itemChanged:
      "Somebody changed this work item in the meantime, so it was not moved. Check the current state, then move it again.",
    forbidden:
      "The work item was not moved, because you may no longer do that or the workflow no longer allows it.",
  },
  id: {
    target: "Pindahkan ke",
    choose: "Pilih status",
    submit: "Pindahkan",
    submitting: "Memindahkan",
    unmet: "Item kerja tetap dalam statusnya, karena ada yang belum terisi.",
    allMet: "Semua yang dapat Anda lihat sudah terisi. Pindahkan item kerja sekali lagi.",
    fillIn: "Isi",
    fillInFor: (requirement: string) => `Isi: ${requirement}`,
    cannotFillIn: "Anda tidak dapat mengisinya di sini.",
    confirm: (status: string) =>
      `Ada subitem yang belum selesai. Tetap pindahkan item kerja ke ${status}?`,
    confirmSubmit: "Tetap pindahkan",
    cancel: "Batal",
    statusChanged: (status: string) =>
      `Seseorang sudah memindahkan item kerja ini sementara itu. Statusnya sekarang ${status}, dan pemindahan Anda tidak terjadi.`,
    itemChanged:
      "Seseorang sudah mengubah item kerja ini sementara itu, jadi item belum dipindahkan. Periksa keadaan terbarunya, lalu pindahkan lagi.",
    forbidden:
      "Item kerja tidak dipindahkan, karena Anda tidak lagi dapat melakukannya atau alur kerja tidak lagi mengizinkannya.",
  },
});
