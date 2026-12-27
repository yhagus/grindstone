/** The folders and lists of the projects: the tree in the navigation, their pages and their dialogs. */
export const treeMessages = defineMessages({
  en: {
    /** Also stand in for the name of something that the user may not know. */
    kinds: { project: "Project", folder: "Folder", list: "List" },
    loading: "Loading the folders and lists",
    navigation: {
      title: "Project tree",
      loading: "Loading the projects",
      empty: "There are no projects here that you can open.",
      emptyBranch: "Nothing here that you can open",
      expand: (name: string) => `Expand ${name}`,
      collapse: (name: string) => `Collapse ${name}`,
    },
    actions: {
      createFolder: "New folder",
      createList: "New list",
      rename: "Rename",
      move: "Move",
    },
    contents: {
      title: "Folders and lists",
      empty: "There are no folders or lists here that you can open.",
      pathOnly: "You can open only something inside. The project tree leads there.",
    },
    list: {
      emptyTitle: "No work items yet",
      emptyDetail:
        "Lists cannot hold work items yet. They will appear here once that is available. The address of this list stays the same, also when the list moves.",
    },
    unavailable: {
      folder: "This folder is not available",
      list: "This list is not available",
      detail:
        "The address may be wrong, or it may be closed to you. Ask somebody who manages the project for access.",
      backToProjects: "Go to the projects",
    },
    name: "Name",
    create: {
      folder: "New folder",
      list: "New list",
      detail: (container: string) => `It becomes the last item in ${container}.`,
      submit: "Create",
      submitting: "Creating",
      done: (name: string) => `${name} is created.`,
    },
    rename: {
      title: (name: string) => `Rename ${name}`,
      detail: "Links keep working after this.",
      submit: "Save",
      submitting: "Saving",
      done: (name: string) => `The name is now ${name}.`,
      changedMeanwhile: (name: string) =>
        `Nothing is saved yet, because somebody changed this in the meantime. Its name is now “${name}”. Check your name, then save again.`,
    },
    move: {
      title: (name: string) => `Move ${name}`,
      access: {
        folder:
          "Access follows the new place: people who can open that place can then open this folder too, and others may lose it. Roles given in this folder itself stay. Links keep working.",
        list: "Access follows the new place: people who can open that place can then open this list too, and others may lose it. Links keep working.",
      },
      destination: "Move to",
      root: (project: string) => `${project} (top level)`,
      position: "Position",
      keep: "Where it is now",
      before: {
        folder: (name: string) => `Before the folder ${name}`,
        list: (name: string) => `Before the list ${name}`,
      },
      end: "At the end",
      submit: "Move",
      submitting: "Moving",
      done: (name: string, destination: string) => `${name} is now in ${destination}.`,
      changedMeanwhile:
        "Nothing was moved, because somebody changed the tree in the meantime. The choices now show the current state. Check them, then move again.",
    },
    errors: {
      nameInvalid: "Enter a name of up to 200 characters.",
      destinationGone:
        "Nothing was moved. The folder that you chose is gone or closed to you. Choose another place.",
      containerGone:
        "Nothing was created. The folder that this should go into is gone or closed to you.",
      intoDescendant:
        "Nothing was moved. A folder cannot go into itself or into a folder below it. Choose another place.",
      outsideProject:
        "Nothing was moved. Folders and lists stay in their project. Choose a place in the same one.",
      forbidden:
        "Nothing was changed. You no longer have permission for this. Ask somebody who manages the project for access.",
      goneTitle: "Not available any more",
      gone: "This is gone or closed to you now.",
    },
  },
  id: {
    kinds: { project: "Proyek", folder: "Folder", list: "Daftar" },
    loading: "Memuat folder dan daftar",
    navigation: {
      title: "Struktur proyek",
      loading: "Memuat proyek",
      empty: "Tidak ada proyek yang dapat Anda buka di sini.",
      emptyBranch: "Tidak ada yang dapat Anda buka di sini",
      expand: (name: string) => `Bentangkan ${name}`,
      collapse: (name: string) => `Ciutkan ${name}`,
    },
    actions: {
      createFolder: "Folder baru",
      createList: "Daftar baru",
      rename: "Ganti nama",
      move: "Pindahkan",
    },
    contents: {
      title: "Folder dan daftar",
      empty: "Tidak ada folder atau daftar yang dapat Anda buka di sini.",
      pathOnly: "Anda hanya dapat membuka sesuatu di dalamnya. Struktur proyek mengarah ke sana.",
    },
    list: {
      emptyTitle: "Belum ada item kerja",
      emptyDetail:
        "Daftar belum dapat memuat item kerja. Item kerja akan muncul di sini begitu tersedia. Alamat daftar ini tetap sama, juga ketika daftar dipindahkan.",
    },
    unavailable: {
      folder: "Folder ini tidak tersedia",
      list: "Daftar ini tidak tersedia",
      detail:
        "Alamatnya mungkin salah, atau tertutup bagi Anda. Minta akses kepada orang yang mengelola proyeknya.",
      backToProjects: "Ke daftar proyek",
    },
    name: "Nama",
    create: {
      folder: "Folder baru",
      list: "Daftar baru",
      detail: (container: string) => `Letaknya paling akhir di ${container}.`,
      submit: "Buat",
      submitting: "Membuat",
      done: (name: string) => `${name} sudah dibuat.`,
    },
    rename: {
      title: (name: string) => `Ganti nama ${name}`,
      detail: "Tautan tetap berfungsi setelah ini.",
      submit: "Simpan",
      submitting: "Menyimpan",
      done: (name: string) => `Namanya sekarang ${name}.`,
      changedMeanwhile: (name: string) =>
        `Belum ada yang disimpan, karena seseorang sudah mengubahnya sementara itu. Namanya sekarang “${name}”. Periksa nama Anda, lalu simpan lagi.`,
    },
    move: {
      title: (name: string) => `Pindahkan ${name}`,
      access: {
        folder:
          "Akses mengikuti tempat yang baru: orang yang dapat membuka tempat itu lalu dapat membuka folder ini juga, dan orang lain mungkin kehilangan aksesnya. Peran yang diberikan di folder ini sendiri tetap ada. Tautan tetap berfungsi.",
        list: "Akses mengikuti tempat yang baru: orang yang dapat membuka tempat itu lalu dapat membuka daftar ini juga, dan orang lain mungkin kehilangan aksesnya. Tautan tetap berfungsi.",
      },
      destination: "Pindahkan ke",
      root: (project: string) => `${project} (tingkat teratas)`,
      position: "Posisi",
      keep: "Tempatnya sekarang",
      before: {
        folder: (name: string) => `Sebelum folder ${name}`,
        list: (name: string) => `Sebelum daftar ${name}`,
      },
      end: "Paling akhir",
      submit: "Pindahkan",
      submitting: "Memindahkan",
      done: (name: string, destination: string) => `${name} sekarang berada di ${destination}.`,
      changedMeanwhile:
        "Tidak ada yang dipindahkan, karena seseorang sudah mengubah strukturnya sementara itu. Pilihannya sekarang menampilkan keadaan terbaru. Periksa dahulu, lalu pindahkan lagi.",
    },
    errors: {
      nameInvalid: "Masukkan nama sepanjang paling banyak 200 karakter.",
      destinationGone:
        "Tidak ada yang dipindahkan. Folder yang Anda pilih sudah tidak ada atau tertutup bagi Anda. Pilih tempat lain.",
      containerGone:
        "Tidak ada yang dibuat. Folder tujuannya sudah tidak ada atau tertutup bagi Anda.",
      intoDescendant:
        "Tidak ada yang dipindahkan. Folder tidak dapat masuk ke dalam dirinya sendiri atau folder di bawahnya. Pilih tempat lain.",
      outsideProject:
        "Tidak ada yang dipindahkan. Folder dan daftar tetap berada di proyeknya. Pilih tempat di proyek yang sama.",
      forbidden:
        "Tidak ada yang diubah. Anda tidak lagi memiliki izin untuk ini. Minta akses kepada orang yang mengelola proyeknya.",
      goneTitle: "Tidak tersedia lagi",
      gone: "Data ini sekarang sudah tidak ada atau tertutup bagi Anda.",
    },
  },
});
