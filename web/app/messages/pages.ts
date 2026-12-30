/** What only pages have: where a new one goes and who can open them. The rest is with the tree. */
export const pageMessages = defineMessages({
  en: {
    /** In a menu under the heading "Create". */
    menu: "Page",
    create: {
      title: "New page",
      detail: "It becomes the last page at the place that you choose, and then it opens.",
      audiences: {
        inherited: "Whoever can open pages at this place",
        private: "Only me",
      },
    },
    place: {
      title: "Place",
      chosen: (place: string) => `Chosen: ${place}`,
      none: "No place is chosen.",
      missing: "Choose a place for the page.",
      search: "Search for a project, folder or page",
      results: "Places",
      choose: (place: string) => `Choose ${place}`,
      noMatch: "No place where you may add a page matches.",
      /** `shown` of the `total` matches are on offer. */
      more: (shown: number, total: number) =>
        `The first ${shown} of ${total} places. Type more to narrow them down.`,
    },
    /** The choice of a page, in the shape of `place`. */
    choice: {
      chosen: (page: string) => `Chosen: ${page}`,
      none: "No page is chosen.",
      search: "Search for a page",
      results: "Pages",
      choose: (page: string) => `Choose ${page}`,
      noMatch: "No page matches.",
      more: (shown: number, total: number) =>
        `The first ${shown} of ${total} pages. Type more to narrow them down.`,
    },
    sharing: {
      detail:
        "Choose which members of this workspace can open the page. What people outside it can read is decided under Public access.",
      loading: "Loading who can open this page",
      owner: (name: string) => `Owner: ${name}`,
      noOwner: "The owner no longer has an account.",
      visibility: "Who can open it",
      visibilities: {
        inherited: "The same people as its place",
        private: "Only the owner",
        restricted: "Selected people",
      },
      follows: {
        page: (name: string) =>
          `Whoever can open the page ${name} above it can open this one too, with the same rights.`,
        closedPage:
          "Whoever can open the page above it can open this one too, with the same rights. You cannot open that page yourself.",
        roles: (place: string) =>
          `Everybody whose roles let them view pages in ${place} can open it. The roles also decide who may comment, edit, share and delete.`,
      },
      ownerOnly:
        "Only you can open it. No role gives access, not even to the owner of the workspace.",
      selected:
        "Only the owner and the people below can open it, whatever roles they or others have.",
      below:
        "The same goes for the pages below that follow this one. A page below that has its own selection keeps it.",
      people: {
        title: "Selected people",
        detail: "Everybody here can view the page. Who may edit it may also add pages below it.",
        self: "You are not among them. You keep what you may do with the page now.",
        empty: "Nobody is selected yet.",
        person: "Person",
        choose: "Choose a person",
        add: "Add",
        added: (name: string) => `${name} is added. Save to apply it.`,
        remove: "Remove",
        removeNamed: (name: string) => `Remove ${name}`,
        removed: (name: string) => `${name} is removed. Save to apply it.`,
        permissions: (name: string) => `${name} may also`,
        full: (most: number) => `You can select at most ${most} people.`,
        rejected:
          "Nothing was saved. Somebody you added is no longer a member of the workspace or cannot sign in as Staff. Remove them, then save again.",
      },
      permissions: {
        "page.comment": "Comment",
        "page.edit": "Edit",
        "page.share": "Share",
        "page.delete": "Delete",
      },
      submit: "Save",
      submitting: "Saving",
      done: (name: string) => `Who can open ${name} is saved.`,
      changedMeanwhile:
        "Nothing is saved yet, because somebody changed this page in the meantime. You see the current state with your changes. Check it, then save again.",
      exceeds:
        "Nothing was saved. Somebody would get permissions for this page that you do not hold yourself. Ask the owner of the page to do it.",
      notPermitted:
        "You can no longer choose who opens this page. Ask the owner of the page if you still need to.",
    },
  },
  id: {
    menu: "Halaman",
    create: {
      title: "Halaman baru",
      detail: "Letaknya paling akhir di tempat yang Anda pilih, lalu halamannya terbuka.",
      audiences: {
        inherited: "Siapa pun yang dapat membuka halaman di tempat ini",
        private: "Hanya saya",
      },
    },
    place: {
      title: "Tempat",
      chosen: (place: string) => `Dipilih: ${place}`,
      none: "Belum ada tempat yang dipilih.",
      missing: "Pilih tempat untuk halaman ini.",
      search: "Cari proyek, folder, atau halaman",
      results: "Tempat",
      choose: (place: string) => `Pilih ${place}`,
      noMatch: "Tidak ada tempat yang cocok yang boleh Anda tambahi halaman.",
      more: (shown: number, total: number) =>
        `${shown} pertama dari ${total} tempat. Ketik lebih banyak untuk mempersempitnya.`,
    },
    choice: {
      chosen: (page: string) => `Dipilih: ${page}`,
      none: "Belum ada halaman yang dipilih.",
      search: "Cari halaman",
      results: "Halaman",
      choose: (page: string) => `Pilih ${page}`,
      noMatch: "Tidak ada halaman yang cocok.",
      more: (shown: number, total: number) =>
        `${shown} pertama dari ${total} halaman. Ketik lebih banyak untuk mempersempitnya.`,
    },
    sharing: {
      detail:
        "Pilih anggota ruang kerja ini yang dapat membuka halaman. Apa yang dapat dibaca orang di luarnya ditentukan di Akses publik.",
      loading: "Memuat siapa yang dapat membuka halaman ini",
      owner: (name: string) => `Pemilik: ${name}`,
      noOwner: "Pemiliknya sudah tidak memiliki akun.",
      visibility: "Siapa yang dapat membukanya",
      visibilities: {
        inherited: "Orang yang sama seperti tempatnya",
        private: "Hanya pemiliknya",
        restricted: "Orang yang dipilih",
      },
      follows: {
        page: (name: string) =>
          `Siapa pun yang dapat membuka halaman ${name} di atasnya dapat membuka halaman ini juga, dengan hak yang sama.`,
        closedPage:
          "Siapa pun yang dapat membuka halaman di atasnya dapat membuka halaman ini juga, dengan hak yang sama. Anda sendiri tidak dapat membuka halaman itu.",
        roles: (place: string) =>
          `Semua orang yang perannya mengizinkan melihat halaman di ${place} dapat membukanya. Peran itu juga menentukan siapa yang boleh mengomentari, mengubah, membagikan, dan menghapus.`,
      },
      ownerOnly:
        "Hanya Anda yang dapat membukanya. Tidak ada peran yang memberi akses, termasuk bagi pemilik ruang kerja.",
      selected:
        "Hanya pemiliknya dan orang di bawah ini yang dapat membukanya, apa pun peran mereka atau orang lain.",
      below:
        "Hal yang sama berlaku untuk halaman di bawahnya yang mengikuti halaman ini. Halaman di bawahnya yang memiliki pilihan sendiri tidak berubah.",
      people: {
        title: "Orang yang dipilih",
        detail:
          "Semua orang di sini dapat melihat halaman. Yang boleh mengubahnya juga boleh menambahkan halaman di bawahnya.",
        self: "Anda tidak termasuk di dalamnya. Yang sekarang boleh Anda lakukan pada halaman ini tetap berlaku.",
        empty: "Belum ada yang dipilih.",
        person: "Orang",
        choose: "Pilih orang",
        add: "Tambahkan",
        added: (name: string) => `${name} ditambahkan. Simpan untuk menerapkannya.`,
        remove: "Hapus",
        removeNamed: (name: string) => `Hapus ${name}`,
        removed: (name: string) => `${name} dihapus dari pilihan. Simpan untuk menerapkannya.`,
        permissions: (name: string) => `${name} juga boleh`,
        full: (most: number) => `Anda dapat memilih paling banyak ${most} orang.`,
        rejected:
          "Tidak ada yang disimpan. Seseorang yang Anda tambahkan bukan lagi anggota ruang kerja atau tidak dapat masuk sebagai Staf. Hapus orang itu, lalu simpan lagi.",
      },
      permissions: {
        "page.comment": "Mengomentari",
        "page.edit": "Mengubah",
        "page.share": "Membagikan",
        "page.delete": "Menghapus",
      },
      submit: "Simpan",
      submitting: "Menyimpan",
      done: (name: string) => `Siapa yang dapat membuka ${name} sudah disimpan.`,
      changedMeanwhile:
        "Belum ada yang disimpan, karena seseorang sudah mengubah halaman ini sementara itu. Anda melihat keadaan terbaru dengan perubahan Anda. Periksa dahulu, lalu simpan lagi.",
      exceeds:
        "Tidak ada yang disimpan. Seseorang akan mendapat izin untuk halaman ini yang tidak Anda miliki sendiri. Minta pemilik halaman untuk melakukannya.",
      notPermitted:
        "Anda tidak dapat lagi memilih siapa yang membuka halaman ini. Tanyakan kepada pemilik halaman jika Anda masih memerlukannya.",
    },
  },
});
