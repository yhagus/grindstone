import type { ListWorkflow } from "~/utils/workflows";

/** Where the workflow of a list comes from. */
const sources = defineMessages<Record<ListWorkflow["source"], string>>({
  en: {
    list: "This list has a workflow of its own. It stays when the default of the project changes.",
    project: "This list follows the default workflow of its project.",
    none: "This list has no workflow, because it has none of its own and its project has no default.",
  },
  id: {
    list: "Daftar ini memiliki alur kerja sendiri. Alur kerja itu tetap berlaku ketika bawaan proyek berubah.",
    project: "Daftar ini mengikuti alur kerja bawaan proyeknya.",
    none: "Daftar ini tidak memiliki alur kerja, karena tidak memiliki alur kerja sendiri dan proyeknya tidak memiliki alur kerja bawaan.",
  },
});

/** The workflows of a workspace: the list, creation, the page of one and the workflow of a list. */
export const workflowMessages = defineMessages({
  en: {
    title: "Workflows",
    detail: (workspace: string) =>
      `The workflows of ${workspace}. Projects and lists share them, and each decides which statuses their work can have.`,
    notPermitted:
      "You do not have permission to see the workflows of this workspace. Ask somebody who manages its roles for access.",
    changedMeanwhile:
      "Somebody changed this workflow in the meantime, so your change is not saved yet. The page now shows the current workflow with your change on top. Check it, then save again.",
    storedNow: (value: string) => (value ? `Stored now: ${value}` : "Stored now: nothing"),
    categories: {
      title: "Status categories",
      detail: "Every status belongs to a category, which decides how reports count its work.",
      open: "Open the status categories",
      missing: "A status needs a category, and this workspace has none. Create a category first.",
    },
    list: {
      title: "All workflows",
      loading: "Loading the workflows",
      empty: "This workspace has no workflows yet.",
      statuses: (count: number) => (count === 1 ? "1 status" : `${count} statuses`),
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 100 characters.",
      nameTaken: "Another workflow in this workspace has this name. Choose another one.",
      description: "Description (optional)",
      descriptionInvalid: "Enter a description of up to 2,000 characters.",
    },
    create: {
      title: "Create a workflow",
      statuses: "First statuses (optional)",
      statusesHint: "You can also add and change them later.",
      noStatuses: "No statuses yet.",
      addStatus: "Add a status",
      removeStatus: (status: string) => `Remove ${status}`,
      remove: "Remove",
      unnamedStatus: (place: number) => `Status ${place}`,
      full: (most: number) => `A workflow can have at most ${most} statuses.`,
      sameStatusName:
        "Nothing was created, because two statuses have the same name. Give each its own name.",
      statusesInvalid: "Nothing was created. Check the statuses below.",
      submit: "Create workflow",
      submitting: "Creating workflow",
    },
    workflow: {
      loading: "Loading the workflow",
      detail: (workspace: string) => `A workflow of ${workspace}.`,
      missing: "This workflow does not exist",
      missingDetail: "It may have been deleted.",
      backToList: "Go to the workflows",
      readOnly: "You can see this workflow but not change it.",
      details: "Name and description",
      submit: "Save changes",
      submitting: "Saving changes",
      discard: "Discard changes",
      unsaved: "There are unsaved changes.",
      saved: "The changes are saved.",
    },
    status: {
      title: "Statuses",
      order: "Order of the statuses",
      empty: "This workflow has no statuses.",
      category: "Category",
      categoryHint: "Only the category decides how reports count the work in this status.",
      categoryGone: "This category no longer exists. Choose another one.",
      categoryOf: (category: string) => `Category: ${category}`,
      nameTaken: "Another status of this workflow has this name. Choose another one.",
      orderChanged:
        "Somebody changed the order in the meantime, so yours is not saved yet. The list shows the current statuses in your order. Check it, then save again.",
      create: "Add a status",
      createHint: "It becomes the last one.",
      full: (most: number) => `This workflow has ${most} statuses, which is the most it can have.`,
      submitting: "Adding the status",
      created: (status: string) => `The status ${status} is added.`,
      edit: "Edit",
      editTitle: (status: string) => `Edit ${status}`,
      saved: (status: string) => `The changes to ${status} are saved.`,
    },
    remove: {
      title: "Delete this workflow",
      detail: "Only a workflow that no project and no list uses can be deleted.",
      submit: "Delete workflow",
      question: (workflow: string) =>
        `Delete the workflow ${workflow} with its statuses? This cannot be undone.`,
      done: (workflow: string) => `The workflow ${workflow} is deleted.`,
      inUse:
        "This workflow is in use. A project has it as its default, or a list has it as its own. That can also be one in the Trash, or one that you cannot open. Choose another workflow there first.",
    },
    ofList: {
      title: "Workflow",
      loading: "Loading the workflow of this list",
      sources: sources.en,
    },
  },
  id: {
    title: "Alur kerja",
    detail: (workspace: string) =>
      `Alur kerja di ${workspace}. Proyek dan daftar memakainya bersama, dan masing-masing menentukan status yang dapat dimiliki pekerjaannya.`,
    notPermitted:
      "Anda tidak memiliki izin untuk melihat alur kerja ruang kerja ini. Minta akses kepada orang yang mengelola perannya.",
    changedMeanwhile:
      "Seseorang sudah mengubah alur kerja ini sementara itu, jadi perubahan Anda belum disimpan. Halaman sekarang menampilkan alur kerja terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
    storedNow: (value: string) =>
      value ? `Tersimpan sekarang: ${value}` : "Tersimpan sekarang: kosong",
    categories: {
      title: "Kategori status",
      detail:
        "Setiap status termasuk dalam satu kategori, yang menentukan bagaimana laporan menghitung pekerjaannya.",
      open: "Buka kategori status",
      missing:
        "Status memerlukan kategori, dan ruang kerja ini belum memilikinya. Buat kategori terlebih dahulu.",
    },
    list: {
      title: "Semua alur kerja",
      loading: "Memuat alur kerja",
      empty: "Ruang kerja ini belum memiliki alur kerja.",
      statuses: (count: number) => `${count} status`,
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 100 karakter.",
      nameTaken: "Alur kerja lain di ruang kerja ini memakai nama ini. Pilih nama lain.",
      description: "Deskripsi (opsional)",
      descriptionInvalid: "Masukkan deskripsi sepanjang paling banyak 2.000 karakter.",
    },
    create: {
      title: "Buat alur kerja baru",
      statuses: "Status awal (opsional)",
      statusesHint: "Anda juga dapat menambah dan mengubahnya nanti.",
      noStatuses: "Belum ada status.",
      addStatus: "Tambah status",
      removeStatus: (status: string) => `Hapus ${status}`,
      remove: "Hapus",
      unnamedStatus: (place: number) => `Status ${place}`,
      full: (most: number) => `Alur kerja dapat memiliki paling banyak ${most} status.`,
      sameStatusName:
        "Tidak ada yang dibuat, karena dua status memiliki nama yang sama. Beri masing-masing nama sendiri.",
      statusesInvalid: "Tidak ada yang dibuat. Periksa status di bawah.",
      submit: "Buat alur kerja",
      submitting: "Membuat alur kerja",
    },
    workflow: {
      loading: "Memuat alur kerja",
      detail: (workspace: string) => `Alur kerja di ${workspace}.`,
      missing: "Alur kerja ini tidak ada",
      missingDetail: "Mungkin sudah dihapus.",
      backToList: "Ke daftar alur kerja",
      readOnly: "Anda dapat melihat alur kerja ini, tetapi tidak dapat mengubahnya.",
      details: "Nama dan deskripsi",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      discard: "Buang perubahan",
      unsaved: "Ada perubahan yang belum disimpan.",
      saved: "Perubahan sudah disimpan.",
    },
    status: {
      title: "Status",
      order: "Urutan status",
      empty: "Alur kerja ini tidak memiliki status.",
      category: "Kategori",
      categoryHint:
        "Hanya kategori yang menentukan bagaimana laporan menghitung pekerjaan dalam status ini.",
      categoryGone: "Kategori ini sudah tidak ada. Pilih yang lain.",
      categoryOf: (category: string) => `Kategori: ${category}`,
      nameTaken: "Status lain di alur kerja ini memakai nama ini. Pilih nama lain.",
      orderChanged:
        "Seseorang sudah mengubah urutan sementara itu, jadi urutan Anda belum disimpan. Daftar menampilkan status terbaru dalam urutan Anda. Periksa dahulu, lalu simpan lagi.",
      create: "Tambah status",
      createHint: "Status ini menjadi yang terakhir.",
      full: (most: number) =>
        `Alur kerja ini memiliki ${most} status, yaitu jumlah terbanyak yang dimungkinkan.`,
      submitting: "Menambahkan status",
      created: (status: string) => `Status ${status} sudah ditambahkan.`,
      edit: "Ubah",
      editTitle: (status: string) => `Ubah ${status}`,
      saved: (status: string) => `Perubahan pada ${status} sudah disimpan.`,
    },
    remove: {
      title: "Hapus alur kerja ini",
      detail: "Hanya alur kerja yang tidak dipakai proyek atau daftar mana pun yang dapat dihapus.",
      submit: "Hapus alur kerja",
      question: (workflow: string) =>
        `Hapus alur kerja ${workflow} beserta statusnya? Tindakan ini tidak dapat dibatalkan.`,
      done: (workflow: string) => `Alur kerja ${workflow} sudah dihapus.`,
      inUse:
        "Alur kerja ini sedang dipakai. Sebuah proyek menjadikannya bawaan, atau sebuah daftar memakainya sendiri. Itu bisa juga yang ada di Sampah, atau yang tidak dapat Anda buka. Pilih dahulu alur kerja lain di sana.",
    },
    ofList: {
      title: "Alur kerja",
      loading: "Memuat alur kerja daftar ini",
      sources: sources.id,
    },
  },
});
