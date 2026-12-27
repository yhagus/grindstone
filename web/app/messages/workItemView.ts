/** How an open work item appears: its frame, its sections, the order of its properties and its keys. */
export const workItemViewMessages = defineMessages({
  en: {
    title: "Work items on this page",
    next: "Next work item",
    previous: "Previous work item",
    open: "Open the selected work item",
    close: "Close the work item",
    backToList: "Back to the list",
    presentation: "Show work items as",
    presentations: { panel: "Side panel", modal: "Dialog", page: "Full page" },
    showAs: {
      panel: "Show work items in a side panel",
      modal: "Show work items in a dialog",
      page: "Show work items on the full page",
    },
    unsaved: (key: string) =>
      `Some of your changes to ${key} are not saved. They are lost when you leave the work item.`,
    leave: "Leave work item",
    arrange: {
      open: "Arrange properties",
      close: "Finish arranging",
      title: "Order of the properties",
      detail: "The order applies to every work item in this workspace, and only for you.",
      reset: "Restore the original order",
    },
  },
  id: {
    title: "Item kerja di halaman ini",
    next: "Item kerja berikutnya",
    previous: "Item kerja sebelumnya",
    open: "Buka item kerja yang dipilih",
    close: "Tutup item kerja",
    backToList: "Kembali ke daftar",
    presentation: "Tampilkan item kerja sebagai",
    presentations: { panel: "Panel samping", modal: "Dialog", page: "Halaman penuh" },
    showAs: {
      panel: "Tampilkan item kerja di panel samping",
      modal: "Tampilkan item kerja dalam dialog",
      page: "Tampilkan item kerja di halaman penuh",
    },
    unsaved: (key: string) =>
      `Sebagian perubahan Anda pada ${key} belum disimpan dan akan hilang jika Anda meninggalkan item kerja ini.`,
    leave: "Tinggalkan item kerja",
    arrange: {
      open: "Atur urutan properti",
      close: "Selesai mengatur",
      title: "Urutan properti",
      detail: "Urutan ini berlaku untuk semua item kerja di ruang kerja ini, dan hanya bagi Anda.",
      reset: "Kembalikan urutan awal",
    },
  },
});
