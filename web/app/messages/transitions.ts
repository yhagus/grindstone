/** The transitions of a workflow: the designer, the matrix of their grants, a role and a list. */
export const transitionMessages = defineMessages({
  en: {
    title: "Transitions",
    detail:
      "A transition lets work go from one status to another, in one direction. The way back needs a transition of its own.",
    or: "or",
    notAllowed: "Not allowed",
    /** For whoever may not read the workflows. */
    unnamed: (count: number) => (count === 1 ? "A transition" : `${count} transitions`),
    pages: {
      navigation: "Workflow pages",
      designer: "Designer",
      permissions: "Permissions",
    },
    drawing: {
      label: "Drawing of the statuses and transitions. The list of transitions says the same.",
      sides:
        "Transitions to a later status run on the right, those to an earlier one on the left. The arrow points at the new status.",
      draw: "Drag from one status to another to add a transition. With a finger, start at the round handle. Escape cancels. The form below does the same.",
    },
    create: {
      title: "Add a transition",
      from: "From",
      to: "To",
      choose: "Choose a status",
      submit: "Add transition",
      submitting: "Adding the transition",
      incomplete: "Choose both statuses first.",
      tooFewStatuses: "A transition needs two statuses. Add another status first.",
      added: (transition: string) => `${transition} is added. Nobody may use it yet.`,
      exists: (transition: string) => `${transition} exists already. It is selected below.`,
      existsNow:
        "Nothing was added, because this transition exists already. Look for it in the list of transitions.",
      statusGone:
        "Nothing was added. One of the two statuses no longer exists. Choose another one.",
      full: "Nothing was added. This workflow has 1,000 transitions, which is the most it can have. Delete one first.",
      changedMeanwhile:
        "Somebody changed this workflow in the meantime, so the transition is not added yet. The page now shows the current workflow, and the form still has your choice. Check it, then add the transition again.",
    },
    list: {
      title: "All transitions",
      empty: "This workflow has no transitions, so nobody can change the status of its work yet.",
      nobody: "Nobody may use it yet",
      roles: (roles: string) => `Roles: ${roles}`,
      selected: "Selected",
      unsaved: "Unsaved requirements",
    },
    selected: {
      close: "Close",
      roles: "Who may use it",
      loading: "Loading the roles",
      notPermitted: "You do not have permission to see which roles have this transition.",
      nobody: "Nobody may use this transition yet. A new transition starts without any role.",
      askManager: "Somebody who manages the roles of this workspace has to give it to a role.",
      openPermissions: "Choose the roles in the permissions",
      seePermissions: "See it in the permissions",
    },
    remove: {
      submit: "Delete transition",
      question: (transition: string, roles: string) =>
        `Delete ${transition}? These roles lose it: ${roles}. Adding it again later does not give it back to them.`,
      questionUnused: (transition: string) => `Delete ${transition}? No role has it.`,
      questionUnknown: (transition: string) =>
        `Delete ${transition}? Every role that has it loses it. Adding it again later does not give it back.`,
      done: (transition: string) => `${transition} is deleted.`,
    },
    matrix: {
      title: "Who may change the status",
      titleOf: (workflow: string) => `Permissions of ${workflow}`,
      detail: (workflow: string) =>
        `Which role may use which transition of ${workflow}. Editing the work in any other way needs permissions of its own.`,
      limit:
        "You can only give a transition that one of your own roles has, with the same limits. That applies to the owner too.",
      readOnly: "You can see these permissions but not change them.",
      notPermitted: "You do not have permission to see which roles have these transitions.",
      loading: "Loading the permissions",
      noTransitions: "This workflow has no transitions yet. Add one in the designer first.",
      openDesigner: "Open the designer",
      noRoles: "This workspace has no roles.",
      filters: "What to show",
      role: "Role",
      everyRole: "Every role",
      from: "From",
      to: "To",
      everyStatus: "Every status",
      noResults: "No transition matches your choice.",
      transition: "Transition",
      table: "Roles and transitions",
      cell: (role: string, transition: string) => `${role}: ${transition}`,
      edited: "Not saved yet",
      storedNow: (value: string) => `Stored now: ${value}`,
      showMore: (count: number) => `Show ${count} more`,
      shown: (shown: number, total: number) => `${shown} of ${total} transitions`,
      bulk: {
        title: "Set several at once",
        hint: "This changes everything that your choice above matches. Choose one role for all its transitions, or both statuses for one transition in every role.",
        conditions: "Applies to",
        submit: (count: number) => (count === 1 ? "Set 1 permission" : `Set ${count} permissions`),
        done: (count: number) =>
          count === 1
            ? "1 permission is different now. It is not saved yet."
            : `${count} permissions are different now. They are not saved yet.`,
        same: "Everything there was set this way already.",
      },
      submit: "Save changes",
      submitting: "Saving changes",
      discard: "Discard my changes",
      saved: "The changes are saved.",
      unsaved: (count: number) => (count === 1 ? "1 unsaved change." : `${count} unsaved changes.`),
      tooMany: (count: number, most: number) =>
        `You have ${count} changes, and at most ${most} can be saved at once. Take some back, save, and make them after that.`,
      changedMeanwhile:
        "Somebody changed these permissions in the meantime, so nothing is saved yet. The page now shows the current ones with your changes on top. Check them, then save again.",
      gone: "Nothing was saved, because a role or transition was deleted in the meantime. The page now shows the current ones, with the rest of your changes. Check them, then save again.",
      roleFull:
        "Nothing was saved. A role can have at most 1,000 grants, and one of them would have more.",
      delegationExceeded:
        "Nothing was saved. You can only give a transition that one of your own roles already has, with the same limits. Ask somebody whose role has it, or the owner of the workspace.",
      delegationExceededOwner:
        "Nothing was saved. The owner too can only pass on a transition that one of their own roles already has. First give it to a role that you hold yourself, and save only that. Then give it to other roles. If you hold no role, assign yourself one on the page Members.",
    },
    ofRole: {
      detail: "Each transition is given by itself. The way back is another one.",
      count: (count: number) => (count === 1 ? "1 transition" : `${count} transitions`),
      none: "This role cannot change any status.",
      appliesTo: (transition: string) => `Applies to: ${transition}`,
      remove: "Remove",
      add: "Add a transition",
      workflow: "Workflow",
      chooseWorkflow: "Choose a workflow",
      transition: "Transition",
      chooseTransition: "Choose a transition",
      conditions: "Applies to",
      submit: "Add",
      incomplete: "Choose a workflow and a transition first.",
      nothingLeft: "This role has every transition of this workflow already.",
      noTransitions: "This workflow has no transitions yet.",
      noWorkflows: "This workspace has no workflows yet.",
      loading: "Loading the workflows",
      namesFailed: "The names of the transitions could not be loaded.",
    },
    ofList: {
      title: "Status changes you may make here",
      none: "You may not change any status in this list.",
      noTransitions: "This workflow has no transitions yet, so nobody can change a status here.",
    },
  },
  id: {
    title: "Transisi",
    detail:
      "Transisi memungkinkan pekerjaan berpindah dari satu status ke status lain, dalam satu arah. Arah sebaliknya memerlukan transisi sendiri.",
    or: "atau",
    notAllowed: "Tidak diizinkan",
    unnamed: (count: number) => (count === 1 ? "Sebuah transisi" : `${count} transisi`),
    pages: {
      navigation: "Halaman alur kerja",
      designer: "Perancang",
      permissions: "Izin",
    },
    drawing: {
      label: "Gambar status dan transisi. Daftar transisi memuat hal yang sama.",
      sides:
        "Transisi ke status berikutnya berada di kanan, dan yang ke status sebelumnya di kiri. Panah menunjuk ke status yang baru.",
      draw: "Seret dari satu status ke status lain untuk menambah transisi. Dengan jari, mulailah dari pegangan bulat. Escape membatalkan. Formulir di bawah melakukan hal yang sama.",
    },
    create: {
      title: "Tambah transisi baru",
      from: "Dari",
      to: "Ke",
      choose: "Pilih status",
      submit: "Tambah transisi",
      submitting: "Menambah transisi",
      incomplete: "Pilih kedua status terlebih dahulu.",
      tooFewStatuses: "Transisi memerlukan dua status. Tambahkan status lain terlebih dahulu.",
      added: (transition: string) =>
        `${transition} sudah ditambahkan. Belum ada yang boleh memakainya.`,
      exists: (transition: string) => `${transition} sudah ada. Transisi itu dipilih di bawah.`,
      existsNow:
        "Tidak ada yang ditambahkan, karena transisi ini sudah ada. Cari transisi itu di daftar transisi.",
      statusGone:
        "Tidak ada yang ditambahkan. Salah satu dari kedua status sudah tidak ada. Pilih yang lain.",
      full: "Tidak ada yang ditambahkan. Alur kerja ini memiliki 1.000 transisi, yaitu jumlah terbanyak yang dimungkinkan. Hapus salah satu terlebih dahulu.",
      changedMeanwhile:
        "Seseorang sudah mengubah alur kerja ini sementara itu, jadi transisi belum ditambahkan. Halaman sekarang menampilkan alur kerja terbaru, dan pilihan Anda masih ada di formulir. Periksa dahulu, lalu tambahkan lagi.",
    },
    list: {
      title: "Semua transisi",
      empty:
        "Alur kerja ini tidak memiliki transisi, jadi belum ada yang dapat mengubah status pekerjaannya.",
      nobody: "Belum ada yang boleh memakainya",
      roles: (roles: string) => `Peran: ${roles}`,
      selected: "Dipilih",
      unsaved: "Persyaratan belum disimpan",
    },
    selected: {
      close: "Tutup",
      roles: "Siapa yang boleh memakainya",
      loading: "Memuat peran",
      notPermitted: "Anda tidak memiliki izin untuk melihat peran yang memiliki transisi ini.",
      nobody:
        "Belum ada yang boleh memakai transisi ini. Transisi baru dimulai tanpa peran apa pun.",
      askManager:
        "Orang yang mengelola peran ruang kerja ini harus memberikannya kepada sebuah peran.",
      openPermissions: "Pilih perannya di halaman izin",
      seePermissions: "Lihat di halaman izin",
    },
    remove: {
      submit: "Hapus transisi",
      question: (transition: string, roles: string) =>
        `Hapus ${transition}? Peran berikut kehilangan transisi ini: ${roles}. Menambahkannya lagi nanti tidak mengembalikannya kepada peran itu.`,
      questionUnused: (transition: string) =>
        `Hapus ${transition}? Tidak ada peran yang memilikinya.`,
      questionUnknown: (transition: string) =>
        `Hapus ${transition}? Setiap peran yang memilikinya kehilangan transisi ini. Menambahkannya lagi nanti tidak mengembalikannya.`,
      done: (transition: string) => `${transition} sudah dihapus.`,
    },
    matrix: {
      title: "Siapa yang boleh mengubah status",
      titleOf: (workflow: string) => `Izin ${workflow}`,
      detail: (workflow: string) =>
        `Peran mana yang boleh memakai transisi mana di ${workflow}. Mengubah pekerjaan dengan cara lain memerlukan izin tersendiri.`,
      limit:
        "Anda hanya dapat memberikan transisi yang dimiliki salah satu peran Anda sendiri, dengan batasan yang sama. Ini juga berlaku bagi pemilik ruang kerja.",
      readOnly: "Anda dapat melihat izin ini, tetapi tidak dapat mengubahnya.",
      notPermitted: "Anda tidak memiliki izin untuk melihat peran yang memiliki transisi ini.",
      loading: "Memuat izin",
      noTransitions:
        "Alur kerja ini belum memiliki transisi. Tambahkan dahulu di halaman perancang.",
      openDesigner: "Buka perancang",
      noRoles: "Ruang kerja ini tidak memiliki peran.",
      filters: "Yang ditampilkan",
      role: "Peran",
      everyRole: "Semua peran",
      from: "Dari",
      to: "Ke",
      everyStatus: "Semua status",
      noResults: "Tidak ada transisi yang cocok dengan pilihan Anda.",
      transition: "Transisi",
      table: "Peran dan transisi",
      cell: (role: string, transition: string) => `${role}: ${transition}`,
      edited: "Belum disimpan",
      storedNow: (value: string) => `Tersimpan sekarang: ${value}`,
      showMore: (count: number) => `Tampilkan ${count} lagi`,
      shown: (shown: number, total: number) => `${shown} dari ${total} transisi`,
      bulk: {
        title: "Atur beberapa sekaligus",
        hint: "Ini mengubah semua yang cocok dengan pilihan Anda di atas. Pilih satu peran untuk semua transisinya, atau kedua status untuk satu transisi di semua peran.",
        conditions: "Berlaku untuk",
        submit: (count: number) => `Atur ${count} izin`,
        done: (count: number) => `${count} izin sekarang berbeda dan belum disimpan.`,
        same: "Semuanya sudah diatur seperti ini.",
      },
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      discard: "Buang perubahan saya",
      saved: "Perubahan sudah disimpan.",
      unsaved: (count: number) => `${count} perubahan belum disimpan.`,
      tooMany: (count: number, most: number) =>
        `Anda memiliki ${count} perubahan, dan paling banyak ${most} dapat disimpan sekaligus. Batalkan sebagian, simpan, lalu lakukan sisanya setelah itu.`,
      changedMeanwhile:
        "Seseorang sudah mengubah izin ini sementara itu, jadi belum ada yang disimpan. Halaman sekarang menampilkan izin terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      gone: "Tidak ada yang disimpan, karena sebuah peran atau transisi sudah dihapus sementara itu. Halaman sekarang menampilkan keadaan terbaru dengan sisa perubahan Anda. Periksa dahulu, lalu simpan lagi.",
      roleFull:
        "Tidak ada yang disimpan. Sebuah peran dapat memiliki paling banyak 1.000 pemberian izin, dan salah satunya akan melebihi itu.",
      delegationExceeded:
        "Tidak ada yang disimpan. Anda hanya dapat memberikan transisi yang sudah dimiliki salah satu peran Anda sendiri, dengan batasan yang sama. Mintalah kepada orang yang perannya memiliki transisi itu, atau kepada pemilik ruang kerja.",
      delegationExceededOwner:
        "Tidak ada yang disimpan. Pemilik ruang kerja pun hanya dapat meneruskan transisi yang sudah dimiliki salah satu perannya sendiri. Berikan dahulu kepada peran yang Anda miliki sendiri, dan simpan hanya itu. Setelah itu, berikan kepada peran lain. Jika Anda tidak memiliki peran, berikan satu kepada diri Anda di halaman Anggota.",
    },
    ofRole: {
      detail: "Setiap transisi diberikan sendiri-sendiri. Arah sebaliknya adalah transisi lain.",
      count: (count: number) => `${count} transisi`,
      none: "Peran ini tidak dapat mengubah status apa pun.",
      appliesTo: (transition: string) => `Berlaku untuk: ${transition}`,
      remove: "Hapus",
      add: "Tambah transisi",
      workflow: "Alur kerja",
      chooseWorkflow: "Pilih alur kerja",
      transition: "Transisi",
      chooseTransition: "Pilih transisi",
      conditions: "Berlaku untuk",
      submit: "Tambah",
      incomplete: "Pilih alur kerja dan transisi terlebih dahulu.",
      nothingLeft: "Peran ini sudah memiliki semua transisi alur kerja ini.",
      noTransitions: "Alur kerja ini belum memiliki transisi.",
      noWorkflows: "Ruang kerja ini belum memiliki alur kerja.",
      loading: "Memuat alur kerja",
      namesFailed: "Nama transisi tidak dapat dimuat.",
    },
    ofList: {
      title: "Perubahan status yang boleh Anda lakukan di sini",
      none: "Anda tidak boleh mengubah status apa pun di daftar ini.",
      noTransitions:
        "Alur kerja ini belum memiliki transisi, jadi belum ada yang dapat mengubah status di sini.",
    },
  },
});
