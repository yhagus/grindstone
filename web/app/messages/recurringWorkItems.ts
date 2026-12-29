import type {
  OccurrenceFailureReason,
  RecurrencePattern,
  RecurrenceUnit,
  RecurringWorkItemField,
  ScheduleObstacle,
} from "~/utils/recurringWorkItems";

const patterns = defineMessages<Record<RecurrencePattern, string>>({
  en: {
    daily: "Every day",
    weekly: "Every week",
    monthly: "Every month",
    quarterly: "Every quarter",
    custom: "At an interval of your own",
  },
  id: {
    daily: "Setiap hari",
    weekly: "Setiap minggu",
    monthly: "Setiap bulan",
    quarterly: "Setiap kuartal",
    custom: "Dengan selang waktu sendiri",
  },
});

const units = defineMessages<Record<RecurrenceUnit, string>>({
  en: { day: "Days", week: "Weeks", month: "Months" },
  id: { day: "Hari", week: "Minggu", month: "Bulan" },
});

/** Why the API did not accept a field. */
const invalid = defineMessages<Record<RecurringWorkItemField, string>>({
  en: {
    listId: "Choose a list.",
    name: "Enter a name of up to 100 characters. If yours is one, the list already has 100 schedules, which is the most it can have.",
    "recurrence.weekdays": "Choose at least one day of the week.",
    "recurrence.day": "Choose a day of the month.",
    "recurrence.quarterMonth": "Choose a month of the quarter.",
    "recurrence.interval": "Enter a whole number from 1 to 365.",
    timeZone: "Choose a time zone.",
    startDate: "Enter a valid first day.",
    endDate:
      "Enter a valid last day that is not before the first one. At least one date has to follow from now on.",
    timeOfDay: "Enter a time of day.",
  },
  id: {
    listId: "Pilih daftar.",
    name: "Masukkan nama sepanjang paling banyak 100 karakter. Jika nama yang dimasukkan sudah sesuai, daftar ini sudah memiliki 100 jadwal, yaitu jumlah terbanyak yang dimungkinkan.",
    "recurrence.weekdays": "Pilih paling sedikit satu hari dalam minggu.",
    "recurrence.day": "Pilih tanggal dalam bulan.",
    "recurrence.quarterMonth": "Pilih bulan dalam kuartal.",
    "recurrence.interval": "Masukkan bilangan bulat dari 1 sampai 365.",
    timeZone: "Pilih zona waktu.",
    startDate: "Masukkan hari pertama yang valid.",
    endDate:
      "Masukkan hari terakhir yang valid dan tidak mendahului hari pertama. Paling sedikit satu tanggal harus masih tersisa mulai sekarang.",
    timeOfDay: "Masukkan waktu.",
  },
});

const obstacles = defineMessages<Record<ScheduleObstacle, string>>({
  en: {
    archived: "The project of this list is archived, so you can only pause the schedule.",
    trashed:
      "The list is in the Trash, so the schedule cannot create work items there. Choose another list, or restore this one.",
    creation:
      "You may not create work items in this list, and the schedule would run with your access. So you can only pause or delete it.",
  },
  id: {
    archived: "Proyek daftar ini diarsipkan, jadi Anda hanya dapat menjeda jadwal ini.",
    trashed:
      "Daftar ini ada di Sampah, jadi jadwal tidak dapat membuat item kerja di sana. Pilih daftar lain, atau pulihkan yang ini.",
    creation:
      "Anda tidak dapat membuat item kerja di daftar ini, sedangkan jadwal akan berjalan dengan akses Anda. Jadi, Anda hanya dapat menjeda atau menghapusnya.",
  },
});

/** Why a date of a schedule got no work item, as it was when the API last tried. */
const failureReasons = defineMessages<Record<OccurrenceFailureReason, string>>({
  en: {
    RESPONSIBLE_DELETED:
      "The account of the person with whose access the schedule runs was deleted.",
    RESPONSIBLE_NOT_MEMBER:
      "The person with whose access the schedule runs was no longer an active member of the workspace.",
    PERMISSION_LOST:
      "The person with whose access the schedule runs lacked a permission. They have to be able to manage recurring work items in the list, and to create work items there with all of these values.",
    LIST_UNAVAILABLE: "The list was in the Trash.",
    PROJECT_ARCHIVED: "The project of the list was archived.",
    LIST_WITHOUT_WORKFLOW: "The list had no workflow.",
    VALUES_REFUSED:
      "Some values that the work items start with were missing or no longer possible in the list.",
  },
  id: {
    RESPONSIBLE_DELETED: "Saat itu akun orang yang aksesnya dipakai jadwal sudah dihapus.",
    RESPONSIBLE_NOT_MEMBER:
      "Saat itu orang yang aksesnya dipakai jadwal bukan lagi anggota aktif ruang kerja.",
    PERMISSION_LOST:
      "Saat itu orang yang aksesnya dipakai jadwal tidak memiliki salah satu izin. Orang itu harus dapat mengelola item kerja berulang di daftar, dan membuat item kerja di sana dengan semua nilai ini.",
    LIST_UNAVAILABLE: "Saat itu daftarnya ada di Sampah.",
    PROJECT_ARCHIVED: "Saat itu proyek daftar ini diarsipkan.",
    LIST_WITHOUT_WORKFLOW: "Saat itu daftarnya tidak memiliki alur kerja.",
    VALUES_REFUSED:
      "Saat itu beberapa nilai awal item kerja kosong atau tidak lagi dimungkinkan di daftar ini.",
  },
});

/** What the user can do about each of these before they try again. */
const failureRepairs = defineMessages<Record<OccurrenceFailureReason, string>>({
  en: {
    RESPONSIBLE_DELETED:
      "Edit the schedule, or pause and resume it, so that it runs with your access. Then try again.",
    RESPONSIBLE_NOT_MEMBER:
      "Edit the schedule, or pause and resume it, so that it runs with your access. Then try again.",
    PERMISSION_LOST:
      "Have the permission given back, or edit the schedule, or pause and resume it, so that it runs with your access. Then try again.",
    LIST_UNAVAILABLE:
      "Restore the list from the Trash, or edit the schedule and choose another one. Then try again.",
    PROJECT_ARCHIVED: "Unarchive the project, then try again.",
    LIST_WITHOUT_WORKFLOW: "Choose a workflow for the list or its project, then try again.",
    VALUES_REFUSED: "Edit the schedule and correct what each new work item gets. Then try again.",
  },
  id: {
    RESPONSIBLE_DELETED:
      "Edit jadwalnya, atau jeda lalu lanjutkan, agar berjalan dengan akses Anda. Lalu coba lagi.",
    RESPONSIBLE_NOT_MEMBER:
      "Edit jadwalnya, atau jeda lalu lanjutkan, agar berjalan dengan akses Anda. Lalu coba lagi.",
    PERMISSION_LOST:
      "Minta agar izinnya diberikan kembali, atau edit jadwalnya, atau jeda lalu lanjutkan, agar berjalan dengan akses Anda. Lalu coba lagi.",
    LIST_UNAVAILABLE:
      "Pulihkan daftar dari Sampah, atau edit jadwal dan pilih daftar lain. Lalu coba lagi.",
    PROJECT_ARCHIVED: "Batalkan pengarsipan proyek, lalu coba lagi.",
    LIST_WITHOUT_WORKFLOW: "Pilih alur kerja untuk daftar atau proyeknya, lalu coba lagi.",
    VALUES_REFUSED: "Edit jadwal dan perbaiki nilai setiap item kerja baru. Lalu coba lagi.",
  },
});

/** The schedules on which lists get new work items: their list, the page of one and the forms. */
export const recurringWorkItemMessages = defineMessages({
  en: {
    title: "Recurring work items",
    detail: (workspace: string) =>
      `Schedules on which lists of ${workspace} get new work items. You find those of every list where you may manage them.`,
    listDetail: "Schedules on which this list gets new work items.",
    notPermitted: "You may not manage recurring work items here.",
    loading: "Loading the schedules",
    empty: "There are no schedules yet.",
    noList:
      "There is no list where you may both manage recurring work items and create work items, so you cannot add a schedule.",
    states: { active: "Active", paused: "Paused", over: "No more dates" },
    next: (moment: string) => `Next: ${moment}`,
    responsible: (name: string) => `Runs with the access of ${name}`,
    withoutResponsible:
      "The account with whose access it ran no longer exists. Edit the schedule, or pause and resume it, to let it run with yours.",
    nameUnavailable: "List that you cannot open",
    trashedList: (name: string) => `${name} (in the Trash)`,
    obstacles: obstacles.en,
    /** The pattern of a schedule in words. The time follows it. */
    words: {
      daily: "Every day",
      weekly: (weekdays: string) => `Every ${weekdays}`,
      monthly: (day: number) => `On day ${day} of every month`,
      quarterly: (day: number, month: string) => `On day ${day} of the ${month} of every quarter`,
      quarterMonths: { 1: "first month", 2: "second month", 3: "third month" },
      everyDays: (count: number) => (count === 1 ? "Every day" : `Every ${count} days`),
      everyWeeks: (count: number, weekdays: string) =>
        count === 1 ? `Every ${weekdays}` : `Every ${count} weeks on ${weekdays}`,
      everyMonths: (count: number, day: number) =>
        count === 1 ? `On day ${day} of every month` : `Every ${count} months on day ${day}`,
      at: (dates: string, time: string) => `${dates} at ${time}`,
    },
    monthEnd: (day: number) => `In a month without a day ${day}, its last day counts.`,
    fields: {
      list: "List",
      name: "Name of the schedule",
      pattern: "Repeats",
      weekdays: "Days of the week",
      day: "Day of the month",
      quarterMonth: "Month of the quarter",
      quarterMonths: {
        1: "First (January, April, July, October)",
        2: "Second (February, May, August, November)",
        3: "Third (March, June, September, December)",
      },
      interval: "Every",
      unit: "Unit",
      timeOfDay: "Time of day",
      timeZone: "Time zone",
      startDate: "First day",
      endDate: "Last day (optional)",
      noEnd: "None",
    },
    patterns: patterns.en,
    units: units.en,
    hints: {
      chooseList: "Choose a list",
      list: "New work items appear here. You find the lists where you may also create work items.",
      lockedList:
        "The schedule holds values that you may not view, so it has to stay in this list.",
      lostList: "You cannot use this list any more. Choose another one.",
      firstWeek: "The first week begins on the first day below, whatever day of the week that is.",
      timeZone: "The dates and the time count in this zone, wherever people are.",
      storedNow: (value: string) => `Saved now: ${value}`,
    },
    preview: {
      title: "Next dates",
      detail: (zone: string) => `In the time zone ${zone}, counted from now.`,
      withoutList: "Choose a list to see the next dates.",
      loading: "Loading the next dates",
      first: (moment: string) => `The next date is ${moment}.`,
      offset: (offset: string) => `UTC${offset}`,
      impossible: "There are no dates to show yet.",
    },
    values: {
      values: "Each new work item",
      valuesHint:
        "What every work item starts with. What you leave empty is up to the list, as in the form for a new work item. Dates are the same for each of them.",
      unset: "As the list decides",
      statusHint: "Work starts in one of these statuses.",
      addField: "Add a custom field",
      addFieldHint:
        "Without a value, the work item gets none, even if the list has a default for the field.",
      chooseField: "Choose a field",
      leaveOut: (field: string) => `Leave out ${field}`,
      withoutList: "Choose a list to say what each work item starts with.",
      loading: "Loading what the list offers",
      hidden:
        "The schedule also has values in fields that you may not view. They stay as they are, and the schedule has to stay in its list. You can only save if you could set them too.",
      contested:
        "Somebody else changed these values too. Yours stand in their place where you both changed one.",
      unfitting: (fields: string) =>
        `The list does not take this, or you may not set it there: ${fields}`,
      leaveOutUnfitting: "Leave these out",
    },
    access:
      "The schedule creates work items with the access of whoever last saved or resumed it. When you save, that is you.",
    invalid: invalid.en,
    refused: {
      changedMeanwhile:
        "Somebody changed this schedule in the meantime, so nothing is saved yet. The form now shows the current state with your changes on top. Check it, then save again.",
      actionOutdated:
        "Nothing was changed, because somebody changed this schedule in the meantime. You now see its current state.",
      forbidden:
        "You may not create work items in this list, or not with all of these values. That is needed, because the schedule would run with your access.",
      withoutWorkflow:
        "This list has no workflow, so it cannot have work items. Choose another list, or a workflow for this one.",
      values:
        "Nothing is saved yet. Check what each new work item starts with. A value is missing or not possible in this list, or all of them together are too long.",
      hiddenValues:
        "This list needs a value in a field that you may not view, or cannot fill in here. Ask somebody who manages the list.",
      resumeOver:
        "The schedule has no date left, so it cannot be resumed. Edit its last day first.",
      resumeValues:
        "The schedule cannot be resumed, because a value that its work items start with is missing or no longer possible. Edit it first.",
      gone: "This schedule or its list no longer exists, or you can no longer open it.",
    },
    create: {
      title: "Add a schedule",
      detail: (workspace: string) =>
        `A list of ${workspace} gets a new work item on each date, with a key, a status and a history of its own.`,
      submit: "Add schedule",
      submitting: "Adding the schedule",
    },
    page: {
      loading: "Loading the schedule",
      unavailable: {
        title: "This schedule is not available",
        detail: "It does not exist, or you do not have access to it.",
        back: "Go to the recurring work items",
      },
      details: "Schedule",
      repeats: "Repeats",
      next: "Next work item",
      responsible: "Runs with the access of",
      nobody: "Nobody",
      values: "Each new work item",
      lastChange: "Last change",
      lastDay: "Last day",
      filledIn: "Also filled in",
      onlyTitle: "Nothing else",
      hiddenValues: "There are more values in fields that you may not view.",
    },
    occurrences: {
      title: "Past dates",
      loading: "Loading the past dates",
      empty: "No date has passed yet.",
      more: "Show earlier dates",
      failed: (count: number) => (count === 1 ? "1 date failed" : `${count} dates failed`),
      failedHere: (count: number) =>
        count === 1
          ? "1 date has no work item, because the schedule could not create it."
          : `${count} dates have no work item, because the schedule could not create it.`,
      resumeFirst: "Resume the schedule before you try a date again.",
      itemUnavailable: "The work item was created. It is deleted since, or you may not view it.",
      reasons: failureReasons.en,
      repairs: failureRepairs.en,
      missingFields: (fields: string) => `Without a value, but required: ${fields}`,
      impossibleFields: (fields: string) => `With a value that is not possible: ${fields}`,
      hiddenFields:
        "This concerns fields that you, or the person with whose access the schedule runs, may not view. Ask somebody who manages the list.",
      attempted: (moment: string) => `Last tried: ${moment}`,
      retry: "Try again",
      retried: {
        created: "The work item is created.",
        failed: "Tried again, but without success. The reason above is the current one.",
      },
      refused: {
        paused: "Nothing was tried, because the schedule is paused. Resume it first.",
        changedMeanwhile:
          "Nothing was tried, because somebody changed the schedule at the same moment. You now see its current state. Try again.",
      },
    },
    edit: {
      open: "Edit",
      title: (name: string) => `Edit ${name}`,
      detail:
        "A change counts for the work items that are still to come. Those that are there stay as they are.",
      submit: "Save schedule",
      submitting: "Saving the schedule",
      cancel: "Cancel",
    },
    pause: {
      submit: "Pause",
      done: (name: string) => `${name} is paused.`,
    },
    resume: {
      submit: "Resume",
      question: (name: string) =>
        `Resume ${name}? It then creates work items with your access, from the next date on. What was due during the pause does not come later.`,
      done: (name: string) => `${name} runs again.`,
    },
    remove: {
      submit: "Delete",
      question: (name: string) => `Delete ${name}? The work items that it created stay.`,
      done: (name: string) => `${name} is deleted.`,
    },
  },
  id: {
    title: "Item kerja berulang",
    detail: (workspace: string) =>
      `Jadwal yang memberi daftar di ${workspace} item kerja baru. Anda menemukan jadwal dari setiap daftar tempat Anda dapat mengelolanya.`,
    listDetail: "Jadwal yang memberi daftar ini item kerja baru.",
    notPermitted: "Anda tidak dapat mengelola item kerja berulang di sini.",
    loading: "Memuat jadwal",
    empty: "Belum ada jadwal.",
    noList:
      "Tidak ada daftar tempat Anda dapat mengelola item kerja berulang sekaligus membuat item kerja, jadi Anda tidak dapat menambah jadwal.",
    states: { active: "Aktif", paused: "Dijeda", over: "Tidak ada tanggal lagi" },
    next: (moment: string) => `Berikutnya: ${moment}`,
    responsible: (name: string) => `Berjalan dengan akses ${name}`,
    withoutResponsible:
      "Akun yang aksesnya dipakai jadwal ini sudah tidak ada. Edit jadwalnya, atau jeda lalu lanjutkan, agar berjalan dengan akses Anda.",
    nameUnavailable: "Daftar yang tidak dapat Anda buka",
    trashedList: (name: string) => `${name} (di Sampah)`,
    obstacles: obstacles.id,
    words: {
      daily: "Setiap hari",
      weekly: (weekdays: string) => `Setiap ${weekdays}`,
      monthly: (day: number) => `Tanggal ${day} setiap bulan`,
      quarterly: (day: number, month: string) => `Tanggal ${day} pada ${month} setiap kuartal`,
      quarterMonths: { 1: "bulan pertama", 2: "bulan kedua", 3: "bulan ketiga" },
      everyDays: (count: number) => (count === 1 ? "Setiap hari" : `Setiap ${count} hari`),
      everyWeeks: (count: number, weekdays: string) =>
        count === 1 ? `Setiap ${weekdays}` : `Setiap ${count} minggu pada ${weekdays}`,
      everyMonths: (count: number, day: number) =>
        count === 1 ? `Tanggal ${day} setiap bulan` : `Setiap ${count} bulan pada tanggal ${day}`,
      at: (dates: string, time: string) => `${dates} pukul ${time}`,
    },
    monthEnd: (day: number) =>
      `Dalam bulan tanpa tanggal ${day}, yang berlaku adalah hari terakhirnya.`,
    fields: {
      list: "Daftar",
      name: "Nama jadwal",
      pattern: "Berulang",
      weekdays: "Hari dalam minggu",
      day: "Tanggal dalam bulan",
      quarterMonth: "Bulan dalam kuartal",
      quarterMonths: {
        1: "Pertama (Januari, April, Juli, Oktober)",
        2: "Kedua (Februari, Mei, Agustus, November)",
        3: "Ketiga (Maret, Juni, September, Desember)",
      },
      interval: "Setiap",
      unit: "Satuan",
      timeOfDay: "Waktu",
      timeZone: "Zona waktu",
      startDate: "Hari pertama",
      endDate: "Hari terakhir (opsional)",
      noEnd: "Tidak ada",
    },
    patterns: patterns.id,
    units: units.id,
    hints: {
      chooseList: "Pilih daftar",
      list: "Item kerja baru muncul di sini. Anda menemukan daftar tempat Anda juga dapat membuat item kerja.",
      lockedList:
        "Jadwal ini memuat nilai yang tidak dapat Anda lihat, jadi harus tetap di daftar ini.",
      lostList: "Anda tidak dapat lagi memakai daftar ini. Pilih yang lain.",
      firstWeek: "Minggu pertama dimulai pada hari pertama di bawah, hari apa pun itu.",
      timeZone: "Tanggal dan waktu berlaku dalam zona ini, di mana pun orang berada.",
      storedNow: (value: string) => `Yang tersimpan sekarang: ${value}`,
    },
    preview: {
      title: "Tanggal berikutnya",
      detail: (zone: string) => `Dalam zona waktu ${zone}, dihitung dari sekarang.`,
      withoutList: "Pilih daftar untuk melihat tanggal berikutnya.",
      loading: "Memuat tanggal berikutnya",
      first: (moment: string) => `Tanggal berikutnya adalah ${moment}.`,
      offset: (offset: string) => `UTC${offset}`,
      impossible: "Belum ada tanggal untuk ditampilkan.",
    },
    values: {
      values: "Setiap item kerja baru",
      valuesHint:
        "Nilai awal setiap item kerja. Yang Anda kosongkan ditentukan oleh daftar, seperti dalam formulir untuk item kerja baru. Tanggalnya sama untuk semuanya.",
      unset: "Sesuai ketentuan daftar",
      statusHint: "Pekerjaan dimulai dalam salah satu status ini.",
      addField: "Tambah bidang khusus",
      addFieldHint:
        "Tanpa nilai, item kerja tidak mendapatkannya, walaupun daftar memiliki nilai bawaan untuk bidang itu.",
      chooseField: "Pilih bidang",
      leaveOut: (field: string) => `Keluarkan ${field}`,
      withoutList: "Pilih daftar untuk menentukan nilai awal setiap item kerja.",
      loading: "Memuat pilihan dari daftar",
      hidden:
        "Jadwal ini juga memiliki nilai dalam bidang yang tidak dapat Anda lihat. Nilai itu tetap seperti adanya, dan jadwal harus tetap di daftarnya. Anda hanya dapat menyimpan jika Anda juga dapat mengisinya.",
      contested:
        "Orang lain juga mengubah nilai ini. Nilai Anda menggantikannya jika Anda berdua mengubah nilai yang sama.",
      unfitting: (fields: string) =>
        `Daftar ini tidak menerima yang berikut, atau Anda tidak dapat mengisinya di sana: ${fields}`,
      leaveOutUnfitting: "Keluarkan semuanya",
    },
    access:
      "Jadwal membuat item kerja dengan akses orang yang terakhir menyimpan atau melanjutkannya. Jika Anda menyimpan, orang itu adalah Anda.",
    invalid: invalid.id,
    refused: {
      changedMeanwhile:
        "Seseorang sudah mengubah jadwal ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      actionOutdated:
        "Tidak ada yang diubah, karena seseorang sudah mengubah jadwal ini sementara itu. Sekarang Anda melihat keadaan terbarunya.",
      forbidden:
        "Anda tidak dapat membuat item kerja di daftar ini, atau tidak dengan semua nilai ini. Itu diperlukan, karena jadwal akan berjalan dengan akses Anda.",
      withoutWorkflow:
        "Daftar ini tidak memiliki alur kerja, jadi tidak dapat memiliki item kerja. Pilih daftar lain, atau alur kerja untuk daftar ini.",
      values:
        "Belum ada yang disimpan. Periksa nilai awal setiap item kerja baru. Ada nilai yang kurang atau tidak dimungkinkan di daftar ini, atau semuanya bersama-sama terlalu panjang.",
      hiddenValues:
        "Daftar ini memerlukan nilai dalam bidang yang tidak dapat Anda lihat, atau tidak dapat Anda isi di sini. Minta bantuan orang yang mengelola daftar.",
      resumeOver:
        "Jadwal ini tidak memiliki tanggal lagi, jadi tidak dapat dilanjutkan. Edit hari terakhirnya dahulu.",
      resumeValues:
        "Jadwal tidak dapat dilanjutkan, karena ada nilai awal item kerjanya yang kurang atau tidak lagi dimungkinkan. Edit dahulu.",
      gone: "Jadwal ini atau daftarnya sudah tidak ada, atau Anda tidak dapat lagi membukanya.",
    },
    create: {
      title: "Tambah jadwal",
      detail: (workspace: string) =>
        `Sebuah daftar di ${workspace} mendapat item kerja baru pada setiap tanggal, dengan kunci, status, dan riwayatnya sendiri.`,
      submit: "Tambah jadwal",
      submitting: "Menambah jadwal",
    },
    page: {
      loading: "Memuat jadwal",
      unavailable: {
        title: "Jadwal ini tidak tersedia",
        detail: "Jadwal ini tidak ada, atau Anda tidak memiliki akses ke sana.",
        back: "Buka item kerja berulang",
      },
      details: "Jadwal",
      repeats: "Berulang",
      next: "Item kerja berikutnya",
      responsible: "Berjalan dengan akses",
      nobody: "Tidak ada",
      values: "Setiap item kerja baru",
      lastChange: "Perubahan terakhir",
      lastDay: "Hari terakhir",
      filledIn: "Juga terisi",
      onlyTitle: "Tidak ada yang lain",
      hiddenValues: "Ada nilai lain dalam bidang yang tidak dapat Anda lihat.",
    },
    occurrences: {
      title: "Tanggal yang sudah lewat",
      loading: "Memuat tanggal yang sudah lewat",
      empty: "Belum ada tanggal yang lewat.",
      more: "Tampilkan tanggal sebelumnya",
      failed: (count: number) => `${count} tanggal gagal`,
      failedHere: (count: number) =>
        `${count} tanggal tidak memiliki item kerja, karena jadwal tidak dapat membuatnya.`,
      resumeFirst: "Lanjutkan jadwal sebelum mencoba lagi suatu tanggal.",
      itemUnavailable:
        "Item kerjanya sudah dibuat, tetapi kemudian dihapus, atau Anda tidak dapat melihatnya.",
      reasons: failureReasons.id,
      repairs: failureRepairs.id,
      missingFields: (fields: string) => `Kosong, padahal wajib diisi: ${fields}`,
      impossibleFields: (fields: string) => `Nilainya tidak dimungkinkan: ${fields}`,
      hiddenFields:
        "Ini menyangkut bidang yang tidak dapat dilihat oleh Anda, atau oleh orang yang aksesnya dipakai jadwal. Minta bantuan orang yang mengelola daftar.",
      attempted: (moment: string) => `Terakhir dicoba: ${moment}`,
      retry: "Coba lagi",
      retried: {
        created: "Item kerjanya sudah dibuat.",
        failed: "Sudah dicoba lagi, tetapi belum berhasil. Alasan di atas adalah yang terbaru.",
      },
      refused: {
        paused: "Tidak ada yang dicoba, karena jadwal ini dijeda. Lanjutkan dahulu.",
        changedMeanwhile:
          "Tidak ada yang dicoba, karena seseorang mengubah jadwal ini pada saat yang sama. Sekarang Anda melihat keadaan terbarunya. Coba lagi.",
      },
    },
    edit: {
      open: "Edit",
      title: (name: string) => `Edit ${name}`,
      detail:
        "Perubahan berlaku untuk item kerja yang akan datang. Yang sudah ada tetap seperti adanya.",
      submit: "Simpan jadwal",
      submitting: "Menyimpan jadwal",
      cancel: "Batal",
    },
    pause: {
      submit: "Jeda",
      done: (name: string) => `${name} dijeda.`,
    },
    resume: {
      submit: "Lanjutkan",
      question: (name: string) =>
        `Lanjutkan ${name}? Jadwal ini lalu membuat item kerja dengan akses Anda, mulai dari tanggal berikutnya. Yang seharusnya dibuat selama jeda tidak menyusul.`,
      done: (name: string) => `${name} berjalan lagi.`,
    },
    remove: {
      submit: "Hapus",
      question: (name: string) => `Hapus ${name}? Item kerja yang sudah dibuatnya tetap ada.`,
      done: (name: string) => `${name} sudah dihapus.`,
    },
  },
});
