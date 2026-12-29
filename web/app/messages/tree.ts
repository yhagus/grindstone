/** The folders, lists and pages of the projects: the tree in the navigation, their pages and their dialogs. */
export const treeMessages = defineMessages({
  en: {
    /** Also stand in for the name of something that the user may not know. */
    kinds: {
      project: "Project",
      folder: "Folder",
      list: "List",
      page: "Page",
      work_item: "Work item",
    },
    /** Stand in for the name of a place where roles count, within a sentence. */
    closed: { project: "a project you cannot open", folder: "a folder you cannot open" },
    /** The same while nobody knows yet whether the user can open it. */
    unnamed: { project: "a project", folder: "a folder" },
    /** Said about what is closed to some who can open what holds it. */
    marks: {
      project: "Private",
      folder: "Restricted",
      privatePage: "Private",
      restrictedPage: "Restricted",
    },
    loading: "Loading the folders, lists and pages",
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
      createPage: "New page",
      createSubpage: "New page below",
      rename: "Rename",
      changeIcon: "Change icon",
      chooseWorkflow: "Choose workflow",
      move: "Move",
      moveUp: "Move up",
      moveDown: "Move down",
      share: "Share",
      restrict: "Restrict access",
      unrestrict: "Lift restriction",
      archive: "Archive",
      unarchive: "Unarchive",
      trash: "Move to Trash",
      createIn: (name: string) => `Create in ${name}`,
      more: (name: string) => `More actions for ${name}`,
    },
    contents: {
      title: "Folders, lists and pages",
      empty: "There are no folders, lists or pages here that you can open.",
      subpages: "Pages below",
      noSubpages: "There are no pages below this one that you can open.",
      pathOnly: "You can open only something inside. The project tree leads there.",
    },
    unavailable: {
      folder: "This folder is not available",
      list: "This list is not available",
      page: "This page is not available",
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
    icon: {
      field: "Icon",
      default: "Default icon",
      title: (name: string) => `Change the icon of ${name}`,
      detail: "Everybody who can open it sees this icon.",
      submit: "Save",
      submitting: "Saving",
      done: (name: string) => `The icon of ${name} is changed.`,
      changedMeanwhile:
        "Nothing is saved yet, because somebody changed this in the meantime. Check your choice, then save again.",
    },
    workflow: {
      field: "Workflow",
      title: (name: string) => `Choose the workflow of ${name}`,
      detail:
        "The workflow decides which statuses the work in this list can have. A workflow of its own stays when the default of the project changes.",
      /** `workflow` is the default of the project. */
      follow: (workflow: string) => `Follow the project, now ${workflow}`,
      followNone: "Follow the project, now without a workflow",
      followUnknown: "Follow the project",
      gone: "This workflow no longer exists. Choose another one.",
      submit: "Save",
      submitting: "Saving",
      done: (name: string) => `The choice of a workflow for ${name} is saved.`,
      changedMeanwhile:
        "Nothing is saved yet, because somebody changed this list in the meantime. Check your choice, then save again.",
    },
    move: {
      title: (name: string) => `Move ${name}`,
      access: {
        page: "A page that follows the place it is in gets the readers of the new place, and others may lose it. A private or restricted page keeps its readers. Everything below goes along. Links keep working.",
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
        page: (name: string) => `Before the page ${name}`,
      },
      end: "At the end",
      submit: "Move",
      submitting: "Moving",
      done: (name: string, destination: string) => `${name} is now in ${destination}.`,
      placed: (name: string, place: number, count: number, destination: string) =>
        `${name} is now ${place} of ${count} in ${destination}.`,
      changedMeanwhile:
        "Nothing was moved, because somebody changed the tree in the meantime. The choices now show the current state. Check them, then move again.",
    },
    share: {
      title: (name: string) => `Share ${name}`,
      detail:
        "A role here replaces everything that the person inherits in this folder, for all that is in it. It can therefore permit more or less than before. Everything outside the folder stays as it is.",
      guests:
        "Guests who have a role only here see this branch: the folder and what is in it, and nothing else of the project. Restricted folders inside stay closed to them.",
      others: {
        open: "People without a role here can still open the folder if a role they have above it allows that.",
        restricted:
          "This folder is restricted. People without a role here cannot open it, unless they have one in a folder inside.",
      },
      notPermitted:
        "You no longer have permission to share this folder. Ask somebody who manages the project for access.",
    },
    restrict: {
      title: (name: string) => `Restrict access to ${name}`,
      detail:
        "Only people with a role in this folder itself can then open it and what is in it. Everybody who only inherits access loses it at once, also the owner of the workspace. Roles in folders inside stay.",
      own: "You do not lock yourself out: if you have no role in this folder yet, you receive the roles that count for you here now.",
      submit: "Restrict access",
      submitting: "Restricting access",
      done: (name: string) => `${name} is now restricted.`,
      changedMeanwhile:
        "Nothing was changed, because somebody changed this folder in the meantime. Check whether you still want to restrict it, then confirm again.",
      exceeds:
        "Nothing was changed. Restricting this folder would give more than your own roles in it contain. Ask somebody with more permissions here to do it.",
    },
    unrestrict: {
      title: (name: string) => `Lift the restriction of ${name}`,
      detail:
        "People can then open this folder again with the roles that they have above it: in a folder around it, in the project or in the workspace.",
      own: "Roles in this folder itself stay, also yours. They keep replacing what these people would inherit.",
      submit: "Lift restriction",
      submitting: "Lifting restriction",
      done: (name: string) => `${name} is no longer restricted.`,
      changedMeanwhile:
        "Nothing was changed, because somebody changed this folder in the meantime. Check whether you still want to lift the restriction, then confirm again.",
      exceeds:
        "Nothing was changed. Without the restriction, people would get permissions here that your own roles in this folder do not contain. Ask somebody with more permissions in this folder to lift it.",
    },
    archive: {
      title: (name: string) => `Archive ${name}`,
      detail:
        "The project stays readable at the same addresses and is not on the way to deletion. It leaves the sidebar, and you find it among the archived projects.",
      effect:
        "Nothing in it can change until somebody unarchives it, except who has access to the project and its folders. It can still be deleted.",
      submit: "Archive",
      submitting: "Archiving",
      done: (name: string) => `${name} is now archived.`,
      changedMeanwhile:
        "Nothing was changed, because somebody changed this project in the meantime. Check whether you still want to archive it, then confirm again.",
    },
    unarchive: {
      title: (name: string) => `Unarchive ${name}`,
      detail: "The project returns to the sidebar of everybody who can open it.",
      effect: "It can then change again, with the same roles as before.",
      submit: "Unarchive",
      submitting: "Unarchiving",
      done: (name: string) => `${name} is no longer archived.`,
      changedMeanwhile:
        "Nothing was changed, because somebody changed this project in the meantime. Check whether you still want to unarchive it, then confirm again.",
    },
    trash: {
      title: (name: string) => `Move ${name} to the Trash`,
      detail: {
        project: "Nobody can open the project then, until somebody restores it.",
        folder: "Nobody can open the folder then, until somebody restores it.",
        list: "Nobody can open the list then, until somebody restores it.",
        page: "Nobody can open the page then, until somebody restores it.",
      },
      /** What goes along, as far as the user sees it. */
      contents: (folders: number, lists: number, pages: number) => {
        const folderCount = folders === 1 ? "1 folder" : `${folders} folders`;
        const listCount = lists === 1 ? "1 list" : `${lists} lists`;
        const pageCount = pages === 1 ? "1 page" : `${pages} pages`;
        return `Everything in it goes along: ${folderCount}, ${listCount} and ${pageCount} that you can see, and also what is in it that you cannot see.`;
      },
      /** The same for a page. */
      subpages: (pages: number) => {
        const pageCount = pages === 1 ? "1 page" : `${pages} pages`;
        return `Everything below it goes along: ${pageCount}. If a page below it is closed to you, or you may not delete it, nothing goes to the Trash.`;
      },
      noSubpagesSeen:
        "You see no page below it. If there is one that is closed to you, nothing goes to the Trash.",
      nothingSeen:
        "Everything in it goes along. You see nothing in it, but there may be something that is closed to you.",
      until: (date: string) =>
        `It can be restored from the Trash until ${date}, by the current setting of this workspace. After that it is deleted for good.`,
      untilLoading: "Checking how long it can be restored",
      untilUnknown:
        "It can be restored from the Trash for a limited time. How long could not be loaded just now.",
      submit: "Move to Trash",
      submitting: "Moving to the Trash",
      done: (name: string) => `${name} is in the Trash.`,
    },
    notice: {
      notMoved: (name: string) => `${name} was not moved`,
      droppedMoves: (names: string) =>
        `What you moved after it was not moved either: ${names}. Move that again if it is still needed.`,
      notRefreshed: "The project tree could not be refreshed",
      notRefreshedDetail:
        "The change is saved, but the server could not be reached after it. What you see may still be the former state.",
      notRenamed: (name: string) => `${name} was not renamed`,
      changedMeanwhile:
        "Somebody changed the tree in the meantime. It now shows the current order. Move it again if that is still needed.",
      projectLost: (name: string) => `You no longer have access to ${name}`,
      projectLostDetail:
        "Nothing was moved. Ask somebody who manages the project for access if you still need it.",
      notSent: "Not everything was moved",
      notSentDetail: (names: string) =>
        `You left this workspace before it was their turn: ${names}. Move that again if it is still needed.`,
      pinsRefused: "Your favorites are not complete",
      pinsRefusedDetail:
        "What you added last is not among them, because something in it is gone or closed to you now. Your other changes stay. Add again what you still need.",
      favoritesFull: "Your favorites are full",
      favoritesFullDetail: (most: number) =>
        `You can have up to ${most} favorites. Remove one, then add this again.`,
    },
    errors: {
      nameInvalid: "Enter a name of up to 200 characters.",
      destinationGone:
        "Nothing was moved. The place that you chose is gone or closed to you. Choose another one.",
      containerGone:
        "Nothing was created. The place that this should go into is gone or closed to you.",
      intoDescendant:
        "Nothing was moved. Nothing can go into itself or into something below it. Choose another place.",
      outsideProject:
        "Nothing was moved. Folders and lists stay in their project. Choose a place in the same one.",
      exceeds:
        "Nothing was moved. At the new place, people would get permissions for this page that you do not hold yourself. Choose another place, or ask somebody with more permissions.",
      moveForbidden:
        "Nothing was moved. You lack a permission for it, or for the new place. When other people could open a page there, or some no longer could, only somebody who may share it can move it.",
      forbidden:
        "Nothing was changed. You no longer have permission for this. Ask somebody who manages the project for access.",
      goneTitle: "Not available any more",
      gone: "This is gone or closed to you now.",
    },
  },
  id: {
    kinds: {
      project: "Proyek",
      folder: "Folder",
      list: "Daftar",
      page: "Halaman",
      work_item: "Item kerja",
    },
    closed: {
      project: "proyek yang tidak dapat Anda buka",
      folder: "folder yang tidak dapat Anda buka",
    },
    unnamed: { project: "sebuah proyek", folder: "sebuah folder" },
    marks: {
      project: "Privat",
      folder: "Terbatas",
      privatePage: "Privat",
      restrictedPage: "Terbatas",
    },
    loading: "Memuat folder, daftar, dan halaman",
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
      createPage: "Halaman baru",
      createSubpage: "Halaman baru di bawahnya",
      rename: "Ganti nama",
      changeIcon: "Ganti ikon",
      chooseWorkflow: "Pilih alur kerja",
      move: "Pindahkan",
      moveUp: "Naikkan",
      moveDown: "Turunkan",
      share: "Bagikan",
      restrict: "Batasi akses",
      unrestrict: "Cabut pembatasan",
      archive: "Arsipkan",
      unarchive: "Batalkan pengarsipan",
      trash: "Pindahkan ke Sampah",
      createIn: (name: string) => `Buat di ${name}`,
      more: (name: string) => `Tindakan lain untuk ${name}`,
    },
    contents: {
      title: "Folder, daftar, dan halaman",
      empty: "Tidak ada folder, daftar, atau halaman yang dapat Anda buka di sini.",
      subpages: "Halaman di bawahnya",
      noSubpages: "Tidak ada halaman di bawahnya yang dapat Anda buka.",
      pathOnly: "Anda hanya dapat membuka sesuatu di dalamnya. Struktur proyek mengarah ke sana.",
    },
    unavailable: {
      folder: "Folder ini tidak tersedia",
      list: "Daftar ini tidak tersedia",
      page: "Halaman ini tidak tersedia",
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
    icon: {
      field: "Ikon",
      default: "Ikon bawaan",
      title: (name: string) => `Ganti ikon ${name}`,
      detail: "Semua orang yang dapat membukanya melihat ikon ini.",
      submit: "Simpan",
      submitting: "Menyimpan",
      done: (name: string) => `Ikon ${name} sudah diganti.`,
      changedMeanwhile:
        "Belum ada yang disimpan, karena seseorang sudah mengubahnya sementara itu. Periksa pilihan Anda, lalu simpan lagi.",
    },
    workflow: {
      field: "Alur kerja",
      title: (name: string) => `Pilih alur kerja ${name}`,
      detail:
        "Alur kerja menentukan status yang dapat dimiliki pekerjaan di daftar ini. Alur kerja milik daftar sendiri tetap berlaku ketika bawaan proyek berubah.",
      follow: (workflow: string) => `Ikuti proyek, sekarang ${workflow}`,
      followNone: "Ikuti proyek, sekarang tanpa alur kerja",
      followUnknown: "Ikuti proyek",
      gone: "Alur kerja ini sudah tidak ada. Pilih yang lain.",
      submit: "Simpan",
      submitting: "Menyimpan",
      done: (name: string) => `Pilihan alur kerja untuk ${name} sudah disimpan.`,
      changedMeanwhile:
        "Belum ada yang disimpan, karena seseorang sudah mengubah daftar ini sementara itu. Periksa pilihan Anda, lalu simpan lagi.",
    },
    move: {
      title: (name: string) => `Pindahkan ${name}`,
      access: {
        page: "Halaman yang mengikuti tempatnya mendapat pembaca tempat yang baru, dan orang lain mungkin kehilangan aksesnya. Halaman privat atau terbatas tetap memiliki pembacanya. Semua yang di bawahnya ikut. Tautan tetap berfungsi.",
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
        page: (name: string) => `Sebelum halaman ${name}`,
      },
      end: "Paling akhir",
      submit: "Pindahkan",
      submitting: "Memindahkan",
      done: (name: string, destination: string) => `${name} sekarang berada di ${destination}.`,
      placed: (name: string, place: number, count: number, destination: string) =>
        `${name} sekarang ke-${place} dari ${count} di ${destination}.`,
      changedMeanwhile:
        "Tidak ada yang dipindahkan, karena seseorang sudah mengubah strukturnya sementara itu. Pilihannya sekarang menampilkan keadaan terbaru. Periksa dahulu, lalu pindahkan lagi.",
    },
    share: {
      title: (name: string) => `Bagikan ${name}`,
      detail:
        "Peran di sini menggantikan semua yang diwarisi orang itu di folder ini, untuk semua isinya. Karena itu izinnya dapat menjadi lebih banyak atau lebih sedikit. Semua hal di luar folder tidak berubah.",
      guests:
        "Tamu yang hanya memiliki peran di sini melihat cabang ini saja: folder ini dan isinya, tanpa bagian lain dari proyek. Folder terbatas di dalamnya tetap tertutup baginya.",
      others: {
        open: "Orang tanpa peran di sini tetap dapat membuka folder ini jika perannya di atas folder mengizinkannya.",
        restricted:
          "Folder ini terbatas. Orang tanpa peran di sini tidak dapat membukanya, kecuali memiliki peran di sebuah folder di dalamnya.",
      },
      notPermitted:
        "Anda tidak lagi memiliki izin untuk membagikan folder ini. Minta akses kepada orang yang mengelola proyeknya.",
    },
    restrict: {
      title: (name: string) => `Batasi akses ke ${name}`,
      detail:
        "Setelah ini, hanya orang yang memiliki peran di folder ini sendiri yang dapat membukanya beserta isinya. Semua orang yang hanya mewarisi akses langsung kehilangan aksesnya, termasuk pemilik ruang kerja. Peran di folder di dalamnya tetap ada.",
      own: "Akses Anda sendiri tidak hilang: jika belum memiliki peran di folder ini, Anda menerima peran yang sekarang berlaku bagi Anda di sini.",
      submit: "Batasi akses",
      submitting: "Membatasi akses",
      done: (name: string) => `${name} sekarang terbatas.`,
      changedMeanwhile:
        "Tidak ada yang diubah, karena seseorang sudah mengubah folder ini sementara itu. Periksa apakah Anda masih ingin membatasinya, lalu konfirmasi lagi.",
      exceeds:
        "Tidak ada yang diubah. Membatasi folder ini akan memberikan lebih dari isi peran Anda sendiri di dalamnya. Minta orang yang memiliki izin lebih banyak di sini untuk melakukannya.",
    },
    unrestrict: {
      title: (name: string) => `Cabut pembatasan ${name}`,
      detail:
        "Setelah ini, orang dapat membuka folder ini lagi dengan peran yang dimiliki di atasnya: di folder yang memuatnya, di proyek, atau di ruang kerja.",
      own: "Peran di folder ini sendiri tetap ada, termasuk peran Anda. Peran itu tetap menggantikan yang akan diwarisi pemegangnya.",
      submit: "Cabut pembatasan",
      submitting: "Mencabut pembatasan",
      done: (name: string) => `${name} tidak lagi terbatas.`,
      changedMeanwhile:
        "Tidak ada yang diubah, karena seseorang sudah mengubah folder ini sementara itu. Periksa apakah Anda masih ingin mencabut pembatasannya, lalu konfirmasi lagi.",
      exceeds:
        "Tidak ada yang diubah. Tanpa pembatasan, orang akan mendapat izin di sini yang tidak ada dalam peran Anda sendiri di folder ini. Minta orang yang memiliki izin lebih banyak di folder ini untuk mencabutnya.",
    },
    archive: {
      title: (name: string) => `Arsipkan ${name}`,
      detail:
        "Proyek tetap dapat dibaca di alamat yang sama dan tidak sedang menuju penghapusan. Proyek keluar dari bilah sisi, dan Anda menemukannya di antara proyek terarsip.",
      effect:
        "Isinya tidak dapat diubah sampai seseorang membatalkan pengarsipannya, kecuali siapa yang memiliki akses ke proyek dan foldernya. Proyek tetap dapat dihapus.",
      submit: "Arsipkan",
      submitting: "Mengarsipkan",
      done: (name: string) => `${name} sekarang diarsipkan.`,
      changedMeanwhile:
        "Tidak ada yang diubah, karena seseorang sudah mengubah proyek ini sementara itu. Periksa apakah Anda masih ingin mengarsipkannya, lalu konfirmasi lagi.",
    },
    unarchive: {
      title: (name: string) => `Batalkan pengarsipan ${name}`,
      detail: "Proyek kembali ke bilah sisi semua orang yang dapat membukanya.",
      effect: "Setelah itu isinya dapat diubah lagi, dengan peran yang sama seperti sebelumnya.",
      submit: "Batalkan pengarsipan",
      submitting: "Membatalkan pengarsipan",
      done: (name: string) => `${name} tidak lagi diarsipkan.`,
      changedMeanwhile:
        "Tidak ada yang diubah, karena seseorang sudah mengubah proyek ini sementara itu. Periksa apakah Anda masih ingin membatalkan pengarsipannya, lalu konfirmasi lagi.",
    },
    trash: {
      title: (name: string) => `Pindahkan ${name} ke Sampah`,
      detail: {
        project:
          "Setelah ini tidak ada yang dapat membuka proyek ini, sampai seseorang memulihkannya.",
        folder:
          "Setelah ini tidak ada yang dapat membuka folder ini, sampai seseorang memulihkannya.",
        list: "Setelah ini tidak ada yang dapat membuka daftar ini, sampai seseorang memulihkannya.",
        page: "Setelah ini tidak ada yang dapat membuka halaman ini, sampai seseorang memulihkannya.",
      },
      contents: (folders: number, lists: number, pages: number) =>
        `Semua isinya ikut: ${folders} folder, ${lists} daftar, dan ${pages} halaman yang dapat Anda lihat, dan juga isi yang tidak dapat Anda lihat.`,
      subpages: (pages: number) =>
        `Semua yang di bawahnya ikut: ${pages} halaman. Jika ada halaman di bawahnya yang tertutup bagi Anda atau tidak boleh Anda hapus, tidak ada yang dipindahkan ke Sampah.`,
      noSubpagesSeen:
        "Anda tidak melihat halaman di bawahnya. Jika ada yang tertutup bagi Anda, tidak ada yang dipindahkan ke Sampah.",
      nothingSeen:
        "Semua isinya ikut. Anda tidak melihat apa pun di dalamnya, tetapi mungkin ada yang tertutup bagi Anda.",
      until: (date: string) =>
        `Ini dapat dipulihkan dari Sampah sampai ${date}, menurut pengaturan ruang kerja saat ini. Setelah itu dihapus secara permanen.`,
      untilLoading: "Memeriksa berapa lama ini dapat dipulihkan",
      untilUnknown:
        "Ini dapat dipulihkan dari Sampah selama waktu terbatas. Lamanya tidak dapat dimuat saat ini.",
      submit: "Pindahkan ke Sampah",
      submitting: "Memindahkan ke Sampah",
      done: (name: string) => `${name} ada di Sampah.`,
    },
    notice: {
      notMoved: (name: string) => `${name} tidak dipindahkan`,
      droppedMoves: (names: string) =>
        `Yang Anda pindahkan setelahnya juga tidak dipindahkan: ${names}. Pindahkan lagi jika masih perlu.`,
      notRefreshed: "Struktur proyek tidak dapat dimuat ulang",
      notRefreshedDetail:
        "Perubahannya sudah disimpan, tetapi server tidak dapat dihubungi setelah itu. Yang Anda lihat mungkin masih keadaan sebelumnya.",
      notRenamed: (name: string) => `Nama ${name} tidak diganti`,
      changedMeanwhile:
        "Seseorang sudah mengubah strukturnya sementara itu. Sekarang urutan terbaru yang ditampilkan. Pindahkan lagi jika masih perlu.",
      projectLost: (name: string) => `Anda tidak lagi memiliki akses ke ${name}`,
      projectLostDetail:
        "Tidak ada yang dipindahkan. Minta akses kepada orang yang mengelola proyeknya jika Anda masih membutuhkannya.",
      notSent: "Tidak semuanya dipindahkan",
      notSentDetail: (names: string) =>
        `Anda meninggalkan ruang kerja ini sebelum gilirannya: ${names}. Pindahkan lagi jika masih perlu.`,
      pinsRefused: "Favorit Anda tidak lengkap",
      pinsRefusedDetail:
        "Yang terakhir Anda tambahkan tidak masuk, karena ada yang sekarang sudah tidak ada atau tertutup bagi Anda. Perubahan lainnya tetap berlaku. Tambahkan lagi yang masih Anda perlukan.",
      favoritesFull: "Favorit Anda sudah penuh",
      favoritesFullDetail: (most: number) =>
        `Anda dapat memiliki paling banyak ${most} favorit. Hapus salah satu, lalu tambahkan lagi.`,
    },
    errors: {
      nameInvalid: "Masukkan nama sepanjang paling banyak 200 karakter.",
      destinationGone:
        "Tidak ada yang dipindahkan. Tempat yang Anda pilih sudah tidak ada atau tertutup bagi Anda. Pilih tempat lain.",
      containerGone:
        "Tidak ada yang dibuat. Tempat tujuannya sudah tidak ada atau tertutup bagi Anda.",
      intoDescendant:
        "Tidak ada yang dipindahkan. Tidak ada yang dapat masuk ke dalam dirinya sendiri atau ke sesuatu di bawahnya. Pilih tempat lain.",
      outsideProject:
        "Tidak ada yang dipindahkan. Folder dan daftar tetap berada di proyeknya. Pilih tempat di proyek yang sama.",
      exceeds:
        "Tidak ada yang dipindahkan. Di tempat yang baru, orang akan mendapat izin untuk halaman ini yang tidak Anda miliki sendiri. Pilih tempat lain, atau minta orang yang memiliki izin lebih banyak.",
      moveForbidden:
        "Tidak ada yang dipindahkan. Anda tidak memiliki izin untuk ini, atau untuk tempat yang baru. Jika di sana orang lain dapat membuka sebuah halaman, atau sebagian orang tidak lagi dapat membukanya, hanya orang yang boleh membagikannya yang dapat memindahkannya.",
      forbidden:
        "Tidak ada yang diubah. Anda tidak lagi memiliki izin untuk ini. Minta akses kepada orang yang mengelola proyeknya.",
      goneTitle: "Tidak tersedia lagi",
      gone: "Data ini sekarang sudah tidak ada atau tertutup bagi Anda.",
    },
  },
});
