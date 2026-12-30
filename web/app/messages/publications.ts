/** Who can read something without an account: the controls and the badge for members, and what readers get. */
export const publicationMessages = defineMessages({
  en: {
    action: "Public access",
    title: (name: string) => `Public access to ${name}`,
    loading: "Loading who can read this",
    statuses: {
      unpublished: "Only members",
      open: "Public",
      switchedOff: "Public link off",
      closed: "Public link closed",
    },
    /** Says of the badge what its button does. */
    badge: (status: string) => `${status}. Show public access`,
    publishedBy: (name: string, moment: string) => `Published by ${name} on ${moment}`,
    published: (moment: string) => `Published on ${moment}`,
    link: {
      label: "Public link",
      copy: "Copy link",
      copied: "The link is copied.",
      notCopied: "The browser did not copy the link. It is selected, so copy it with the keyboard.",
      hidden: "Only those who may withdraw the publication can see the link here.",
    },
    publish: "Publish",
    publishAgain: "Publish again",
    withdraw: "Withdraw",
    cancel: "Cancel",
    submitPublish: "Publish to everybody with the link",
    publishing: "Publishing",
    submitWithdraw: "Withdraw the link",
    withdrawing: "Withdrawing",
    obstacles: {
      title: "Why you cannot publish",
      switchedOff:
        "Public sharing is turned off for this installation. Only an administrator can turn it on.",
    },
    doneWithdraw: "It is withdrawn. The link does not work any more.",
    forbidden: "Nothing was changed, because you no longer have the right to do this.",
    history: {
      title: "History",
      loading: "Loading the history",
      empty: "Nobody has published it yet.",
      published: (name: string) => `${name} published it`,
      withdrawn: (name: string) => `${name} withdrew the link`,
      somebody: "Somebody who is no longer a member",
    },
    kinds: {
      page: {
        detail: "Let people without an account read this page through a link.",
        audience: "Who can read it now",
        donePublish: "It is published. Everybody with the link can read it now.",
        audiences: {
          unpublished: "Only members of this workspace who may open this page can read it.",
          open: "Everybody who has the link can read this page, without signing in.",
          switchedOff:
            "Only members can read this page. It is published, but its link lets nobody in while public sharing is turned off for the installation. The link works again once an administrator turns it on.",
          closed:
            "Only members can read this page. It is published, but its link lets nobody in: since then, this page or one above it was made private or restricted, its project or folder was made private or restricted, or its owner left the workspace. Publishing it again makes a new link.",
        },
        confirmPublish: {
          title: "Publish this page?",
          public:
            "Everybody who has the link can read the title, the text and the files in the text, without signing in. The link can be passed on.",
          lasting: "Every later change to the page is public at once.",
          private:
            "Pages below this one, comments and earlier versions stay private. People, pages and work items that the text mentions appear only as not available.",
        },
        confirmWithdraw: {
          title: "Withdraw this page?",
          effect:
            "The link stops working at once, for good. Members can go on using the page. If you publish it again, it gets a new link.",
        },
        obstacles: {
          archived: "The project of this page is archived. Nothing in it can be published.",
          noPermission:
            "Your roles do not let you publish pages here. Ask somebody who manages the project.",
          notOwner: (name: string) =>
            `Who can open this page is decided by the page ${name}, which is private or restricted. Only the owner of that page can publish.`,
          notOwnerOfThis: "This page is private or restricted, so only its owner can publish it.",
          notOwnerOfClosed:
            "Who can open this page is decided by a private or restricted page above it that you cannot open. Only the owner of that page can publish.",
        },
      },
      view: {
        detail: "Let people without an account read the work items of this view through a link.",
        audience: "Who can read it now",
        donePublish: "It is published. Everybody with the link can read it now.",
        audiences: {
          unpublished: "Only members of this workspace who find this view can read it.",
          open: "Everybody who has the link can read this view, without signing in.",
          switchedOff:
            "Only members can read this view. It is published, but its link lets nobody in while public sharing is turned off for the installation. The link works again once an administrator turns it on.",
          closed:
            "Only members can read this view. It is published, but its link lets nobody in: since then, somebody who may not publish it changed the view, it uses something that cannot be public, a custom field that it shows was deleted, or its project or folder was made private or restricted. Publishing it again makes a new link.",
        },
        confirmPublish: {
          title: "Publish this view?",
          public:
            "Everybody who has the link can read the name of the view and the work items that it finds, without signing in. The link can be passed on.",
          lasting:
            "Work items that the view finds later are public at once, and so is every later change to what readers see.",
          private:
            "Restricted places below, other views, and the keys, descriptions, comments, files and people of the work items stay private.",
        },
        confirmWithdraw: {
          title: "Withdraw this view?",
          effect:
            "The link stops working at once, for good. Members can go on using the view. If you publish it again, it gets a new link.",
        },
      },
      form: {
        detail: "Let people without an account send requests with this form through a link.",
        audience: "Who can use it now",
        donePublish: "It is published. Everybody with the link can send a request now.",
        audiences: {
          unpublished:
            "Only members of this workspace who may submit requests in this project can use this form.",
          open: "Everybody who has the link can send a request with this form, without signing in.",
          switchedOff:
            "Only members can use this form. It is published, but its link lets nobody in while public sharing is turned off for the installation. The link works again once an administrator turns it on.",
          closed:
            "The public cannot use this form. It is published, but its link lets nobody in: since then, the form or its project was archived, its list is no longer available, the project was made private, a custom field that it asks for changed, or somebody who may not publish the form changed it. The link works again once that is undone. Publishing it again makes a new link.",
        },
        confirmPublish: {
          title: "Publish this form?",
          public:
            "Everybody who has the link can send a request, without signing in. The link can be passed on.",
          lasting: "Every change that a publisher makes to the form later is public at once.",
          private:
            "The project, the list and all requests stay private. Nobody can open their request again, so you cannot reply to them here. Ask for an address in a question if you need one.",
        },
        confirmWithdraw: {
          title: "Withdraw this form?",
          effect:
            "The link stops working at once, for good, also for people who are filling in the form. Requests that arrived stay, and members can go on using the form. If you publish it again, it gets a new link.",
        },
      },
    },
    reading: {
      loading: "Loading",
      notFound: {
        title: "Nothing to read here",
        detail:
          "The link may be incomplete, or it is no longer valid. Ask the person who sent it to you for a new one.",
      },
      rateLimited: {
        title: "Too many requests",
        detail: "Too much was opened from your network. Wait a minute, then try again.",
      },
      unreachable: {
        title: "The server could not be reached",
        detail: "Check your connection, then try again.",
      },
      page: { label: "Text of the page", empty: "This page has no text yet." },
      view: {
        empty: "There are no work items here now.",
        board: "Columns of the board",
        table: "Work items",
        allShown: (name: string) => (name ? `All of ${name} is shown.` : "Everything is shown."),
      },
    },
  },
  id: {
    action: "Akses publik",
    title: (name: string) => `Akses publik ke ${name}`,
    loading: "Memuat siapa yang dapat membaca ini",
    statuses: {
      unpublished: "Hanya anggota",
      open: "Publik",
      switchedOff: "Tautan publik nonaktif",
      closed: "Tautan publik tertutup",
    },
    badge: (status: string) => `${status}. Tampilkan akses publik`,
    publishedBy: (name: string, moment: string) => `Diterbitkan oleh ${name} pada ${moment}`,
    published: (moment: string) => `Diterbitkan pada ${moment}`,
    link: {
      label: "Tautan publik",
      copy: "Salin tautan",
      copied: "Tautan sudah disalin.",
      notCopied:
        "Peramban tidak menyalin tautan. Tautannya sudah dipilih, jadi salin dengan papan ketik.",
      hidden: "Hanya orang yang boleh menarik penerbitan ini yang dapat melihat tautannya di sini.",
    },
    publish: "Terbitkan",
    publishAgain: "Terbitkan lagi",
    withdraw: "Tarik",
    cancel: "Batal",
    submitPublish: "Terbitkan untuk semua yang memiliki tautan",
    publishing: "Menerbitkan",
    submitWithdraw: "Tarik tautan",
    withdrawing: "Menarik",
    obstacles: {
      title: "Mengapa Anda tidak dapat menerbitkan",
      switchedOff:
        "Berbagi ke publik dinonaktifkan untuk instalasi ini. Hanya administrator yang dapat mengaktifkannya.",
    },
    doneWithdraw: "Sudah ditarik. Tautannya tidak berfungsi lagi.",
    forbidden: "Tidak ada yang diubah, karena Anda tidak lagi berhak melakukan ini.",
    history: {
      title: "Riwayat",
      loading: "Memuat riwayat",
      empty: "Belum ada yang menerbitkannya.",
      published: (name: string) => `${name} menerbitkannya`,
      withdrawn: (name: string) => `${name} menarik tautannya`,
      somebody: "Seseorang yang bukan lagi anggota",
    },
    kinds: {
      page: {
        detail: "Biarkan orang tanpa akun membaca halaman ini melalui tautan.",
        audience: "Siapa yang sekarang dapat membacanya",
        donePublish:
          "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat membacanya.",
        audiences: {
          unpublished:
            "Hanya anggota ruang kerja ini yang boleh membuka halaman ini yang dapat membacanya.",
          open: "Semua orang yang memiliki tautan dapat membaca halaman ini tanpa masuk.",
          switchedOff:
            "Hanya anggota yang dapat membaca halaman ini. Halaman ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun selama berbagi ke publik dinonaktifkan untuk instalasi. Tautan berfungsi lagi setelah administrator mengaktifkannya.",
          closed:
            "Hanya anggota yang dapat membaca halaman ini. Halaman ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun: sejak itu, halaman ini atau halaman di atasnya dijadikan pribadi atau terbatas, proyek atau foldernya dijadikan pribadi atau terbatas, atau pemiliknya keluar dari ruang kerja. Menerbitkannya lagi membuat tautan baru.",
        },
        confirmPublish: {
          title: "Terbitkan halaman ini?",
          public:
            "Semua orang yang memiliki tautan dapat membaca judul, teks, dan berkas di dalam teks tanpa masuk. Tautan dapat diteruskan kepada orang lain.",
          lasting: "Setiap perubahan berikutnya pada halaman langsung menjadi publik.",
          private:
            "Halaman di bawahnya, komentar, dan versi sebelumnya tetap pribadi. Orang, halaman, dan item kerja yang disebut dalam teks hanya tampil sebagai tidak tersedia.",
        },
        confirmWithdraw: {
          title: "Tarik halaman ini?",
          effect:
            "Tautan langsung berhenti berfungsi untuk seterusnya. Anggota tetap dapat menggunakan halaman ini. Jika Anda menerbitkannya lagi, halaman ini mendapat tautan baru.",
        },
        obstacles: {
          archived:
            "Proyek halaman ini diarsipkan. Tidak ada yang dapat diterbitkan dari dalamnya.",
          noPermission:
            "Peran Anda tidak mengizinkan Anda menerbitkan halaman di sini. Tanyakan kepada orang yang mengelola proyek ini.",
          notOwner: (name: string) =>
            `Siapa yang dapat membuka halaman ini ditentukan oleh halaman ${name}, yang pribadi atau terbatas. Hanya pemilik halaman itu yang dapat menerbitkan.`,
          notOwnerOfThis:
            "Halaman ini pribadi atau terbatas, jadi hanya pemiliknya yang dapat menerbitkannya.",
          notOwnerOfClosed:
            "Siapa yang dapat membuka halaman ini ditentukan oleh halaman pribadi atau terbatas di atasnya yang tidak dapat Anda buka. Hanya pemilik halaman itu yang dapat menerbitkan.",
        },
      },
      view: {
        detail: "Biarkan orang tanpa akun membaca item kerja di tampilan ini melalui tautan.",
        audience: "Siapa yang sekarang dapat membacanya",
        donePublish:
          "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat membacanya.",
        audiences: {
          unpublished:
            "Hanya anggota ruang kerja ini yang menemukan tampilan ini yang dapat membacanya.",
          open: "Semua orang yang memiliki tautan dapat membaca tampilan ini tanpa masuk.",
          switchedOff:
            "Hanya anggota yang dapat membaca tampilan ini. Tampilan ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun selama berbagi ke publik dinonaktifkan untuk instalasi. Tautan berfungsi lagi setelah administrator mengaktifkannya.",
          closed:
            "Hanya anggota yang dapat membaca tampilan ini. Tampilan ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun: sejak itu, seseorang yang tidak boleh menerbitkannya mengubah tampilan ini, tampilan ini memakai sesuatu yang tidak dapat menjadi publik, bidang khusus yang ditampilkannya dihapus, atau proyek atau foldernya dijadikan pribadi atau terbatas. Menerbitkannya lagi membuat tautan baru.",
        },
        confirmPublish: {
          title: "Terbitkan tampilan ini?",
          public:
            "Semua orang yang memiliki tautan dapat membaca nama tampilan dan item kerja yang ditemukannya tanpa masuk. Tautan dapat diteruskan kepada orang lain.",
          lasting:
            "Item kerja yang ditemukan tampilan ini nanti langsung menjadi publik, begitu pula setiap perubahan berikutnya pada apa yang dilihat pembaca.",
          private:
            "Tempat terbatas di bawahnya, tampilan lain, serta kunci, deskripsi, komentar, berkas, dan orang pada item kerja tetap pribadi.",
        },
        confirmWithdraw: {
          title: "Tarik tampilan ini?",
          effect:
            "Tautan langsung berhenti berfungsi untuk seterusnya. Anggota tetap dapat menggunakan tampilan ini. Jika Anda menerbitkannya lagi, tampilan ini mendapat tautan baru.",
        },
      },
      form: {
        detail: "Biarkan orang tanpa akun mengirim permintaan dengan formulir ini melalui tautan.",
        audience: "Siapa yang sekarang dapat memakainya",
        donePublish:
          "Sudah diterbitkan. Semua orang yang memiliki tautan sekarang dapat mengirim permintaan.",
        audiences: {
          unpublished:
            "Hanya anggota ruang kerja ini yang boleh mengirim permintaan di proyek ini yang dapat memakai formulir ini.",
          open: "Semua orang yang memiliki tautan dapat mengirim permintaan dengan formulir ini tanpa masuk.",
          switchedOff:
            "Hanya anggota yang dapat memakai formulir ini. Formulir ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun selama berbagi ke publik dinonaktifkan untuk instalasi. Tautan berfungsi lagi setelah administrator mengaktifkannya.",
          closed:
            "Publik tidak dapat memakai formulir ini. Formulir ini diterbitkan, tetapi tautannya tidak dapat dibuka siapa pun: sejak itu, formulir atau proyeknya diarsipkan, daftarnya tidak lagi tersedia, proyeknya dijadikan pribadi, bidang khusus yang ditanyakannya berubah, atau seseorang yang tidak boleh menerbitkannya mengubah formulir ini. Tautan berfungsi lagi setelah hal itu dibatalkan. Menerbitkannya lagi membuat tautan baru.",
        },
        confirmPublish: {
          title: "Terbitkan formulir ini?",
          public:
            "Semua orang yang memiliki tautan dapat mengirim permintaan tanpa masuk. Tautan dapat diteruskan kepada orang lain.",
          lasting:
            "Setiap perubahan pada formulir yang nanti dibuat oleh orang yang boleh menerbitkannya langsung menjadi publik.",
          private:
            "Proyek, daftar, dan semua permintaan tetap pribadi. Tidak ada yang dapat membuka permintaannya lagi, jadi Anda tidak dapat membalasnya di sini. Tanyakan alamat dalam sebuah pertanyaan jika Anda memerlukannya.",
        },
        confirmWithdraw: {
          title: "Tarik formulir ini?",
          effect:
            "Tautan langsung berhenti berfungsi untuk seterusnya, juga bagi orang yang sedang mengisi formulir. Permintaan yang sudah masuk tetap ada, dan anggota tetap dapat memakai formulir ini. Jika Anda menerbitkannya lagi, formulir ini mendapat tautan baru.",
        },
      },
    },
    reading: {
      loading: "Memuat",
      notFound: {
        title: "Tidak ada yang dapat dibaca di sini",
        detail:
          "Tautannya mungkin tidak lengkap atau sudah tidak berlaku. Minta tautan baru kepada orang yang mengirimkannya.",
      },
      rateLimited: {
        title: "Terlalu banyak permintaan",
        detail: "Terlalu banyak yang dibuka dari jaringan Anda. Tunggu satu menit, lalu coba lagi.",
      },
      unreachable: {
        title: "Server tidak dapat dihubungi",
        detail: "Periksa koneksi Anda, lalu coba lagi.",
      },
      page: { label: "Teks halaman", empty: "Halaman ini belum memiliki teks." },
      view: {
        empty: "Sekarang tidak ada item kerja di sini.",
        board: "Kolom papan",
        table: "Item kerja",
        allShown: (name: string) =>
          name ? `Semua dari ${name} sudah ditampilkan.` : "Semuanya sudah ditampilkan.",
      },
    },
  },
});
