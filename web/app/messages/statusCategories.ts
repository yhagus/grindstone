import type { CategoryEffect } from "~/utils/statusCategories";

/** How reports count each category. The names of the categories say nothing about it. */
const effects = defineMessages<Record<CategoryEffect, string>>({
  en: {
    not_started: "Not started",
    in_progress: "In progress",
    completed: "Completed",
    cancelled: "Cancelled",
  },
  id: {
    not_started: "Belum dimulai",
    in_progress: "Sedang berjalan",
    completed: "Selesai",
    cancelled: "Dibatalkan",
  },
});

/** The setting of a category that causes each effect. */
const flags = defineMessages<Record<CategoryEffect, string>>({
  en: {
    not_started: "No flag",
    in_progress: "Flag: Started",
    completed: "Flag: Completed",
    cancelled: "Flag: Cancelled",
  },
  id: {
    not_started: "Tanpa penanda",
    in_progress: "Penanda: Dimulai",
    completed: "Penanda: Selesai",
    cancelled: "Penanda: Dibatalkan",
  },
});

/** The status categories of a workspace. */
export const statusCategoryMessages = defineMessages({
  en: {
    title: "Status categories",
    detail: (workspace: string) =>
      `Categories group the statuses of the workflows in ${workspace} and decide how reports count the work in them.`,
    readOnly: "You can see the categories but not change them.",
    loading: "Loading the categories",
    effects: effects.en,
    flags: flags.en,
    countsAs: (effect: string) => `Counts as: ${effect}`,
    list: {
      title: "All categories",
      order: "Order",
      empty: "This workspace has no status categories.",
      save: "Save order",
      saving: "Saving order",
      saved: "The order is saved.",
      unsaved: "The new order is not saved yet.",
      discard: "Discard my order",
      changedMeanwhile:
        "Somebody changed the order in the meantime, so yours is not saved yet. The list now shows the current categories in your order. Check it, then save again.",
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 100 characters.",
      nameTaken: "Another category in this workspace has this name. Choose another one.",
      color: "Color",
      colorHint: "A number sign and six hexadecimal digits, such as #30a46c.",
      colorInvalid: "Enter a number sign and six hexadecimal digits, such as #30a46c.",
      effect: "Counts in reports as",
      effectHint: "Only this choice decides how the work counts, whatever the name says.",
      effectInvalid:
        "Nothing was saved. A category can count in only one way. Choose one, then save again.",
    },
    create: {
      title: "Create a category",
      hint: "It becomes the last one.",
      submit: "Create category",
      submitting: "Creating category",
      created: (category: string) => `The category ${category} is created.`,
      full: (most: number) =>
        `This workspace has ${most} categories, which is the most it can have. Delete one before you create another.`,
    },
    edit: {
      open: "Edit",
      title: (category: string) => `Edit ${category}`,
      submit: "Save changes",
      submitting: "Saving changes",
      saved: (category: string) => `The changes to ${category} are saved.`,
      changedMeanwhile:
        "Somebody changed this category in the meantime, so nothing is saved yet. The form now shows the current category with your changes on top. Check it, then save again.",
      storedNow: (value: string) => `Stored now: ${value}`,
    },
    remove: {
      submit: "Delete",
      question: (category: string) => `Delete the category ${category}? This cannot be undone.`,
      removed: (category: string) => `The category ${category} is deleted.`,
      gone: (category: string) => `Somebody deleted the category ${category} in the meantime.`,
      /** For the refusal STATUS_CATEGORY_IN_USE, which the API gives once workflows have statuses. */
      inUse: "This category is in use. Give the statuses in it another category first.",
    },
  },
  id: {
    title: "Kategori status",
    detail: (workspace: string) =>
      `Kategori mengelompokkan status alur kerja di ${workspace} dan menentukan bagaimana laporan menghitung pekerjaan di dalamnya.`,
    readOnly: "Anda dapat melihat kategori, tetapi tidak dapat mengubahnya.",
    loading: "Memuat kategori",
    effects: effects.id,
    flags: flags.id,
    countsAs: (effect: string) => `Dihitung sebagai: ${effect}`,
    list: {
      title: "Semua kategori",
      order: "Urutan",
      empty: "Ruang kerja ini tidak memiliki kategori status.",
      save: "Simpan urutan",
      saving: "Menyimpan urutan",
      saved: "Urutan sudah disimpan.",
      unsaved: "Urutan baru belum disimpan.",
      discard: "Buang urutan saya",
      changedMeanwhile:
        "Seseorang sudah mengubah urutan sementara itu, jadi urutan Anda belum disimpan. Daftar sekarang menampilkan kategori terbaru dalam urutan Anda. Periksa dahulu, lalu simpan lagi.",
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 100 karakter.",
      nameTaken: "Kategori lain di ruang kerja ini memakai nama ini. Pilih nama lain.",
      color: "Warna",
      colorHint: "Tanda pagar dan enam digit heksadesimal, misalnya #30a46c.",
      colorInvalid: "Masukkan tanda pagar dan enam digit heksadesimal, misalnya #30a46c.",
      effect: "Dihitung dalam laporan sebagai",
      effectHint: "Hanya pilihan ini yang menentukan cara pekerjaan dihitung, apa pun namanya.",
      effectInvalid:
        "Tidak ada yang disimpan. Sebuah kategori hanya dapat dihitung dengan satu cara. Pilih satu, lalu simpan lagi.",
    },
    create: {
      title: "Buat kategori baru",
      hint: "Kategori ini menjadi yang terakhir.",
      submit: "Buat kategori",
      submitting: "Membuat kategori",
      created: (category: string) => `Kategori ${category} sudah dibuat.`,
      full: (most: number) =>
        `Ruang kerja ini memiliki ${most} kategori, yaitu jumlah terbanyak yang dimungkinkan. Hapus salah satu sebelum membuat yang lain.`,
    },
    edit: {
      open: "Ubah",
      title: (category: string) => `Ubah ${category}`,
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      saved: (category: string) => `Perubahan pada ${category} sudah disimpan.`,
      changedMeanwhile:
        "Seseorang sudah mengubah kategori ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan kategori terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      storedNow: (value: string) => `Tersimpan sekarang: ${value}`,
    },
    remove: {
      submit: "Hapus",
      question: (category: string) =>
        `Hapus kategori ${category}? Tindakan ini tidak dapat dibatalkan.`,
      removed: (category: string) => `Kategori ${category} sudah dihapus.`,
      gone: (category: string) => `Seseorang sudah menghapus kategori ${category} sementara itu.`,
      inUse: "Kategori ini sedang dipakai. Beri dahulu status di dalamnya kategori lain.",
    },
  },
});
