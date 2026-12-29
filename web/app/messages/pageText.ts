/** The text of a page: its editor, who else is there and whether the edits are saved. */
export const pageTextMessages = defineMessages({
  en: {
    title: "Text",
    /** The name of the text field. */
    field: "Text of the page",
    placeholder: "Write here, or type / for blocks",
    empty: "This page has no text yet.",
    loading: "Loading the text",
    statuses: {
      opening: "Loading",
      saved: "Saved",
      saving: "Saving",
      viewing: "Read only",
      reconnecting: "Reconnecting",
      unsavedOffline: "Not saved: no connection",
      misunderstood: "Stopped",
      READ_ONLY: "Not saved: read only",
      INVALID_CONTENT: "Not saved: refused",
      PAGE_TOO_LARGE: "Not saved: page too large",
      EDIT_TOO_LARGE: "Not saved: edit too large",
    },
    /** Read out when the user gets the right to edit. */
    editable: "You can edit this page now.",
    details: {
      reconnecting: "There is no connection. Changes of others may be missing.",
      unsavedOffline:
        "There is no connection. You can go on writing. Keep this tab open: your edits are saved once the connection is back.",
      misunderstood:
        "The page can no longer be edited in this tab. Copy the text if you need it, then load the page again.",
      READ_ONLY:
        "You may no longer edit this page. Your last edits are only in this tab, so copy the text if you need it.",
      INVALID_CONTENT:
        "The page cannot store something in your last edits. Undo them, or copy the text and load the page again.",
      PAGE_TOO_LARGE:
        "The page has no room for your last edits. Delete something, or copy the text and load the page again.",
      EDIT_TOO_LARGE:
        "Your last edits are too large to save at once. Delete something, or copy the text and load the page again.",
    },
    copy: "Copy text",
    copied: "The text is copied.",
    notCopied: "The text could not be copied. Select it on the page and copy it there.",
    startOver: "Give up my edits and load the page again",
    unavailable: {
      title: "You can no longer open this text",
      detail: "The page was deleted, or its owner changed who can open it.",
      retry: "Try again",
    },
    outdated: {
      title: "This page needs a newer version of the application",
      detail: "It has something that this version cannot show. Reload the application to go on.",
      reload: "Reload",
    },
    participants: (count: number) =>
      count === 1 ? "1 other person is here" : `${count} other people are here`,
    /** Behind the pictures of the others, who have no room there. */
    more: (count: number) => `+${count}`,
    leave: "Your last edits are not saved yet. They are lost when you leave the page.",
  },
  id: {
    title: "Teks",
    field: "Teks halaman",
    placeholder: "Tulis di sini, atau ketik / untuk blok",
    empty: "Halaman ini belum memiliki teks.",
    loading: "Memuat teks",
    statuses: {
      opening: "Memuat",
      saved: "Tersimpan",
      saving: "Menyimpan",
      viewing: "Hanya baca",
      reconnecting: "Menyambungkan ulang",
      unsavedOffline: "Belum disimpan: tidak ada koneksi",
      misunderstood: "Berhenti",
      READ_ONLY: "Belum disimpan: hanya baca",
      INVALID_CONTENT: "Belum disimpan: ditolak",
      PAGE_TOO_LARGE: "Belum disimpan: halaman terlalu besar",
      EDIT_TOO_LARGE: "Belum disimpan: perubahan terlalu besar",
    },
    editable: "Anda sekarang dapat mengubah halaman ini.",
    details: {
      reconnecting: "Tidak ada koneksi. Perubahan dari orang lain mungkin belum terlihat.",
      unsavedOffline:
        "Tidak ada koneksi. Anda dapat terus menulis. Biarkan tab ini terbuka: perubahan Anda disimpan setelah koneksi kembali.",
      misunderstood:
        "Halaman tidak dapat diubah lagi di tab ini. Salin teksnya jika Anda memerlukannya, lalu muat ulang halaman.",
      READ_ONLY:
        "Anda tidak boleh lagi mengubah halaman ini. Perubahan terakhir Anda hanya ada di tab ini, jadi salin teksnya jika Anda memerlukannya.",
      INVALID_CONTENT:
        "Ada sesuatu dalam perubahan terakhir Anda yang tidak dapat disimpan. Urungkan, atau salin teksnya dan muat ulang halaman.",
      PAGE_TOO_LARGE:
        "Tidak ada ruang di halaman untuk perubahan terakhir Anda. Hapus sebagian, atau salin teksnya dan muat ulang halaman.",
      EDIT_TOO_LARGE:
        "Perubahan terakhir Anda terlalu besar untuk disimpan sekaligus. Hapus sebagian, atau salin teksnya dan muat ulang halaman.",
    },
    copy: "Salin teks",
    copied: "Teks sudah disalin.",
    notCopied: "Teks tidak dapat disalin. Pilih teksnya di halaman, lalu salin di sana.",
    startOver: "Buang perubahan saya dan muat ulang halaman",
    unavailable: {
      title: "Anda tidak dapat lagi membuka teks ini",
      detail: "Halaman dihapus, atau pemiliknya mengubah siapa yang dapat membukanya.",
      retry: "Coba lagi",
    },
    outdated: {
      title: "Halaman ini memerlukan versi aplikasi yang lebih baru",
      detail:
        "Ada isi yang tidak dapat ditampilkan oleh versi ini. Muat ulang aplikasi untuk melanjutkan.",
      reload: "Muat ulang",
    },
    participants: (count: number) => `${count} orang lain ada di sini`,
    more: (count: number) => `+${count}`,
    leave: "Perubahan terakhir Anda belum disimpan dan akan hilang jika Anda meninggalkan halaman.",
  },
});
