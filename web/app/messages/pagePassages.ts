/** Passages of a page: discussing a selected text, and leading from the text to a thread and back. */
export const pagePassageMessages = defineMessages({
  en: {
    /** What the user can do with the text that they selected. */
    selection: "Selected text",
    comment: "Comment",
    createItem: "Create work item",
    /** `position` tells several threads about the same text apart. */
    showThread: (position?: number) =>
      position === undefined ? "Show discussion" : `Show discussion ${position}`,
    waiting: "Waiting until the text is saved",
    unsaved: "The selected text is not saved yet. Try again once the page says that it is saved.",
    gone: "The selected text is no longer on the page. Select it again.",
    /** The API does not say which of the two it is. */
    refused:
      "The selected text is no longer on the page, or there are already as many discussions about texts of this page as it can have. Select the text again, or comment on the whole page instead.",
    /** Describes the text for assistive technology, to somebody who may comment and not edit. */
    readerHelp:
      "The left and right arrow keys choose a word. With Shift they choose more, and with Shift the up and down arrow keys choose whole blocks.",
    /** The same for everybody who can do something with the selected text. */
    keyHelp: {
      comment: (key: string) => `${key} writes a comment about the selected text.`,
      createItem: (key: string) => `${key} creates a work item from it.`,
      menu: (key: string) =>
        `${key} leads to the menu for it, with the discussions about it, and back to the text.`,
    },
    /** In the list of shortcuts. */
    shortcuts: {
      title: "In the text of a page",
      comment: "Comment on the selected text",
      createItem: "Create a work item from the selected text",
      menu: "Go to the menu for the selected text and its discussions, and back",
      tools: "Go to the buttons for formatting and blocks",
    },
    about: "Comment about this text:",
    aboutPage: "Comment on the whole page instead",
    quote: "Text that this thread is about",
    show: "Show in the text",
    lost: "This text is no longer on the page.",
    filters: {
      title: "Which threads to show",
      open: "Open",
      resolved: "Resolved",
      all: "All",
      pinned: "Pinned",
    },
    none: {
      open: "There are no open threads.",
      resolved: "There are no resolved threads.",
      pinned: "There are no pinned threads here.",
    },
    link: {
      lost: "The text that this link leads to is no longer on the page. It was:",
      gone: "The text that this link leads to is not available.",
    },
    leave: "Your comment is not sent yet. It is lost when you leave the page.",
  },
  id: {
    selection: "Teks yang dipilih",
    comment: "Komentari",
    createItem: "Buat item kerja",
    showThread: (position?: number) =>
      position === undefined ? "Tampilkan diskusi" : `Tampilkan diskusi ${position}`,
    waiting: "Menunggu sampai teks tersimpan",
    unsaved:
      "Teks yang dipilih belum tersimpan. Coba lagi setelah halaman menyatakan bahwa teks tersimpan.",
    gone: "Teks yang dipilih tidak ada lagi di halaman. Pilih lagi.",
    refused:
      "Teks yang dipilih tidak ada lagi di halaman, atau diskusi tentang teks di halaman ini sudah mencapai jumlah terbanyak. Pilih lagi teksnya, atau komentari seluruh halaman saja.",
    readerHelp:
      "Tombol panah kiri dan kanan memilih sebuah kata. Dengan Shift, pilihan bertambah, dan dengan Shift tombol panah atas dan bawah memilih seluruh blok.",
    keyHelp: {
      comment: (key: string) => `${key} menulis komentar tentang teks yang dipilih.`,
      createItem: (key: string) => `${key} membuat item kerja dari teks itu.`,
      menu: (key: string) =>
        `${key} menuju menu untuk teks itu, beserta diskusi tentangnya, dan kembali ke teks.`,
    },
    shortcuts: {
      title: "Di dalam teks halaman",
      comment: "Komentari teks yang dipilih",
      createItem: "Buat item kerja dari teks yang dipilih",
      menu: "Buka menu untuk teks yang dipilih dan diskusinya, lalu kembali",
      tools: "Buka tombol untuk format dan blok",
    },
    about: "Komentar tentang teks ini:",
    aboutPage: "Komentari seluruh halaman saja",
    quote: "Teks yang dibahas utas ini",
    show: "Tampilkan di teks",
    lost: "Teks ini tidak ada lagi di halaman.",
    filters: {
      title: "Utas yang ditampilkan",
      open: "Terbuka",
      resolved: "Selesai",
      all: "Semua",
      pinned: "Disematkan",
    },
    none: {
      open: "Tidak ada utas yang terbuka.",
      resolved: "Tidak ada utas yang selesai.",
      pinned: "Tidak ada utas yang disematkan di sini.",
    },
    link: {
      lost: "Teks yang dituju tautan ini tidak ada lagi di halaman. Teksnya dahulu:",
      gone: "Teks yang dituju tautan ini tidak tersedia.",
    },
    leave: "Komentar Anda belum dikirim. Komentar itu hilang jika Anda meninggalkan halaman.",
  },
});
