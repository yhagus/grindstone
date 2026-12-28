import type { ModuleContent, ModuleStatus } from "~/utils/modules";

const statuses = defineMessages<Record<ModuleStatus, string>>({
  en: {
    BACKLOG: "Backlog",
    PLANNED: "Planned",
    IN_PROGRESS: "In progress",
    PAUSED: "Paused",
    COMPLETED: "Completed",
    CANCELLED: "Cancelled",
  },
  id: {
    BACKLOG: "Backlog",
    PLANNED: "Direncanakan",
    IN_PROGRESS: "Sedang berjalan",
    PAUSED: "Dijeda",
    COMPLETED: "Selesai",
    CANCELLED: "Dibatalkan",
  },
});

/** Why the API did not accept a field. */
const invalid = defineMessages<Record<keyof ModuleContent, string>>({
  en: {
    name: "Enter a name of up to 100 characters. If yours is one, the project already has 200 modules that are not archived, which is the most it can have.",
    description: "Enter a description of up to 50,000 characters.",
    status: "Choose a status.",
    leadId: "Choose somebody who can open this project.",
    memberIds: "Choose up to 100 people who can open this project.",
    startDate: "Enter a valid date.",
    dueDate: "Enter a valid date that is not before the start date.",
    links: "Give every link a title of up to 200 characters and an address.",
  },
  id: {
    name: "Masukkan nama sepanjang paling banyak 100 karakter. Jika nama Anda sudah sesuai, proyek ini sudah memiliki 200 modul yang belum diarsipkan, yaitu jumlah terbanyak yang dimungkinkan.",
    description: "Masukkan deskripsi sepanjang paling banyak 50.000 karakter.",
    status: "Pilih status.",
    leadId: "Pilih orang yang dapat membuka proyek ini.",
    memberIds: "Pilih paling banyak 100 orang yang dapat membuka proyek ini.",
    startDate: "Masukkan tanggal yang valid.",
    dueDate: "Masukkan tanggal valid yang tidak mendahului tanggal mulai.",
    links: "Beri setiap tautan judul sepanjang paling banyak 200 karakter dan sebuah alamat.",
  },
});

/** The modules of a project: their list, their pages and the property of a work item. */
export const moduleMessages = defineMessages({
  en: {
    title: "Modules",
    titleOf: (project: string) => `Modules of ${project}`,
    detail:
      "A module groups the work for one deliverable. A work item can be in several modules, whatever its list or cycle.",
    limited:
      "You can open only a part of this project. You find the modules that have a work item that you may view, and the numbers count only such work items.",
    filter: "Show modules",
    filters: { active: "Active", archived: "Archived" },
    statuses: statuses.en,
    loading: "Loading the modules",
    loadingPeople: "Loading the members",
    empty: { active: "There are no active modules.", archived: "There are no archived modules." },
    emptyLimited: "No module here has a work item that you may view.",
    period: (start: string, due: string) => `${start} to ${due}`,
    from: (start: string) => `From ${start}`,
    until: (due: string) => `Until ${due}`,
    noDates: "No dates",
    ledBy: (name: string) => `Lead: ${name}`,
    completedOf: (completed: number, total: number) =>
      `${completed} of ${total} work items completed`,
    noItems: "No work items",
    fields: {
      name: "Name",
      description: "Description (optional)",
      status: "Status",
      lead: "Lead",
      members: "Members",
      startDate: "Start date (optional)",
      dueDate: "Due date (optional)",
    },
    dates: "Dates",
    storedNow: (value: string) => `Saved now: ${value}`,
    nobody: "Nobody",
    nothing: "Nothing",
    invalid: invalid.en,
    links: {
      title: "Links",
      detail: "Pages that belong to the module, such as a design. They open in a new tab.",
      unnamed: (position: number) => `Link ${position}`,
      name: "Title",
      url: "Address",
      urlInvalid: "Enter an address that starts with http:// or https://.",
      add: "Add link",
      full: (most: number) => `A module can have up to ${most} links.`,
      remove: "Remove",
      removeNamed: (link: string) => `Remove: ${link}`,
    },
    refused: {
      changedMeanwhile:
        "Somebody changed this module in the meantime, so nothing is saved yet. You now see the current state, with your changes on top if you made any. Check it, then try again.",
      archived:
        "Nothing was changed, because this module is archived. It has to be restored first.",
      itemsUnavailable:
        "Nothing was added. A work item is no longer available to you, or it is in another project now. Remove it from your choice.",
    },
    create: {
      title: "Create a module",
      submit: "Create module",
      submitting: "Creating the module",
      created: (name: string) => `${name} is created.`,
    },
    page: {
      loading: "Loading the module",
      unavailable: {
        title: "This module is not available",
        detail: "It does not exist, or you do not have access to it.",
        back: "Go to the modules",
      },
      details: "Details",
      progress: "Progress",
      progressDetail:
        "Counts the work items of the module that you may view, without the archived ones.",
      noItems: "The module has no work items that you may view.",
      edit: "Edit module",
      submit: "Save changes",
      submitting: "Saving changes",
      cancel: "Cancel",
      saved: "The changes are saved.",
    },
    archive: {
      submit: "Archive",
      done: (name: string) => `${name} is archived.`,
      title: (date: string) => `Archived on ${date}`,
      detail: "Nobody can change this module. Its work items stay in the project and can be used.",
      restore: "Restore",
      restored: (name: string) => `${name} is restored.`,
    },
    remove: {
      submit: "Delete",
      question: (name: string) =>
        `Delete ${name}? Its work items stay in the project. You cannot get the module back.`,
    },
    /** The property of a work item. */
    property: {
      open: "Add to a module",
      choose: "Choose a module",
      plan: "Module",
      loading: "Loading the modules",
      noOther: "There is no other module that you could add this work item to.",
      missing: "Choose a module first.",
      gone: "Nothing was changed, because the module no longer exists or you can no longer open it.",
    },
  },
  id: {
    title: "Modul",
    titleOf: (project: string) => `Modul ${project}`,
    detail:
      "Modul mengelompokkan pekerjaan untuk satu hasil. Item kerja dapat berada di beberapa modul, apa pun daftar atau siklusnya.",
    limited:
      "Anda hanya dapat membuka sebagian dari proyek ini. Anda menemukan modul yang memiliki item kerja yang dapat Anda lihat, dan jumlahnya hanya menghitung item kerja tersebut.",
    filter: "Tampilkan modul",
    filters: { active: "Aktif", archived: "Diarsipkan" },
    statuses: statuses.id,
    loading: "Memuat modul",
    loadingPeople: "Memuat anggota",
    empty: {
      active: "Tidak ada modul yang aktif.",
      archived: "Tidak ada modul yang diarsipkan.",
    },
    emptyLimited: "Tidak ada modul di sini dengan item kerja yang dapat Anda lihat.",
    period: (start: string, due: string) => `${start} sampai ${due}`,
    from: (start: string) => `Mulai ${start}`,
    until: (due: string) => `Sampai ${due}`,
    noDates: "Tanpa tanggal",
    ledBy: (name: string) => `Penanggung jawab: ${name}`,
    completedOf: (completed: number, total: number) =>
      `${completed} dari ${total} item kerja selesai`,
    noItems: "Tidak ada item kerja",
    fields: {
      name: "Nama",
      description: "Deskripsi (opsional)",
      status: "Status",
      lead: "Penanggung jawab",
      members: "Anggota",
      startDate: "Tanggal mulai (opsional)",
      dueDate: "Tenggat (opsional)",
    },
    dates: "Tanggal",
    storedNow: (value: string) => `Yang tersimpan sekarang: ${value}`,
    nobody: "Tidak ada",
    nothing: "Tidak ada",
    invalid: invalid.id,
    links: {
      title: "Tautan",
      detail: "Halaman yang berkaitan dengan modul, misalnya desain. Tautan dibuka di tab baru.",
      unnamed: (position: number) => `Tautan ${position}`,
      name: "Judul",
      url: "Alamat",
      urlInvalid: "Masukkan alamat yang diawali dengan http:// atau https://.",
      add: "Tambahkan tautan",
      full: (most: number) => `Modul dapat memiliki paling banyak ${most} tautan.`,
      remove: "Hapus",
      removeNamed: (link: string) => `Hapus: ${link}`,
    },
    refused: {
      changedMeanwhile:
        "Seseorang sudah mengubah modul ini sementara itu, jadi belum ada yang disimpan. Anda sekarang melihat keadaan terbaru, dengan perubahan Anda di atasnya jika ada. Periksa dahulu, lalu coba lagi.",
      archived:
        "Tidak ada yang diubah, karena modul ini diarsipkan. Modul harus dipulihkan dahulu.",
      itemsUnavailable:
        "Tidak ada yang ditambahkan. Ada item kerja yang tidak lagi tersedia bagi Anda, atau sekarang berada di proyek lain. Hapus item itu dari pilihan Anda.",
    },
    create: {
      title: "Buat modul",
      submit: "Buat modul",
      submitting: "Membuat modul",
      created: (name: string) => `${name} sudah dibuat.`,
    },
    page: {
      loading: "Memuat modul",
      unavailable: {
        title: "Modul ini tidak tersedia",
        detail: "Modul ini tidak ada, atau Anda tidak memiliki akses ke sana.",
        back: "Ke daftar modul",
      },
      details: "Rincian",
      progress: "Kemajuan",
      progressDetail:
        "Menghitung item kerja dalam modul ini yang dapat Anda lihat, tanpa yang diarsipkan.",
      noItems: "Modul ini tidak memiliki item kerja yang dapat Anda lihat.",
      edit: "Ubah modul",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      cancel: "Batal",
      saved: "Perubahan sudah disimpan.",
    },
    archive: {
      submit: "Arsipkan",
      done: (name: string) => `${name} sudah diarsipkan.`,
      title: (date: string) => `Diarsipkan pada ${date}`,
      detail:
        "Tidak ada yang dapat mengubah modul ini. Item kerjanya tetap ada di proyek dan dapat digunakan.",
      restore: "Pulihkan",
      restored: (name: string) => `${name} sudah dipulihkan.`,
    },
    remove: {
      submit: "Hapus",
      question: (name: string) =>
        `Hapus ${name}? Item kerjanya tetap ada di proyek. Modul ini tidak dapat dikembalikan.`,
    },
    property: {
      open: "Tambahkan ke modul",
      choose: "Pilih modul",
      plan: "Modul",
      loading: "Memuat modul",
      noOther: "Tidak ada modul lain yang dapat memuat item kerja ini.",
      missing: "Pilih modul dahulu.",
      gone: "Tidak ada yang diubah, karena modulnya sudah tidak ada atau tidak dapat Anda buka lagi.",
    },
  },
});
