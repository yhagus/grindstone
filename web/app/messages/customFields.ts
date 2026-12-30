import type { CustomFieldType } from "~/utils/customFields";

import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

const catalog = {
  en: describeCatalogInEnglish("field", "fields", "workspace"),
  id: describeCatalogInIndonesian("bidang", "workspace"),
};

const types = defineMessages<Record<CustomFieldType, string>>({
  en: {
    text: "Text on one line",
    long_text: "Long text",
    url: "Web address",
    email: "Email address",
    number: "Number",
    currency: "Amount of money",
    percentage: "Percentage",
    date: "Date",
    date_time: "Date and time",
    checkbox: "Yes or no",
    select: "One option",
    multi_select: "Several options",
    user: "One person",
    users: "Several people",
    work_items: "Other work items",
  },
  id: {
    text: "Teks satu baris",
    long_text: "Teks panjang",
    url: "Alamat web",
    email: "Alamat email",
    number: "Angka",
    currency: "Jumlah uang",
    percentage: "Persentase",
    date: "Tanggal",
    date_time: "Tanggal dan waktu",
    checkbox: "Ya atau tidak",
    select: "Satu opsi",
    multi_select: "Beberapa opsi",
    user: "Satu orang",
    users: "Beberapa orang",
    work_items: "Item kerja lain",
  },
});

/** The custom fields that a workspace defines, and the inputs for their values. */
export const customFieldMessages = defineMessages({
  en: {
    ...catalog.en,
    title: "Custom fields",
    detail: (workspace: string) =>
      `What work items in ${workspace} can record beyond the standard fields. Projects and lists choose which of these fields they use.`,
    types: types.en,
    keyOf: (key: string) => `Key: ${key}`,
    list: { ...catalog.en.list, title: "Fields", order: "Fields by name" },
    create: {
      ...catalog.en.create,
      hint: "No work item has it until a project or list uses it.",
    },
    edit: {
      ...catalog.en.edit,
      inUse:
        "Nothing is saved, because a default or a value still uses an option that you removed, or is outside the new limits. It can also be in the Trash. Change that first, or keep the option and the limits.",
      rejected: "Nothing is saved yet. Correct the marked fields.",
    },
    remove: {
      ...catalog.en.remove,
      question: (name: string) =>
        `Delete the field ${name}? This cannot be undone. Roles also lose their permissions for this field.`,
      inUse:
        "This field is still needed. A project or list uses it, possibly one in the Trash, a transition requires it, or an intake form asks for it.",
    },
    definition: {
      type: "Type",
      typeHint: "The type cannot be changed later.",
      key: "Key",
      keyHint:
        "Permissions and transitions refer to the field by this key. It cannot be changed later.",
      keyInvalid:
        "Start with a small letter, followed by up to 63 small letters, digits and underscores.",
      keyReserved:
        "This key is reserved for something that every work item has. Choose another one.",
      keyTaken: "Another field in this workspace has this key. Choose another one.",
      fixed: "The key and the type stay as they are.",
      options: "Options",
      noOptions: "No options yet.",
      addOption: "Add option",
      removeOption: "Remove",
      removeOptionNamed: (name: string) => `Remove the option ${name}`,
      unnamedOption: (place: number) => `Option ${place}`,
      optionName: "Option name",
      optionInvalid: "Enter a name of up to 100 characters that no other option has.",
      optionsMissing: "Add at least one option, each with a name and a color.",
      optionsFull: (most: number) => `A field can have at most ${most} options.`,
      currency: "Currency",
      chooseCurrency: "Choose one",
      currencyInvalid: "Choose a currency.",
      decimals: "Decimals",
      min: "Smallest value (optional)",
      max: "Largest value (optional)",
      limitHint: "Digits with a point before the decimals, such as 2.5.",
      limitInvalid: "Enter a number such as 2.5, with no more decimals than the field allows.",
      maxInvalid:
        "Enter a number such as 2.5 that is not below the smallest value, with no more decimals than the field allows.",
    },
    value: {
      required: (name: string) => `${name} (required)`,
      none: "No value",
      yes: "Yes",
      no: "No",
      loadingPeople: "Loading the members",
      unknownPerson: "Somebody who is no longer a member",
      noOptions: "There is nothing to choose.",
      /** For a required field without a value. */
      missing: "This list needs a value here.",
      notUsed: "This list does not use the field any more. The value can only be removed.",
      remove: (name: string) => `Remove the value of ${name}`,
      openLink: (name: string) => `Open the link in ${name}`,
      loading: "Loading the custom fields",
      timeZone: (zone: string) => `Time zone: ${zone}`,
      decimals: (most: number) => (most === 0 ? "Whole numbers" : `Up to ${most} decimals`),
      from: (min: string) => `from ${min}`,
      to: (max: string) => `up to ${max}`,
      /** For a value that the API does not accept. */
      invalid: {
        text: "Enter up to 1,000 characters.",
        long_text: "Enter up to 50,000 characters.",
        url: "Enter an address that starts with http:// or https://.",
        email: "Enter an email address, such as name@example.com.",
        number: "Enter a number such as 2.5 that this field allows.",
        currency: "Enter an amount such as 2.5 that this field allows, without the currency.",
        percentage: "Enter a number such as 2.5 that this field allows, without the percent sign.",
        date: "Enter a whole date.",
        date_time: "Enter a whole date and time.",
        checkbox: "Choose yes, no or no value.",
        select: "Choose one of the options.",
        multi_select: "Choose at most 50 of the options.",
        user: "Choose somebody who can view work items here.",
        users: "Choose at most 50 people who can all view work items here.",
        work_items: "Choose at most 20 work items that you can view.",
      } satisfies Record<CustomFieldType, string>,
    },
  },
  id: {
    ...catalog.id,
    title: "Bidang khusus",
    detail: (workspace: string) =>
      `Apa yang dapat dicatat item kerja di ${workspace} selain bidang standar. Proyek dan daftar memilih bidang mana yang mereka pakai.`,
    types: types.id,
    keyOf: (key: string) => `Kunci: ${key}`,
    list: { ...catalog.id.list, title: "Bidang", order: "Bidang menurut nama" },
    create: {
      ...catalog.id.create,
      hint: "Belum ada item kerja yang memilikinya sampai sebuah proyek atau daftar memakainya.",
    },
    edit: {
      ...catalog.id.edit,
      inUse:
        "Tidak ada yang disimpan, karena masih ada nilai bawaan atau nilai yang memakai opsi yang Anda hapus, atau yang berada di luar batas baru. Mungkin juga di Sampah. Ubah itu dahulu, atau pertahankan opsi dan batasnya.",
      rejected: "Belum ada yang disimpan. Perbaiki isian yang ditandai.",
    },
    remove: {
      ...catalog.id.remove,
      question: (name: string) =>
        `Hapus bidang ${name}? Tindakan ini tidak dapat dibatalkan. Peran juga kehilangan izinnya untuk bidang ini.`,
      inUse:
        "Bidang ini masih diperlukan. Ada proyek atau daftar yang memakainya, mungkin di Sampah, ada transisi yang mensyaratkannya, atau ada formulir permintaan yang menanyakannya.",
    },
    definition: {
      type: "Jenis",
      typeHint: "Jenis tidak dapat diubah nanti.",
      key: "Kunci",
      keyHint: "Izin dan transisi merujuk bidang dengan kunci ini. Kunci tidak dapat diubah nanti.",
      keyInvalid:
        "Awali dengan huruf kecil, diikuti paling banyak 63 huruf kecil, angka, dan garis bawah.",
      keyReserved:
        "Kunci ini dicadangkan untuk sesuatu yang dimiliki setiap item kerja. Pilih kunci lain.",
      keyTaken: "Bidang lain di ruang kerja ini memakai kunci ini. Pilih kunci lain.",
      fixed: "Kunci dan jenisnya tetap.",
      options: "Opsi",
      noOptions: "Belum ada opsi.",
      addOption: "Tambah opsi",
      removeOption: "Hapus",
      removeOptionNamed: (name: string) => `Hapus opsi ${name}`,
      unnamedOption: (place: number) => `Opsi ${place}`,
      optionName: "Nama opsi",
      optionInvalid:
        "Masukkan nama sepanjang paling banyak 100 karakter yang tidak dipakai opsi lain.",
      optionsMissing: "Tambahkan paling sedikit satu opsi, masing-masing dengan nama dan warna.",
      optionsFull: (most: number) => `Bidang dapat memiliki paling banyak ${most} opsi.`,
      currency: "Mata uang",
      chooseCurrency: "Pilih satu",
      currencyInvalid: "Pilih mata uang.",
      decimals: "Desimal",
      min: "Nilai terkecil (opsional)",
      max: "Nilai terbesar (opsional)",
      limitHint: "Angka dengan titik sebelum desimal, misalnya 2.5.",
      limitInvalid:
        "Masukkan angka seperti 2.5, dengan desimal tidak lebih banyak daripada yang diizinkan bidang ini.",
      maxInvalid:
        "Masukkan angka seperti 2.5 yang tidak lebih kecil dari nilai terkecil, dengan desimal tidak lebih banyak daripada yang diizinkan bidang ini.",
    },
    value: {
      required: (name: string) => `${name} (wajib)`,
      none: "Tanpa nilai",
      yes: "Ya",
      no: "Tidak",
      loadingPeople: "Memuat anggota",
      unknownPerson: "Seseorang yang bukan anggota lagi",
      noOptions: "Tidak ada yang dapat dipilih.",
      missing: "Daftar ini memerlukan nilai di sini.",
      notUsed: "Daftar ini tidak lagi memakai bidang ini. Nilainya hanya dapat dihapus.",
      remove: (name: string) => `Hapus nilai ${name}`,
      openLink: (name: string) => `Buka tautan di ${name}`,
      loading: "Memuat bidang khusus",
      timeZone: (zone: string) => `Zona waktu: ${zone}`,
      decimals: (most: number) => (most === 0 ? "Bilangan bulat" : `Paling banyak ${most} desimal`),
      from: (min: string) => `mulai dari ${min}`,
      to: (max: string) => `sampai ${max}`,
      invalid: {
        text: "Masukkan paling banyak 1.000 karakter.",
        long_text: "Masukkan paling banyak 50.000 karakter.",
        url: "Masukkan alamat yang diawali http:// atau https://.",
        email: "Masukkan alamat email, misalnya nama@example.com.",
        number: "Masukkan angka seperti 2.5 yang diizinkan bidang ini.",
        currency: "Masukkan jumlah seperti 2.5 yang diizinkan bidang ini, tanpa mata uang.",
        percentage: "Masukkan angka seperti 2.5 yang diizinkan bidang ini, tanpa tanda persen.",
        date: "Masukkan tanggal yang lengkap.",
        date_time: "Masukkan tanggal dan waktu yang lengkap.",
        checkbox: "Pilih ya, tidak, atau tanpa nilai.",
        select: "Pilih salah satu opsi.",
        multi_select: "Pilih paling banyak 50 opsi.",
        user: "Pilih orang yang dapat melihat item kerja di sini.",
        users: "Pilih paling banyak 50 orang yang semuanya dapat melihat item kerja di sini.",
        work_items: "Pilih paling banyak 20 item kerja yang dapat Anda lihat.",
      } satisfies Record<CustomFieldType, string>,
    },
  },
});
