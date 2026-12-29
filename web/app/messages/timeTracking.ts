/** The time on a work item: its section, the timers of the user and the form for an entry. */
export const timeTrackingMessages = defineMessages({
  en: {
    title: "Time",
    loading: "Loading the recorded time",
    none: "No time is recorded yet.",
    totals: { all: "Recorded", own: "Recorded by you" },
    disabled:
      "This project does not track time, so nobody can start a timer or add time. What is recorded stays here.",
    entries: "Time entries",
    more: "Show earlier entries",
    noDescription: "No description",
    source: { manual: "Entered by hand", timer: "Timer" },
    state: { running: "Running", paused: "Paused", recorded: "Recorded" },
    since: (time: string) => `Since ${time}`,
    periods: (count: number, range: string) => `${count} periods, ${range}`,
    timer: {
      title: "My timer",
      description: "What are you working on? (optional)",
      start: "Start timer",
      pause: "Pause",
      resume: "Resume",
      stop: "Stop and record",
      saveDescription: "Save description",
      cannotClear: (description: string) =>
        `A description can be replaced, but not removed. Without another one, “${description}” stays.`,
      discard: "Discard timer",
      discardQuestion: "Discard this timer? The time that it measured will not be recorded.",
      otherRunning: "Another timer of yours is running:",
      otherRunningHint: "Only one can run at a time. Pause or stop that one first.",
      contested: (description: string) =>
        `Somebody changed the description to “${description}” in the meantime. Yours is still here and not saved.`,
    },
    menu: {
      title: "My open timers",
      /** The name of the button in the top bar. */
      running: (item: string) => `My open timers. Running: ${item}`,
      paused: (count: number) => `My open timers. Paused: ${count}`,
      none: "You have no open timer.",
    },
    form: {
      add: "Add time",
      correct: "Correct",
      correctTitle: "Correct this entry",
      description: "Description",
      period: (number: number) => `Period ${number}`,
      day: "Date",
      start: "Start",
      end: "End",
      duration: "Duration",
      durationHint: "Hours and minutes, such as 1:30. A number alone means minutes.",
      timeZone: (name: string) =>
        `Enter the end or the duration, and the other one follows. Time zone: ${name}`,
      endsOn: (day: string) => `Ends on ${day}`,
      addPeriod: "Add a period",
      removePeriod: "Remove period",
      openTimer: "The times of a timer can be corrected once it is stopped.",
      submitNew: "Record time",
      submit: "Save correction",
      submitting: "Saving",
      cancel: "Cancel",
      discard: "Discard input",
      descriptionMissing: "Write what the time was for.",
      descriptionTooLong: "Write at most 1,000 characters.",
      periodIncomplete: "Enter a date, a start, and an end or a duration.",
      skippedTime: "The clocks go forward and skip this time on that day. Enter another one.",
      periodsMissing: "Add at least one period.",
      periodsRefused:
        "Each period has to end after it starts, no two may overlap, and none may lie in the future. There can be at most 100.",
      changedMeanwhile:
        "This entry was changed in the meantime, so nothing is saved yet. Your input is still here. Check it, then save again to replace what is stored now:",
      gone: "This entry no longer exists, so it cannot be saved. Your input is still here, so that you can copy it.",
      blocked: "This can no longer be saved. Your input is still here, so that you can copy it.",
      blockedDisabled:
        "The project no longer tracks time, so this cannot be recorded. Your input is still here, so that you can copy it.",
    },
    remove: {
      submit: "Delete",
      question: (time: string) => `Delete this entry? ${time} go with it for good.`,
    },
    outcome: {
      started: "The timer is running.",
      paused: "The timer is paused.",
      resumed: "The timer is running again.",
      stopped: (time: string) => `Recorded: ${time}`,
      discarded: "The timer is discarded. Nothing is recorded.",
      described: "The description is saved.",
      inputDiscarded: "Your input is discarded.",
      added: (time: string) => `Recorded: ${time}`,
      corrected: "The correction is saved.",
      deleted: "The entry is deleted.",
    },
    refused: {
      changedMeanwhile:
        "This was changed in the meantime, so nothing happened. The current state is shown now. Try again if you still want this.",
      disabled:
        "This project does not track time any more, so nothing was started or recorded. An open timer can still be stopped.",
      alreadyOpen:
        "You already have an open timer on this work item. It is shown now, so go on with that one.",
      alreadyRunning:
        "Another timer of yours is running in this workspace. Pause or stop it first, then try again.",
      notRunning: "This timer is not running any more, so there is nothing to pause.",
      notPaused: "This timer is not paused any more, so there is nothing to resume.",
      notStopped:
        "This timer is still open, so its times cannot be corrected. Stop it first. The description can be changed now.",
      gone: "This is no longer there, or no longer available to you.",
      forbidden: "You do not have permission to change this time. Nothing was changed.",
    },
  },
  id: {
    title: "Waktu",
    loading: "Memuat waktu yang tercatat",
    none: "Belum ada waktu yang tercatat.",
    totals: { all: "Tercatat", own: "Dicatat oleh Anda" },
    disabled:
      "Proyek ini tidak mencatat waktu, jadi tidak ada yang dapat memulai pengatur waktu atau menambahkan waktu. Yang sudah tercatat tetap ada di sini.",
    entries: "Catatan waktu",
    more: "Tampilkan catatan sebelumnya",
    noDescription: "Tanpa deskripsi",
    source: { manual: "Dimasukkan manual", timer: "Pengatur waktu" },
    state: { running: "Berjalan", paused: "Dijeda", recorded: "Tercatat" },
    since: (time: string) => `Sejak ${time}`,
    periods: (count: number, range: string) => `${count} periode, ${range}`,
    timer: {
      title: "Pengatur waktu saya",
      description: "Apa yang sedang Anda kerjakan? (opsional)",
      start: "Mulai pengatur waktu",
      pause: "Jeda",
      resume: "Lanjutkan",
      stop: "Hentikan dan catat",
      saveDescription: "Simpan deskripsi",
      cannotClear: (description: string) =>
        `Deskripsi dapat diganti, tetapi tidak dapat dihapus. Tanpa deskripsi lain, “${description}” tetap dipakai.`,
      discard: "Buang pengatur waktu",
      discardQuestion: "Buang pengatur waktu ini? Waktu yang sudah diukur tidak akan dicatat.",
      otherRunning: "Pengatur waktu Anda yang lain sedang berjalan:",
      otherRunningHint:
        "Hanya satu yang dapat berjalan pada satu waktu. Jeda atau hentikan yang itu dahulu.",
      contested: (description: string) =>
        `Sementara itu deskripsinya diubah menjadi “${description}”. Deskripsi Anda masih ada di sini dan belum disimpan.`,
    },
    menu: {
      title: "Pengatur waktu saya yang terbuka",
      running: (item: string) => `Pengatur waktu saya yang terbuka. Berjalan: ${item}`,
      paused: (count: number) => `Pengatur waktu saya yang terbuka. Dijeda: ${count}`,
      none: "Anda tidak memiliki pengatur waktu yang terbuka.",
    },
    form: {
      add: "Tambahkan waktu",
      correct: "Koreksi",
      correctTitle: "Koreksi catatan ini",
      description: "Deskripsi",
      period: (number: number) => `Periode ${number}`,
      day: "Tanggal",
      start: "Mulai",
      end: "Selesai",
      duration: "Durasi",
      durationHint: "Jam dan menit, misalnya 1:30. Angka saja berarti menit.",
      timeZone: (name: string) =>
        `Masukkan waktu selesai atau durasi, dan yang lain akan mengikuti. Zona waktu: ${name}`,
      endsOn: (day: string) => `Selesai pada ${day}`,
      addPeriod: "Tambahkan periode",
      removePeriod: "Hapus periode",
      openTimer: "Waktu dari pengatur waktu dapat dikoreksi setelah dihentikan.",
      submitNew: "Catat waktu",
      submit: "Simpan koreksi",
      submitting: "Menyimpan",
      cancel: "Batal",
      discard: "Buang masukan",
      descriptionMissing: "Tulis untuk apa waktu itu digunakan.",
      descriptionTooLong: "Tulis paling banyak 1.000 karakter.",
      periodIncomplete: "Masukkan tanggal, waktu mulai, dan waktu selesai atau durasi.",
      skippedTime: "Jam dimajukan dan melewati waktu ini pada hari itu. Masukkan waktu lain.",
      periodsMissing: "Tambahkan setidaknya satu periode.",
      periodsRefused:
        "Setiap periode harus selesai setelah dimulai, tidak boleh saling tumpang tindih, dan tidak boleh berada di masa depan. Paling banyak 100 periode.",
      changedMeanwhile:
        "Catatan ini diubah sementara itu, jadi belum ada yang disimpan. Masukan Anda masih ada di sini. Periksa dahulu, lalu simpan lagi untuk mengganti yang sekarang tersimpan:",
      gone: "Catatan ini sudah tidak ada, jadi tidak dapat disimpan. Masukan Anda masih ada di sini agar dapat Anda salin.",
      blocked:
        "Ini tidak dapat disimpan lagi. Masukan Anda masih ada di sini agar dapat Anda salin.",
      blockedDisabled:
        "Proyek ini tidak lagi mencatat waktu, jadi ini tidak dapat dicatat. Masukan Anda masih ada di sini agar dapat Anda salin.",
    },
    remove: {
      submit: "Hapus",
      question: (time: string) => `Hapus catatan ini? ${time} akan hilang untuk selamanya.`,
    },
    outcome: {
      started: "Pengatur waktu berjalan.",
      paused: "Pengatur waktu dijeda.",
      resumed: "Pengatur waktu berjalan lagi.",
      stopped: (time: string) => `Tercatat: ${time}`,
      discarded: "Pengatur waktu dibuang. Tidak ada yang dicatat.",
      described: "Deskripsi disimpan.",
      inputDiscarded: "Masukan Anda dibuang.",
      added: (time: string) => `Tercatat: ${time}`,
      corrected: "Koreksi disimpan.",
      deleted: "Catatan dihapus.",
    },
    refused: {
      changedMeanwhile:
        "Ini diubah sementara itu, jadi tidak ada yang terjadi. Keadaan terbaru sekarang ditampilkan. Coba lagi jika Anda masih menginginkannya.",
      disabled:
        "Proyek ini tidak lagi mencatat waktu, jadi tidak ada yang dimulai atau dicatat. Pengatur waktu yang terbuka masih dapat dihentikan.",
      alreadyOpen:
        "Anda sudah memiliki pengatur waktu yang terbuka pada item kerja ini. Sekarang pengatur waktu itu ditampilkan, jadi lanjutkan yang itu.",
      alreadyRunning:
        "Pengatur waktu Anda yang lain sedang berjalan di ruang kerja ini. Jeda atau hentikan dahulu, lalu coba lagi.",
      notRunning: "Pengatur waktu ini tidak berjalan lagi, jadi tidak ada yang dapat dijeda.",
      notPaused: "Pengatur waktu ini tidak dijeda lagi, jadi tidak ada yang dapat dilanjutkan.",
      notStopped:
        "Pengatur waktu ini masih terbuka, jadi waktunya tidak dapat dikoreksi. Hentikan dahulu. Deskripsinya dapat diubah sekarang.",
      gone: "Ini sudah tidak ada, atau tidak lagi tersedia untuk Anda.",
      forbidden: "Anda tidak memiliki izin untuk mengubah waktu ini. Tidak ada yang diubah.",
    },
  },
});
