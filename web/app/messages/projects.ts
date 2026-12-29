/** The projects of a workspace: the list, creation, the overview, the settings and the members. */
export const projectMessages = defineMessages({
  en: {
    loading: "Loading the project",
    navigation: "Project pages",
    nobody: "Nobody",
    unknownPerson: "Unknown person",
    personLoading: "Loading the name",
    archived: (date: string) => `Archived on ${date}`,
    archive: {
      title: (date: string) => `This project was archived on ${date}`,
      detail:
        "It stays readable and is not on the way to deletion. Nothing in it can change until it is unarchived, except who has access to the project and its folders. Who can open a page stays as it is. It can still be deleted.",
    },
    visibilities: { workspace: "Open to the workspace", private: "Private" },
    list: {
      title: "Projects",
      detail: (workspace: string) => `The projects in ${workspace} that you can open.`,
      filter: "Show",
      filters: { active: "Active", archived: "Archived" },
      empty: {
        active: "There are no projects here that you can open.",
        archived: "There are no archived projects that you can open.",
      },
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 200 characters.",
      identifier: "Identifier",
      identifierHint: "A short name for links and for the keys of work items, such as ATL.",
      identifierInvalid: "Use 2 to 10 letters and digits that start with a letter, such as ATL.",
      identifierTaken:
        "Another project in this workspace has or had this identifier. Choose another one.",
      description: "Description (optional)",
      descriptionInvalid: "Enter a description of up to 2,000 characters.",
      timeZone: "Time zone",
      timeZoneInvalid: "The server does not know this time zone. Choose another one.",
      lead: "Lead",
      defaultAssignee: "Default assignee",
      defaultAssigneeHint: "The person who gets new work items unless somebody else is chosen.",
      visibility: "Who can see the project",
      visibilityHint:
        "An open project can be seen by everybody whose roles in the workspace allow it. A private project can only be seen by people with a role in the project itself. Roles in the workspace do not count there, not even those of the owner.",
      workflow: "Default workflow",
      workflowHint:
        "Every list in the project uses it, except those with a workflow of their own. Without a default, the other lists have no statuses.",
      noWorkflow: "No workflow",
      workflowGone: "This workflow no longer exists. Choose another one.",
      personOutsidePrivate:
        "This person has no role in the project itself, so they cannot see it while it is private. Give them a role on the Members page first, or choose somebody else.",
      personWithoutAccess:
        "This person cannot see the project, because their roles do not allow it or they lost their Staff access. Give them a role on the Members page first, or choose somebody else.",
    },
    create: {
      title: "Create a project",
      detail: (workspace: string) =>
        `A project in ${workspace} starts with one list. You become its lead and can change everything later.`,
      firstList: "General",
      submit: "Create project",
      submitting: "Creating project",
      withoutAccess:
        "Your roles let you create a project but not see what is in it. Ask somebody who manages roles in this workspace for access.",
      privateNotPermitted:
        "You cannot create a private project, because only those who assign roles in the whole workspace can do that.",
      notPermitted:
        "You do not have permission to create projects in this workspace. Ask somebody who manages its roles for access.",
    },
    unavailable: {
      title: "This project is not available",
      detail:
        "The address may be wrong, or the project may be closed to you. Ask somebody who manages the project for a role in it.",
      backToList: "Back to the projects",
    },
    overview: {
      title: "Overview",
      details: "Details",
      features: "Features",
      noFeatures: "None are here yet. They appear as they become available.",
    },
    settings: {
      title: "Settings",
      titleOf: (project: string) => `Settings of ${project}`,
      detail: (project: string) => `How ${project} is set up for everybody in it.`,
      loading: "Loading the settings",
      notPermitted: "You do not have permission to change the settings of this project.",
      archived: "The settings cannot change while the project is archived.",
      lifecycle: "Archive and delete",
      lifecycleDetail:
        "An archived project stays readable for as long as you like and can be unarchived at any time. A deleted one goes to the Trash, where it can be restored for a limited time.",
      general: "General",
      identifierHint:
        "Links with the former identifier keep working after a change. It stays reserved for this project.",
      people: "People",
      peopleDetail: "Neither of them gets any permission from this.",
      workflow: "Workflow",
      access: "Access",
      visibilityNotPermitted: "Only those who assign roles in this project can change this.",
      closing:
        "Once you save, only people with a role in the project itself can see it. If you have none, you keep the roles that count for you here now. The lead and the default assignee need a role in the project before.",
      features: "Features",
      featuresDetail:
        "Members see the enabled features in this order. You can already arrange those that arrive later.",
      featureOrder: "Order in the project",
      enabled: "Enabled",
      useFeature: (feature: string) => `Enabled: ${feature}`,
      arrivesLater: "Arrives later",
      timeTracking: "Time tracking",
      timeTrackingDetail:
        "People can record the time that they spend on the work items of this project, with a timer or by hand.",
      trackTime: "Track time in this project",
      endingTimeTracking:
        "Once you save, timers that run in this project pause and nobody can record new time. What is recorded stays, and can still be corrected.",
      submit: "Save changes",
      submitting: "Saving changes",
      discard: "Discard changes",
      unsaved: "There are unsaved changes.",
      saved: "The changes are saved.",
      changedMeanwhile:
        "Somebody changed this project in the meantime, so nothing is saved yet. The form now shows the current settings with your changes on top. Check them, then save again.",
      openingExceeds:
        "Nothing was changed. Opening the project would give people permissions here that your own roles in it do not contain. Ask somebody with more permissions in this project to open it.",
    },
    members: {
      title: "Members",
      titleOf: (project: string) => `Members of ${project}`,
      detail: (project: string) => `Who holds roles in ${project} itself.`,
      replacement:
        "A role here replaces all roles that the person has in the workspace, for everything in this project. It can therefore permit more or less than before. Their other projects stay as they are.",
      others: {
        workspace:
          "People without a role here can still see the project if their roles in the workspace allow it.",
        private:
          "The project is private. People without a role here cannot see it, unless they have one in a folder inside.",
      },
      notPermitted: "You do not have permission to assign roles in this project.",
    },
  },
  id: {
    loading: "Memuat proyek",
    navigation: "Halaman proyek",
    nobody: "Tidak ada",
    unknownPerson: "Orang tidak dikenal",
    personLoading: "Memuat nama",
    archived: (date: string) => `Diarsipkan pada ${date}`,
    archive: {
      title: (date: string) => `Proyek ini diarsipkan pada ${date}`,
      detail:
        "Proyek ini tetap dapat dibaca dan tidak sedang menuju penghapusan. Isinya tidak dapat diubah sampai pengarsipannya dibatalkan, kecuali siapa yang memiliki akses ke proyek dan foldernya. Siapa yang dapat membuka sebuah halaman tidak berubah. Proyek ini tetap dapat dihapus.",
    },
    visibilities: { workspace: "Terbuka untuk ruang kerja", private: "Privat" },
    list: {
      title: "Proyek",
      detail: (workspace: string) => `Proyek di ${workspace} yang dapat Anda buka.`,
      filter: "Tampilkan",
      filters: { active: "Aktif", archived: "Diarsipkan" },
      empty: {
        active: "Tidak ada proyek yang dapat Anda buka di sini.",
        archived: "Tidak ada proyek terarsip yang dapat Anda buka.",
      },
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 200 karakter.",
      identifier: "Kode proyek",
      identifierHint: "Nama singkat untuk tautan dan kode item kerja, misalnya ATL.",
      identifierInvalid:
        "Gunakan 2 sampai 10 huruf dan angka yang diawali dengan huruf, misalnya ATL.",
      identifierTaken:
        "Kode ini sedang atau pernah dipakai proyek lain di ruang kerja ini. Pilih kode lain.",
      description: "Deskripsi (opsional)",
      descriptionInvalid: "Masukkan deskripsi sepanjang paling banyak 2.000 karakter.",
      timeZone: "Zona waktu",
      timeZoneInvalid: "Server tidak mengenal zona waktu ini. Pilih zona waktu lain.",
      lead: "Penanggung jawab",
      defaultAssignee: "Penerima tugas bawaan",
      defaultAssigneeHint: "Orang yang menerima item kerja baru jika tidak ada orang lain dipilih.",
      visibility: "Siapa yang dapat melihat proyek",
      visibilityHint:
        "Proyek terbuka dapat dilihat semua orang yang perannya di ruang kerja mengizinkannya. Proyek privat hanya dapat dilihat orang yang memiliki peran di proyek itu sendiri. Peran di ruang kerja tidak berlaku di sana, termasuk peran pemiliknya.",
      workflow: "Alur kerja bawaan",
      workflowHint:
        "Semua daftar di proyek memakainya, kecuali yang memiliki alur kerja sendiri. Tanpa alur kerja bawaan, daftar lainnya tidak memiliki status.",
      noWorkflow: "Tanpa alur kerja",
      workflowGone: "Alur kerja ini sudah tidak ada. Pilih yang lain.",
      personOutsidePrivate:
        "Orang ini tidak memiliki peran di proyek itu sendiri, jadi tidak dapat melihatnya selama proyek privat. Beri dahulu peran di halaman Anggota, atau pilih orang lain.",
      personWithoutAccess:
        "Orang ini tidak dapat melihat proyek, karena perannya tidak mengizinkannya atau akses Stafnya hilang. Beri dahulu peran di halaman Anggota, atau pilih orang lain.",
    },
    create: {
      title: "Buat proyek baru",
      detail: (workspace: string) =>
        `Proyek di ${workspace} dimulai dengan satu daftar. Anda menjadi penanggung jawabnya dan dapat mengubah semuanya nanti.`,
      firstList: "Umum",
      submit: "Buat proyek",
      submitting: "Membuat proyek",
      withoutAccess:
        "Peran Anda mengizinkan Anda membuat proyek, tetapi tidak melihat isinya. Minta akses kepada orang yang mengelola peran di ruang kerja ini.",
      privateNotPermitted:
        "Anda tidak dapat membuat proyek privat, karena hanya orang yang memberikan peran di seluruh ruang kerja yang dapat melakukannya.",
      notPermitted:
        "Anda tidak memiliki izin untuk membuat proyek di ruang kerja ini. Minta akses kepada orang yang mengelola perannya.",
    },
    unavailable: {
      title: "Proyek ini tidak tersedia",
      detail:
        "Alamatnya mungkin salah, atau proyek ini tertutup bagi Anda. Minta peran di proyek itu kepada orang yang mengelolanya.",
      backToList: "Kembali ke daftar proyek",
    },
    overview: {
      title: "Ikhtisar",
      details: "Rincian",
      features: "Fitur",
      noFeatures: "Belum ada fitur di sini. Fitur akan muncul begitu tersedia.",
    },
    settings: {
      title: "Pengaturan",
      titleOf: (project: string) => `Pengaturan ${project}`,
      detail: (project: string) => `Bagaimana ${project} diatur untuk semua orang di dalamnya.`,
      loading: "Memuat pengaturan",
      notPermitted: "Anda tidak memiliki izin untuk mengubah pengaturan proyek ini.",
      archived: "Pengaturan tidak dapat diubah selama proyek diarsipkan.",
      lifecycle: "Arsipkan dan hapus",
      lifecycleDetail:
        "Proyek terarsip tetap dapat dibaca selama Anda mau, dan pengarsipannya dapat dibatalkan kapan saja. Proyek yang dihapus masuk ke Sampah dan dapat dipulihkan dari sana selama waktu terbatas.",
      general: "Umum",
      identifierHint:
        "Tautan dengan kode sebelumnya tetap berfungsi setelah perubahan. Kode itu tetap dicadangkan untuk proyek ini.",
      people: "Orang",
      peopleDetail: "Keduanya tidak mendapat izin apa pun dari pilihan ini.",
      workflow: "Alur kerja",
      access: "Akses",
      visibilityNotPermitted:
        "Hanya orang yang memberikan peran di proyek ini yang dapat mengubahnya.",
      closing:
        "Setelah disimpan, hanya orang yang memiliki peran di proyek itu sendiri yang dapat melihatnya. Jika Anda belum memilikinya, peran yang sekarang berlaku bagi Anda di sini tetap Anda pegang. Penanggung jawab dan penerima tugas bawaan harus memiliki peran di proyek ini terlebih dahulu.",
      features: "Fitur",
      featuresDetail:
        "Anggota melihat fitur yang aktif dalam urutan ini. Fitur yang baru akan hadir sudah dapat Anda atur.",
      featureOrder: "Urutan di proyek",
      enabled: "Aktif",
      useFeature: (feature: string) => `Aktif: ${feature}`,
      arrivesLater: "Hadir nanti",
      timeTracking: "Pencatatan waktu",
      timeTrackingDetail:
        "Orang dapat mencatat waktu yang mereka habiskan untuk item kerja di proyek ini, dengan pengatur waktu atau secara manual.",
      trackTime: "Catat waktu di proyek ini",
      endingTimeTracking:
        "Setelah disimpan, pengatur waktu yang berjalan di proyek ini dijeda dan tidak ada yang dapat mencatat waktu baru. Waktu yang sudah tercatat tetap ada dan masih dapat dikoreksi.",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      discard: "Buang perubahan",
      unsaved: "Ada perubahan yang belum disimpan.",
      saved: "Perubahan sudah disimpan.",
      changedMeanwhile:
        "Seseorang sudah mengubah proyek ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan pengaturan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      openingExceeds:
        "Tidak ada yang diubah. Membuka proyek ini akan memberi orang izin di sini yang tidak ada dalam peran Anda sendiri di proyek ini. Minta orang yang memiliki izin lebih banyak di proyek ini untuk membukanya.",
    },
    members: {
      title: "Anggota",
      titleOf: (project: string) => `Anggota ${project}`,
      detail: (project: string) => `Siapa yang memegang peran di ${project} itu sendiri.`,
      replacement:
        "Peran di sini menggantikan semua peran orang itu di ruang kerja, untuk semua hal di proyek ini. Karena itu izinnya dapat menjadi lebih banyak atau lebih sedikit. Proyek lainnya tidak berubah.",
      others: {
        workspace:
          "Orang tanpa peran di sini tetap dapat melihat proyek jika perannya di ruang kerja mengizinkannya.",
        private:
          "Proyek ini privat. Orang tanpa peran di sini tidak dapat melihatnya, kecuali memiliki peran di sebuah folder di dalamnya.",
      },
      notPermitted: "Anda tidak memiliki izin untuk memberikan peran di proyek ini.",
    },
  },
});
