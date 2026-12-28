import type { EstimationKind, EstimationUnit } from "~/utils/estimationScales";

import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

const kinds = defineMessages<Record<EstimationKind, string>>({
  en: {
    FIBONACCI: "Fibonacci points",
    LINEAR: "Linear points",
    T_SHIRT: "T-shirt sizes",
    HOURS: "Hours",
    DAYS: "Days",
    CUSTOM: "Custom values",
  },
  id: {
    FIBONACCI: "Poin Fibonacci",
    LINEAR: "Poin linear",
    T_SHIRT: "Ukuran kaus",
    HOURS: "Jam",
    DAYS: "Hari",
    CUSTOM: "Nilai khusus",
  },
});

/** What amounts count, after a number. */
const units = defineMessages<Record<EstimationUnit, string>>({
  en: { POINTS: "points", HOURS: "hours", DAYS: "days" },
  id: { POINTS: "poin", HOURS: "jam", DAYS: "hari" },
});

const scales = {
  en: describeCatalogInEnglish("estimation scale", "estimation scales", "workspace"),
  id: describeCatalogInIndonesian("skala estimasi", "workspace"),
};

/** The scales with which projects estimate work, and what comes of the estimates. */
export const estimationMessages = defineMessages({
  en: {
    title: "Estimation scales",
    detail:
      "A scale holds the values with which people estimate work. Each project uses one of them, or none.",
    texts: {
      ...scales.en,
      list: { ...scales.en.list, order: "All estimation scales" },
      create: { ...scales.en.create, title: "Create an estimation scale" },
      remove: {
        ...scales.en.remove,
        /** For the refusal ESTIMATION_SCALE_IN_USE. */
        inUse:
          "This scale is still needed. A project uses it, or work items have one of its values, possibly some in the Trash, some that you cannot open or some in a project that has another scale now.",
      },
    },
    kind: "Kind",
    kindHint: "You cannot change this once the scale exists.",
    kindFixed: (kind: string) => `Kind: ${kind}. This cannot be changed.`,
    kinds: kinds.en,
    values: {
      title: "Values, in the order in which people find them",
      hint: "Work items keep their estimate when you change a label. A value that work items have cannot be removed or get another amount.",
      none: "The scale has no values yet.",
      unnamed: (place: number) => `Value ${place}`,
      label: "Label",
      amount: "Amount",
      amountIn: (unit: string) => `Amount in ${unit}`,
      amountOptional: "Amount (optional)",
      add: "Add value",
      remove: "Remove",
      removeNamed: (value: string) => `Remove ${value}`,
      full: (most: number) => `The scale has ${most} values, which is the most it can have.`,
      invalid: "Add at least one value, and give each one a label of up to 100 characters.",
      labelTaken: "Another value of this scale has this label. Choose another one.",
      amountInvalid: "Enter a number that is not below 0, such as 0.5.",
      customAmountInvalid:
        "Give every value a number that is not below 0, such as 0.5, or leave the amount of every value empty.",
      refused: "Nothing is saved yet. Check the values.",
      /** For the refusal ESTIMATION_VALUE_IN_USE. */
      inUse:
        "Nothing is saved yet. Work items have a value that you removed or gave another amount, possibly some in the Trash, some that you cannot open or some in a project that has another scale now. You can change the labels at any time.",
      withAmount: (label: string, amount: string) => `${label} (${amount})`,
    },
    units: units.en,
    project: {
      title: "Estimation",
      detail:
        "The scale with which people estimate the work items of this project. After a change, the work items keep their former estimates out of sight. They come back once you choose the former scale again.",
      scale: "Scale",
      none: "No estimation",
      noneHint: "The work items of this project have no estimates.",
      loading: "Loading the estimation scales",
      submit: "Save scale",
      submitting: "Saving scale",
      discard: "Discard changes",
      unsaved: "The scale is not saved yet.",
      saved: "The scale is saved.",
      changedMeanwhile:
        "Somebody changed this project in the meantime, so nothing is saved yet. The form now shows the current state with your change on top. Check it, then save again.",
      scaleGone:
        "Nothing is saved yet, because the scale no longer exists. The list now shows the current scales. Choose another one.",
    },
    progress: {
      title: "Progress",
      detail: "Counts the work items that you may view, without the archived ones.",
      loading: "Loading the progress",
      empty: "There are no work items to count yet.",
      estimated: { POINTS: "Points", HOURS: "Hours", DAYS: "Days", none: "Estimates" },
      completedOf: (completed: string, total: string) => `${completed} of ${total} completed`,
      unestimated: "Without an estimate",
      withoutCancelled: "The estimates leave out cancelled work items.",
      withoutSum: "The estimates of this scale have no amounts, so there is no sum of them.",
    },
  },
  id: {
    title: "Skala estimasi",
    detail:
      "Skala memuat nilai yang dipakai orang untuk mengestimasi pekerjaan. Setiap proyek memakai salah satunya, atau tidak sama sekali.",
    texts: {
      ...scales.id,
      list: { ...scales.id.list, order: "Semua skala estimasi" },
      remove: {
        ...scales.id.remove,
        inUse:
          "Skala ini masih diperlukan. Ada proyek yang memakainya, atau ada item kerja dengan salah satu nilainya, mungkin di Sampah, yang tidak dapat Anda buka, atau di proyek yang sekarang memakai skala lain.",
      },
    },
    kind: "Jenis",
    kindHint: "Ini tidak dapat Anda ubah setelah skalanya dibuat.",
    kindFixed: (kind: string) => `Jenis: ${kind}. Ini tidak dapat diubah.`,
    kinds: kinds.id,
    values: {
      title: "Nilai, dalam urutan yang dilihat orang",
      hint: "Item kerja tetap memiliki estimasinya saat Anda mengubah label. Nilai yang dimiliki item kerja tidak dapat dihapus atau diberi jumlah lain.",
      none: "Skala ini belum memiliki nilai.",
      unnamed: (place: number) => `Nilai ${place}`,
      label: "Label",
      amount: "Jumlah",
      amountIn: (unit: string) => `Jumlah dalam ${unit}`,
      amountOptional: "Jumlah (opsional)",
      add: "Tambah nilai",
      remove: "Hapus",
      removeNamed: (value: string) => `Hapus ${value}`,
      full: (most: number) =>
        `Skala ini memiliki ${most} nilai, yaitu jumlah terbanyak yang dimungkinkan.`,
      invalid:
        "Tambahkan paling sedikit satu nilai, dan beri masing-masing label sepanjang paling banyak 100 karakter.",
      labelTaken: "Nilai lain di skala ini memakai label ini. Pilih label lain.",
      amountInvalid: "Masukkan angka yang tidak kurang dari 0, misalnya 0.5.",
      customAmountInvalid:
        "Beri setiap nilai angka yang tidak kurang dari 0, misalnya 0.5, atau kosongkan jumlah semua nilai.",
      refused: "Belum ada yang disimpan. Periksa nilainya.",
      inUse:
        "Belum ada yang disimpan. Ada item kerja dengan nilai yang Anda hapus atau beri jumlah lain, mungkin di Sampah, yang tidak dapat Anda buka, atau di proyek yang sekarang memakai skala lain. Label dapat Anda ubah kapan saja.",
      withAmount: (label: string, amount: string) => `${label} (${amount})`,
    },
    units: units.id,
    project: {
      title: "Estimasi",
      detail:
        "Skala yang dipakai orang untuk mengestimasi item kerja di proyek ini. Setelah diganti, item kerja tetap menyimpan estimasi lamanya tanpa menampilkannya. Estimasi itu kembali begitu Anda memilih skala lama lagi.",
      scale: "Skala",
      none: "Tanpa estimasi",
      noneHint: "Item kerja di proyek ini tidak memiliki estimasi.",
      loading: "Memuat skala estimasi",
      submit: "Simpan skala",
      submitting: "Menyimpan skala",
      discard: "Buang perubahan",
      unsaved: "Skala ini belum disimpan.",
      saved: "Skala sudah disimpan.",
      changedMeanwhile:
        "Seseorang sudah mengubah proyek ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      scaleGone:
        "Belum ada yang disimpan, karena skala itu sudah tidak ada. Daftar sekarang menampilkan skala terbaru. Pilih yang lain.",
    },
    progress: {
      title: "Kemajuan",
      detail: "Menghitung item kerja yang dapat Anda lihat, tanpa yang diarsipkan.",
      loading: "Memuat kemajuan",
      empty: "Belum ada item kerja untuk dihitung.",
      estimated: { POINTS: "Poin", HOURS: "Jam", DAYS: "Hari", none: "Estimasi" },
      completedOf: (completed: string, total: string) => `${completed} dari ${total} selesai`,
      unestimated: "Tanpa estimasi",
      withoutCancelled: "Estimasi tidak mencakup item kerja yang dibatalkan.",
      withoutSum: "Estimasi pada skala ini tidak memiliki jumlah, jadi tidak ada totalnya.",
    },
  },
});
