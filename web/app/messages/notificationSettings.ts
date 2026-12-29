/** The page where members choose for each workspace how they hear of events. */
export const notificationSettingsMessages = defineMessages({
  en: {
    title: "Notification settings",
    detail: (workspace: string) =>
      `How you hear of events in ${workspace}. Nobody else sees these choices.`,
    loading: "Loading your notification settings",
    events: {
      assignments: { name: "Assignments", detail: "Somebody assigns work or a comment to you." },
      mentions: { name: "Mentions", detail: "Somebody mentions you in a comment or description." },
      replies: { name: "Replies", detail: "Somebody replies in one of your threads." },
      status_changes: {
        name: "Status changes",
        detail: "Work that you follow gets another status.",
      },
      due_dates: { name: "Approaching due dates", detail: "Your work is due today or tomorrow." },
      approvals: {
        name: "Approvals",
        detail:
          "Somebody asks for your review, your request is decided, or a change ends an approval that you were part of.",
      },
      followed_items: {
        name: "Other updates",
        detail: "Anything else changes in work you follow.",
      },
    },
    channels: {
      inbox: "Inbox",
      email: "Email",
      push: "Browser push",
      emailOptions: { off: "Off", immediate: "Immediately", daily: "In the daily digest" },
      /** How a choice reads as a text. */
      emailImmediate: "email immediately",
      emailDaily: "email in the daily digest",
      pushImmediate: "browser push",
      muted: "Muted",
      inboxNeeded: "The other channels carry only what is in the inbox.",
      noneOffered:
        "This installation offers neither email nor browser push, so everything arrives in the inbox.",
      noEmail: "This installation does not send notifications by email.",
      noPush: "This installation does not offer browser push.",
    },
    workspace: {
      title: "Whole workspace",
      detail: "These choices count in every project without choices of its own.",
      submit: "Save settings",
      submitting: "Saving settings",
      discard: "Discard changes",
      unsaved: "Your changes are not saved yet.",
      saved: "Your settings are saved.",
    },
    changedMeanwhile:
      "These settings changed elsewhere in the meantime. The form shows the current state with your changes on top. Check it, then save.",
    timing: {
      title: "Times",
      quiet: "Quiet hours",
      quietDetail:
        "Email and browser push wait until these hours are over, and so does the daily digest. The inbox fills as always.",
      from: "From",
      until: "Until",
      quietInvalid: "Enter two different times.",
      digestHour: "Daily digest at",
      zone: (zone: string) => `Times are in the time zone ${zone}.`,
      nextZone: (zone: string) => `When you save here, they move to that of this device, ${zone}.`,
    },
    projects: {
      title: "Projects with their own choices",
      detail: "Choose differently for one project. Everything else follows the whole workspace.",
      none: "No project has choices of its own.",
      add: "Project",
      choose: "Choose a project",
      submitAdd: "Add project",
      own: "Only for this project",
      inherited: (choice: string) => `Same as the workspace: ${choice}`,
      change: "Choose for this project",
      inherit: "Use the workspace choice",
      submit: "Save project",
      submitting: "Saving project",
      discard: "Discard changes",
      unsaved: "The choices for this project are not saved yet.",
      saved: "The choices for this project are saved.",
      remove: "Remove",
      removed: (project: string) => `${project} follows the whole workspace again.`,
      removedMeanwhile:
        "The choices for this project were removed elsewhere in the meantime. The form keeps only what you changed. Save it to choose for this project again, or discard it.",
    },
    push: {
      title: "Browser push in this browser",
      detail:
        "Each browser asks once whether it may show notifications. It then gets them also while Grindstone is closed.",
      on: "This browser shows your notifications until you sign out. It starts again when you sign in here.",
      off: "This browser does not show your notifications.",
      nothingChosen: "No event is set to browser push yet, so nothing arrives. Choose some above.",
      turnOn: "Turn on in this browser",
      turningOn: "Turning on",
      turnOff: "Turn off in this browser",
      turningOff: "Turning off",
      unsupported:
        "This browser cannot show push notifications here. That needs a secure address (https) and a browser that supports them.",
      denied:
        "This browser blocks notifications from this address. Allow them in its settings for this site, then turn push on here.",
      dismissed:
        "Nothing was turned on, because the question of the browser stayed without an answer. You can turn push on again whenever you like.",
      serviceUnreachable:
        "The push service of this browser did not answer, so nothing was turned on. Check your connection and try again.",
      unavailable: "This installation no longer offers browser push.",
    },
  },
  id: {
    title: "Pengaturan notifikasi",
    detail: (workspace: string) =>
      `Cara Anda menerima kabar di ${workspace}. Pilihan ini tidak terlihat oleh orang lain.`,
    loading: "Memuat pengaturan notifikasi Anda",
    events: {
      assignments: {
        name: "Penugasan",
        detail: "Seseorang menugaskan pekerjaan atau komentar kepada Anda.",
      },
      mentions: {
        name: "Sebutan",
        detail: "Seseorang menyebut Anda dalam komentar atau deskripsi.",
      },
      replies: { name: "Balasan", detail: "Seseorang membalas di salah satu utas Anda." },
      status_changes: {
        name: "Perubahan status",
        detail: "Status pekerjaan yang Anda ikuti berubah.",
      },
      due_dates: {
        name: "Tenggat yang mendekat",
        detail: "Pekerjaan Anda jatuh tempo hari ini atau besok.",
      },
      approvals: {
        name: "Persetujuan",
        detail:
          "Seseorang meminta tinjauan Anda, permintaan Anda diputuskan, atau suatu perubahan mengakhiri persetujuan yang melibatkan Anda.",
      },
      followed_items: {
        name: "Pembaruan lainnya",
        detail: "Hal lain berubah pada pekerjaan yang Anda ikuti.",
      },
    },
    channels: {
      inbox: "Kotak masuk",
      email: "Email",
      push: "Push peramban",
      emailOptions: { off: "Nonaktif", immediate: "Langsung", daily: "Dalam ringkasan harian" },
      emailImmediate: "email langsung",
      emailDaily: "email dalam ringkasan harian",
      pushImmediate: "push peramban",
      muted: "Dibisukan",
      inboxNeeded: "Saluran lain hanya membawa yang ada di kotak masuk.",
      noneOffered:
        "Instalasi ini tidak menyediakan email maupun push peramban, jadi semuanya tiba di kotak masuk.",
      noEmail: "Instalasi ini tidak mengirim notifikasi lewat email.",
      noPush: "Instalasi ini tidak menyediakan push peramban.",
    },
    workspace: {
      title: "Seluruh ruang kerja",
      detail: "Pilihan ini berlaku di setiap proyek yang tidak memiliki pilihan sendiri.",
      submit: "Simpan pengaturan",
      submitting: "Menyimpan pengaturan",
      discard: "Buang perubahan",
      unsaved: "Perubahan Anda belum disimpan.",
      saved: "Pengaturan Anda sudah disimpan.",
    },
    changedMeanwhile:
      "Pengaturan ini sudah berubah di tempat lain. Formulir menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan.",
    timing: {
      title: "Waktu",
      quiet: "Jam tenang",
      quietDetail:
        "Email dan push peramban menunggu sampai jam ini berakhir, begitu juga ringkasan harian. Kotak masuk tetap terisi.",
      from: "Dari",
      until: "Sampai",
      quietInvalid: "Masukkan dua waktu yang berbeda.",
      digestHour: "Ringkasan harian pukul",
      zone: (zone: string) => `Waktu memakai zona waktu ${zone}.`,
      nextZone: (zone: string) =>
        `Jika Anda menyimpan di sini, waktu beralih ke zona waktu perangkat ini, ${zone}.`,
    },
    projects: {
      title: "Proyek dengan pilihan sendiri",
      detail: "Buat pilihan lain untuk satu proyek. Selebihnya mengikuti seluruh ruang kerja.",
      none: "Belum ada proyek dengan pilihan sendiri.",
      add: "Proyek",
      choose: "Pilih proyek",
      submitAdd: "Tambahkan proyek",
      own: "Hanya untuk proyek ini",
      inherited: (choice: string) => `Sama dengan ruang kerja: ${choice}`,
      change: "Pilih untuk proyek ini",
      inherit: "Pakai pilihan ruang kerja",
      submit: "Simpan proyek",
      submitting: "Menyimpan proyek",
      discard: "Buang perubahan",
      unsaved: "Pilihan untuk proyek ini belum disimpan.",
      saved: "Pilihan untuk proyek ini sudah disimpan.",
      remove: "Hapus",
      removed: (project: string) => `${project} kembali mengikuti seluruh ruang kerja.`,
      removedMeanwhile:
        "Pilihan untuk proyek ini sudah dihapus di tempat lain. Formulir hanya menyimpan perubahan Anda. Simpan untuk membuat pilihan lagi bagi proyek ini, atau buang perubahannya.",
    },
    push: {
      title: "Push peramban di peramban ini",
      detail:
        "Setiap peramban bertanya sekali apakah boleh menampilkan notifikasi. Setelah itu, notifikasi tiba juga saat Grindstone ditutup.",
      on: "Peramban ini menampilkan notifikasi Anda sampai Anda keluar. Notifikasi mulai lagi saat Anda masuk di sini.",
      off: "Peramban ini tidak menampilkan notifikasi Anda.",
      nothingChosen:
        "Belum ada kejadian yang memakai push peramban, jadi tidak ada yang tiba. Pilih beberapa di atas.",
      turnOn: "Aktifkan di peramban ini",
      turningOn: "Mengaktifkan",
      turnOff: "Nonaktifkan di peramban ini",
      turningOff: "Menonaktifkan",
      unsupported:
        "Peramban ini tidak dapat menampilkan notifikasi push di sini. Fitur ini memerlukan alamat aman (https) dan peramban yang mendukungnya.",
      denied:
        "Peramban ini memblokir notifikasi dari alamat ini. Izinkan di pengaturan peramban untuk situs ini, lalu aktifkan push di sini.",
      dismissed:
        "Tidak ada yang diaktifkan, karena pertanyaan peramban tidak dijawab. Anda dapat mengaktifkan push lagi kapan saja.",
      serviceUnreachable:
        "Layanan push peramban ini tidak menjawab, jadi tidak ada yang diaktifkan. Periksa koneksi Anda, lalu coba lagi.",
      unavailable: "Instalasi ini tidak lagi menyediakan push peramban.",
    },
  },
});
