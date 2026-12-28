import type { CycleContent, CycleState } from "~/utils/cycles";

const states = defineMessages<Record<CycleState, string>>({
  en: { PLANNED: "Planned", ACTIVE: "Active", CLOSED: "Closed" },
  id: { PLANNED: "Direncanakan", ACTIVE: "Aktif", CLOSED: "Ditutup" },
});

/** Why the API did not accept a field. */
const invalid = defineMessages<Record<keyof CycleContent, string>>({
  en: {
    name: "Enter a name of up to 100 characters. If yours is one, the project already has 200 cycles that are not closed, which is the most it can have.",
    description: "Enter a description of up to 50,000 characters.",
    ownerId: "Choose somebody who can open this project.",
    startDate: "Enter a valid date.",
    endDate: "Enter a valid date that is not before the start date.",
  },
  id: {
    name: "Masukkan nama sepanjang paling banyak 100 karakter. Jika nama yang dimasukkan sudah sesuai, proyek ini sudah memiliki 200 siklus yang belum ditutup, yaitu jumlah terbanyak yang dimungkinkan.",
    description: "Masukkan deskripsi sepanjang paling banyak 50.000 karakter.",
    ownerId: "Pilih orang yang dapat membuka proyek ini.",
    startDate: "Masukkan tanggal yang valid.",
    endDate: "Masukkan tanggal valid yang tidak mendahului tanggal mulai.",
  },
});

/** The cycles of a project: their list, their pages and the property of a work item. */
export const cycleMessages = defineMessages({
  en: {
    title: "Cycles",
    titleOf: (project: string) => `Cycles of ${project}`,
    detail: "A cycle is a period for which the project plans work.",
    limited:
      "You can open only a part of this project. You find the cycles that have a work item that you may view, and the numbers count only such work items.",
    states: states.en,
    loading: "Loading the cycles",
    loadingPeople: "Loading the members",
    empty: "There are no cycles yet.",
    emptyLimited: "No cycle has a work item that you may view.",
    period: (start: string, end: string) => `${start} to ${end}`,
    ownedBy: (name: string) => `Owner: ${name}`,
    fields: {
      name: "Name",
      description: "Description (optional)",
      owner: "Owner",
      startDate: "First day",
      endDate: "Last day",
    },
    dates: "Dates",
    startedAt: "Started",
    closedAt: "Closed",
    transferredTo: "Unfinished work went to",
    storedNow: (value: string) => `Saved now: ${value}`,
    nobody: "Nobody",
    nothing: "Nothing",
    invalid: invalid.en,
    refused: {
      changedMeanwhile:
        "Somebody changed this cycle in the meantime, so nothing is saved yet. The form now shows the current state with your changes on top. Check it, then save again.",
      overlap:
        "Nothing is saved yet, because another cycle that is not closed has one of these days. Choose other dates, or allow parallel cycles on the page Cycles. That takes the permission to change the project.",
      otherActive:
        "Nothing was changed. Another cycle of this project is active, and the project does not allow parallel cycles.",
      notPlanned: "Nothing was changed, because somebody already started this cycle.",
      closed: "Nothing was changed, because this cycle is closed.",
      notActive: "Nothing was changed, because this cycle is not active.",
      notClosed: "Nothing was changed, because this cycle is not closed yet.",
      alreadyTransferred:
        "Nothing was changed, because somebody already transferred the unfinished work to another cycle. This page now shows which one.",
      destination:
        "Nothing was changed, because that cycle can no longer take the work. It may be closed or deleted, or it no longer starts later. Choose again.",
      itemsInActiveCycle:
        "Nothing was changed. A work item can be in only one active cycle, and these are in another one already:",
      itemsUnavailable:
        "Nothing was added. A work item is no longer available to you, or it is in another project now. Remove it from your choice.",
    },
    conflicts: {
      more: (count: number) => (count === 1 ? "1 more" : `${count} more`),
      hidden: (count: number) =>
        count === 1
          ? "1 work item that you may not view or that is in the Trash"
          : `${count} work items that you may not view or that are in the Trash`,
    },
    create: {
      title: "Plan a cycle",
      submit: "Plan cycle",
      submitting: "Planning the cycle",
      created: (name: string) => `${name} is planned.`,
    },
    parallel: {
      title: "Parallel cycles",
      detail:
        "Teams that work side by side can have cycles at the same time. A work item is in one active cycle at most in any case.",
      choice: "Cycles at the same time",
      options: { single: "One cycle at a time", parallel: "Parallel cycles" },
      loading: "Loading the setting",
      submit: "Save setting",
      submitting: "Saving setting",
      discard: "Discard changes",
      unsaved: "The setting is not saved yet.",
      saved: "The setting is saved.",
      inUse:
        "Nothing is saved yet. Cycles that are not closed share a day, or several are active. Change their dates or delete planned ones first.",
      changedMeanwhile:
        "Somebody changed this project in the meantime, so nothing is saved yet. The form now shows the current state with your change on top. Check it, then save again.",
    },
    page: {
      loading: "Loading the cycle",
      unavailable: {
        title: "This cycle is not available",
        detail: "It does not exist, or you do not have access to it.",
        back: "Go to the cycles",
      },
      details: "Details",
      progress: "Progress",
      progressDetail:
        "Counts the work items of the cycle that you may view, without the archived ones.",
      recordedDetail:
        "Counts the work items as they were when the cycle was closed, also the archived ones. Later changes do not change these numbers. You see only work items that you may view.",
      closedMeanwhile: (name: string) => `Somebody closed ${name} in the meantime.`,
      noItems: "The cycle has no work items that you may view.",
      edit: "Edit cycle",
      submit: "Save changes",
      submitting: "Saving changes",
      cancel: "Cancel",
      saved: "The changes are saved.",
      closedEdit:
        "This cycle is closed, so your changes cannot be saved. Copy what you still need, then cancel.",
    },
    start: {
      open: "Start cycle",
      question: (name: string) => `Start ${name} now?`,
      detail: "The start does not depend on the dates of the cycle, and you cannot undo it.",
      submit: "Start",
      submitting: "Starting",
      cancel: "Cancel",
      started: (name: string) => `${name} is active now.`,
    },
    remove: {
      submit: "Delete",
      question: (name: string) => `Delete ${name}? Its work items stay in the project.`,
    },
    /** The property of a work item. */
    property: {
      open: "Add to a cycle",
      choose: "Choose a cycle",
      plan: "Cycle",
      loading: "Loading the cycles",
      noOther: "There is no other cycle that you could add this work item to.",
      missing: "Choose a cycle first.",
      gone: "Nothing was changed, because the cycle no longer exists or you can no longer open it.",
      inActiveCycle:
        "Nothing was changed. This work item is in another active cycle already, and it can be in only one.",
    },
  },
  id: {
    title: "Siklus",
    titleOf: (project: string) => `Siklus ${project}`,
    detail: "Siklus adalah periode yang pekerjaannya direncanakan oleh proyek.",
    limited:
      "Anda hanya dapat membuka sebagian dari proyek ini. Anda menemukan siklus yang memiliki item kerja yang dapat Anda lihat, dan jumlahnya hanya menghitung item kerja tersebut.",
    states: states.id,
    loading: "Memuat siklus",
    loadingPeople: "Memuat anggota",
    empty: "Belum ada siklus.",
    emptyLimited: "Tidak ada siklus dengan item kerja yang dapat Anda lihat.",
    period: (start: string, end: string) => `${start} sampai ${end}`,
    ownedBy: (name: string) => `Penanggung jawab: ${name}`,
    fields: {
      name: "Nama",
      description: "Deskripsi (opsional)",
      owner: "Penanggung jawab",
      startDate: "Hari pertama",
      endDate: "Hari terakhir",
    },
    dates: "Tanggal",
    startedAt: "Dimulai",
    closedAt: "Ditutup",
    transferredTo: "Pekerjaan yang belum selesai dipindahkan ke",
    storedNow: (value: string) => `Yang tersimpan sekarang: ${value}`,
    nobody: "Tidak ada",
    nothing: "Tidak ada",
    invalid: invalid.id,
    refused: {
      changedMeanwhile:
        "Seseorang sudah mengubah siklus ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      overlap:
        "Belum ada yang disimpan, karena siklus lain yang belum ditutup mencakup salah satu hari ini. Pilih tanggal lain, atau izinkan siklus paralel di halaman Siklus. Untuk itu diperlukan izin mengubah proyek.",
      otherActive:
        "Tidak ada yang diubah. Siklus lain di proyek ini sedang aktif, dan proyek tidak mengizinkan siklus paralel.",
      notPlanned: "Tidak ada yang diubah, karena seseorang sudah memulai siklus ini.",
      closed: "Tidak ada yang diubah, karena siklus ini sudah ditutup.",
      notActive: "Tidak ada yang diubah, karena siklus ini tidak aktif.",
      notClosed: "Tidak ada yang diubah, karena siklus ini belum ditutup.",
      alreadyTransferred:
        "Tidak ada yang diubah, karena seseorang sudah memindahkan pekerjaan yang belum selesai ke siklus lain. Halaman ini sekarang menampilkan siklus tersebut.",
      destination:
        "Tidak ada yang diubah, karena siklus itu tidak lagi dapat menerima pekerjaannya. Mungkin siklus itu sudah ditutup atau dihapus, atau tidak lagi dimulai sesudahnya. Pilih lagi.",
      itemsInActiveCycle:
        "Tidak ada yang diubah. Item kerja hanya dapat berada di satu siklus aktif, dan item berikut sudah berada di siklus aktif lain:",
      itemsUnavailable:
        "Tidak ada yang ditambahkan. Ada item kerja yang tidak lagi tersedia bagi Anda, atau sekarang berada di proyek lain. Hapus item itu dari pilihan Anda.",
    },
    conflicts: {
      more: (count: number) => `${count} lainnya`,
      hidden: (count: number) =>
        `${count} item kerja yang tidak dapat Anda lihat atau yang ada di Sampah`,
    },
    create: {
      title: "Rencanakan siklus",
      submit: "Rencanakan siklus",
      submitting: "Merencanakan siklus",
      created: (name: string) => `${name} sudah direncanakan.`,
    },
    parallel: {
      title: "Siklus paralel",
      detail:
        "Tim yang bekerja berdampingan dapat memiliki siklus pada waktu yang sama. Bagaimanapun, item kerja hanya berada di paling banyak satu siklus aktif.",
      choice: "Siklus pada waktu yang sama",
      options: { single: "Satu siklus setiap kali", parallel: "Siklus paralel" },
      loading: "Memuat pengaturan",
      submit: "Simpan pengaturan",
      submitting: "Menyimpan pengaturan",
      discard: "Buang perubahan",
      unsaved: "Pengaturan ini belum disimpan.",
      saved: "Pengaturan sudah disimpan.",
      inUse:
        "Belum ada yang disimpan. Ada siklus yang belum ditutup dengan hari yang sama, atau beberapa siklus sedang aktif. Ubah dahulu tanggalnya atau hapus siklus yang masih direncanakan.",
      changedMeanwhile:
        "Seseorang sudah mengubah proyek ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
    },
    page: {
      loading: "Memuat siklus",
      unavailable: {
        title: "Siklus ini tidak tersedia",
        detail: "Siklus ini tidak ada, atau Anda tidak memiliki akses ke sana.",
        back: "Ke daftar siklus",
      },
      details: "Rincian",
      progress: "Kemajuan",
      progressDetail:
        "Menghitung item kerja dalam siklus ini yang dapat Anda lihat, tanpa yang diarsipkan.",
      recordedDetail:
        "Menghitung item kerja seperti keadaannya saat siklus ditutup, termasuk yang diarsipkan. Perubahan sesudahnya tidak mengubah jumlah ini. Anda hanya melihat item kerja yang dapat Anda lihat.",
      closedMeanwhile: (name: string) => `Seseorang sudah menutup ${name} sementara itu.`,
      noItems: "Siklus ini tidak memiliki item kerja yang dapat Anda lihat.",
      edit: "Ubah siklus",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      cancel: "Batal",
      saved: "Perubahan sudah disimpan.",
      closedEdit:
        "Siklus ini sudah ditutup, jadi perubahan Anda tidak dapat disimpan. Salin yang masih Anda perlukan, lalu batalkan.",
    },
    start: {
      open: "Mulai siklus",
      question: (name: string) => `Mulai ${name} sekarang?`,
      detail:
        "Siklus dapat dimulai kapan saja, terlepas dari tanggalnya, dan ini tidak dapat Anda urungkan.",
      submit: "Mulai",
      submitting: "Memulai",
      cancel: "Batal",
      started: (name: string) => `${name} sekarang aktif.`,
    },
    remove: {
      submit: "Hapus",
      question: (name: string) => `Hapus ${name}? Item kerjanya tetap ada di proyek.`,
    },
    property: {
      open: "Tambahkan ke siklus",
      choose: "Pilih siklus",
      plan: "Siklus",
      loading: "Memuat siklus",
      noOther: "Tidak ada siklus lain yang dapat memuat item kerja ini.",
      missing: "Pilih siklus dahulu.",
      gone: "Tidak ada yang diubah, karena siklusnya sudah tidak ada atau tidak dapat Anda buka lagi.",
      inActiveCycle:
        "Tidak ada yang diubah. Item kerja ini sudah berada di siklus aktif lain, dan hanya dapat berada di satu siklus aktif.",
    },
  },
});
