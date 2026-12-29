/** The form for a new work item over any page, with its drafts and templates. */
export const workItemCreationMessages = defineMessages({
  en: {
    /** In the menu "Create". */
    menu: "Work item",
    detail: "It becomes part of the list that you choose.",
    another: "Create another one after this",
    createdHidden: "The work item is created, but you may not view it.",
    unsaved: "The new work item is not created yet, and what you entered is not saved.",
    discard: "Discard input",
    list: {
      label: "List",
      hint: "What you entered stays when you choose another list.",
      choose: "Choose a list",
      lost: "You can no longer create work items in the list that was chosen. Choose another one. What you entered stays.",
      none: "There is no list in which you may create work items. You can still save what you entered as a draft.",
    },
    template: {
      label: "Template",
      none: "No template",
      question: (name: string, fields: string) =>
        `The template ${name} has other values for something that you entered: ${fields}. Replace this part of your input? The template fills in the rest either way.`,
      keep: "Keep my input",
      replace: "Replace with the template",
    },
    dropped: {
      title: "This is not available to you here any more, so the form leaves it out:",
      hidden: "Something else that you may not view is left out too.",
    },
    conversion: {
      title: "Create a work item from the comment",
      detail:
        "The new work item and the thread link to each other. The comment and its assignment stay as they are.",
      loading: "Loading the comment",
      former: (keys: string) => `This comment already led to ${keys}.`,
      noList: "There is no list in which you may create work items.",
      unavailable: {
        gone: "The comment was deleted, or you can no longer see it.",
        forbidden: "You may no longer create work items from this comment.",
      },
      refused: {
        gone: "Nothing was created. The comment was deleted, or you can no longer see it, so its text is no longer in this form. What you entered yourself stays here, so you can still copy it.",
        forbidden:
          "Nothing was created, because you may no longer create work items from this comment. What you entered stays here, so you can still copy it.",
      },
      /** The same about a passage of a page. */
      passage: {
        title: "Create a work item from the selected text",
        detail:
          "The new work item links to the page, for whoever may open that. The title starts with the selected text, and everybody who can see the work item reads it, so change it if it should stay on the page.",
        loading: "Loading the page",
        unavailable: {
          gone: "The page was deleted, or you can no longer open it.",
          forbidden: "You may no longer create work items from this page.",
        },
        refused: {
          gone: "Nothing was created. The selected text is no longer on the page, you can no longer open the page, or as many work items as possible already come from its texts. So the text is no longer in this form. What you entered yourself stays here, so you can still copy it.",
          forbidden:
            "Nothing was created, because you may no longer create work items from this page. What you entered stays here, so you can still copy it.",
        },
      },
    },
    resume: { title: "Continue a draft", loading: "Loading the draft" },
    draft: {
      save: "Save as draft",
      saving: "Saving the draft",
      saved: "The draft is saved. Only you can see it.",
      changed:
        "Your input is not saved, because you changed this draft in another tab in the meantime. Save again to keep your input on top of that.",
      gone: "Your input is not saved, because this draft no longer exists. Save again to make another one of it.",
      refused:
        "The draft is not saved. You can have up to 100 drafts in a workspace, and each has room for about one long description. Delete a draft or shorten a text, then save again.",
    },
    drafts: {
      title: "Drafts",
      detail:
        "New work items that you have not created yet. Only you can see them, and they reserve nothing.",
      show: "Show my drafts",
      loading: "Loading your drafts",
      empty: "You have no drafts in this workspace.",
      untitled: "Without a title",
      withoutList: "No list chosen",
      listGone: "The list is no longer available to you",
      savedAt: (time: string) => `Saved ${time}`,
      resume: "Continue",
      remove: "Delete",
      removeQuestion: (name: string) => `Delete the draft “${name}”? This cannot be undone.`,
    },
    notices: {
      "draft-used":
        "Nothing was created now, because this draft already became a work item or was deleted in another tab. What you entered is still here. If you create it now, there will be another work item.",
      "draft-gone":
        "This draft no longer exists. It became a work item or was deleted in another tab. What you entered is still here and not saved.",
      "draft-changed":
        "You changed this draft in another tab in the meantime, so your input is not saved yet. The form now shows that state with your input on top. Check it, then save again.",
      "template-gone":
        "The template is no longer available. What it filled in stays, and you can change it.",
      "template-left":
        "The other project does not offer the template. What it filled in stays, and you can change it.",
    },
  },
  id: {
    menu: "Item kerja",
    detail: "Item ini menjadi bagian dari daftar yang Anda pilih.",
    another: "Buat satu lagi setelah ini",
    createdHidden: "Item kerja sudah dibuat, tetapi Anda tidak dapat melihatnya.",
    unsaved: "Item kerja baru ini belum dibuat, dan isian Anda belum disimpan.",
    discard: "Buang isian",
    list: {
      label: "Daftar",
      hint: "Isian Anda tetap ada saat Anda memilih daftar lain.",
      choose: "Pilih daftar",
      lost: "Anda tidak lagi dapat membuat item kerja di daftar yang dipilih. Pilih daftar lain. Isian Anda tetap ada.",
      none: "Tidak ada daftar tempat Anda dapat membuat item kerja. Anda masih dapat menyimpan isian Anda sebagai draf.",
    },
    template: {
      label: "Templat",
      none: "Tanpa templat",
      question: (name: string, fields: string) =>
        `Templat ${name} memiliki nilai lain untuk sesuatu yang sudah Anda isi: ${fields}. Ganti bagian isian Anda ini? Selebihnya tetap diisi oleh templat.`,
      keep: "Pertahankan isian saya",
      replace: "Ganti dengan templat",
    },
    dropped: {
      title: "Ini tidak lagi tersedia bagi Anda di sini, jadi formulir tidak memuatnya:",
      hidden: "Hal lain yang tidak dapat Anda lihat juga tidak dimuat.",
    },
    conversion: {
      title: "Buat item kerja dari komentar",
      detail:
        "Item kerja baru dan utasnya saling bertautan. Komentar dan penugasannya tetap seperti semula.",
      loading: "Memuat komentar",
      former: (keys: string) => `Komentar ini sudah menghasilkan ${keys}.`,
      noList: "Tidak ada daftar tempat Anda dapat membuat item kerja.",
      unavailable: {
        gone: "Komentar ini sudah dihapus, atau Anda tidak lagi dapat melihatnya.",
        forbidden: "Anda tidak lagi dapat membuat item kerja dari komentar ini.",
      },
      refused: {
        gone: "Belum ada yang dibuat. Komentar ini sudah dihapus, atau Anda tidak lagi dapat melihatnya, jadi teksnya tidak ada lagi di formulir ini. Isian Anda sendiri tetap di sini, jadi masih dapat disalin.",
        forbidden:
          "Belum ada yang dibuat, karena Anda tidak lagi dapat membuat item kerja dari komentar ini. Isian Anda tetap di sini, jadi masih dapat disalin.",
      },
      passage: {
        title: "Buat item kerja dari teks yang dipilih",
        detail:
          "Item kerja baru bertaut ke halaman ini, bagi siapa pun yang dapat membukanya. Judulnya diawali teks yang dipilih dan terbaca oleh semua yang dapat melihat item kerja itu, jadi ubahlah jika teks itu harus tetap di halaman.",
        loading: "Memuat halaman",
        unavailable: {
          gone: "Halaman ini sudah dihapus, atau Anda tidak lagi dapat membukanya.",
          forbidden: "Anda tidak lagi dapat membuat item kerja dari halaman ini.",
        },
        refused: {
          gone: "Belum ada yang dibuat. Teks yang dipilih tidak ada lagi di halaman, Anda tidak lagi dapat membuka halamannya, atau item kerja dari teks di halaman ini sudah mencapai jumlah terbanyak. Jadi teksnya tidak ada lagi di formulir ini. Isian Anda sendiri tetap di sini, jadi masih dapat disalin.",
          forbidden:
            "Belum ada yang dibuat, karena Anda tidak lagi dapat membuat item kerja dari halaman ini. Isian Anda tetap di sini, jadi masih dapat disalin.",
        },
      },
    },
    resume: { title: "Lanjutkan draf", loading: "Memuat draf" },
    draft: {
      save: "Simpan sebagai draf",
      saving: "Menyimpan draf",
      saved: "Draf sudah disimpan. Hanya Anda yang dapat melihatnya.",
      changed:
        "Isian Anda belum disimpan, karena Anda mengubah draf ini di tab lain sementara itu. Simpan lagi untuk menaruh isian Anda di atasnya.",
      gone: "Isian Anda belum disimpan, karena draf ini sudah tidak ada. Simpan lagi untuk menjadikannya draf baru.",
      refused:
        "Draf belum disimpan. Anda dapat memiliki paling banyak 100 draf dalam satu ruang kerja, dan masing-masing cukup untuk kira-kira satu deskripsi panjang. Hapus sebuah draf atau persingkat teksnya, lalu simpan lagi.",
    },
    drafts: {
      title: "Draf",
      detail:
        "Item kerja baru yang belum Anda buat. Hanya Anda yang dapat melihatnya, dan draf tidak memesan apa pun.",
      show: "Tampilkan draf saya",
      loading: "Memuat draf Anda",
      empty: "Anda tidak memiliki draf di ruang kerja ini.",
      untitled: "Tanpa judul",
      withoutList: "Belum ada daftar yang dipilih",
      listGone: "Daftarnya tidak lagi tersedia bagi Anda",
      savedAt: (time: string) => `Disimpan ${time}`,
      resume: "Lanjutkan",
      remove: "Hapus",
      removeQuestion: (name: string) =>
        `Hapus draf “${name}”? Tindakan ini tidak dapat dibatalkan.`,
    },
    notices: {
      "draft-used":
        "Tidak ada yang dibuat sekarang, karena draf ini sudah menjadi item kerja atau dihapus di tab lain. Isian Anda masih ada di sini. Jika Anda membuatnya sekarang, akan ada item kerja lain.",
      "draft-gone":
        "Draf ini sudah tidak ada. Draf sudah menjadi item kerja atau dihapus di tab lain. Isian Anda masih ada di sini dan belum disimpan.",
      "draft-changed":
        "Anda mengubah draf ini di tab lain sementara itu, jadi isian Anda belum disimpan. Formulir sekarang menampilkan keadaan tersebut dengan isian Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      "template-gone":
        "Templat tidak lagi tersedia. Nilai yang sudah diisinya tetap ada, dan Anda dapat mengubahnya.",
      "template-left":
        "Proyek yang lain tidak menawarkan templat ini. Nilai yang sudah diisinya tetap ada, dan Anda dapat mengubahnya.",
    },
  },
});
