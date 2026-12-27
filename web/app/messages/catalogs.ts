/** What the components of a catalog say, for every catalog in the same shape. */
export interface CatalogTexts {
  loading: string;
  list: {
    /** Above the entries, with the buttons that order them. */
    order: string;
    empty: string;
    readOnly: string;
    changedMeanwhile: string;
  };
  fields: {
    name: string;
    nameInvalid: string;
    nameTaken: string;
    color: string;
    colorHint: string;
    colorInvalid: string;
    description: string;
    descriptionInvalid: string;
  };
  create: {
    title: string;
    hint: string;
    submit: string;
    submitting: string;
    created: (name: string) => string;
    full: (most: number) => string;
  };
  edit: {
    open: string;
    title: (name: string) => string;
    submit: string;
    submitting: string;
    saved: (name: string) => string;
    changedMeanwhile: string;
    storedNow: (value: string) => string;
  };
  remove: {
    submit: string;
    question: (name: string) => string;
    removed: (name: string) => string;
    gone: (name: string) => string;
    /** For a refusal because something needs the entry. */
    inUse: string;
  };
}

type CatalogPlace = "workspace" | "project";

/** The texts of a catalog in English. `one` and `many` name its entries, such as "label" and "labels". */
export function describeCatalogInEnglish(
  one: string,
  many: string,
  place: CatalogPlace,
): CatalogTexts {
  return {
    loading: `Loading the ${many}`,
    list: {
      order: "Order",
      empty: `This ${place} has no ${many}.`,
      readOnly: `You can see the ${many} but not change them.`,
      changedMeanwhile: `Somebody changed the order in the meantime, so yours is not saved yet. The list now shows the current ${many} in your order. Check it, then save again.`,
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 100 characters.",
      nameTaken: `Another ${one} in this ${place} has this name. Choose another one.`,
      color: "Color",
      colorHint: "A number sign and six hexadecimal digits, such as #30a46c.",
      colorInvalid: "Enter a number sign and six hexadecimal digits, such as #30a46c.",
      description: "Description (optional)",
      descriptionInvalid: "Enter a description of up to 2,000 characters.",
    },
    create: {
      title: `Create a ${one}`,
      hint: "It becomes the last one.",
      submit: `Create ${one}`,
      submitting: `Creating ${one}`,
      created: (name) => `The ${one} ${name} is created.`,
      full: (most) =>
        `This ${place} has ${most} ${many}, which is the most it can have. Delete one before you create another.`,
    },
    edit: {
      open: "Edit",
      title: (name) => `Edit ${name}`,
      submit: "Save changes",
      submitting: "Saving changes",
      saved: (name) => `The changes to ${name} are saved.`,
      changedMeanwhile: `Somebody changed this ${one} in the meantime, so nothing is saved yet. The form now shows the current ${one} with your changes on top. Check it, then save again.`,
      storedNow: (value) => `Stored now: ${value}`,
    },
    remove: {
      submit: "Delete",
      question: (name) => `Delete the ${one} ${name}? This cannot be undone.`,
      removed: (name) => `The ${one} ${name} is deleted.`,
      gone: (name) => `Somebody deleted the ${one} ${name} in the meantime.`,
      inUse: `This ${one} is in use.`,
    },
  };
}

const PLACES_IN_INDONESIAN: Record<CatalogPlace, string> = {
  workspace: "ruang kerja",
  project: "proyek",
};

/** The texts of a catalog in Bahasa Indonesia. `one` names its entries, such as "label". */
export function describeCatalogInIndonesian(one: string, place: CatalogPlace): CatalogTexts {
  const placeName = PLACES_IN_INDONESIAN[place];
  const oneAtStart = capitalize(one);
  const placeAtStart = capitalize(placeName);
  return {
    loading: `Memuat ${one}`,
    list: {
      order: "Urutan",
      empty: `${placeAtStart} ini tidak memiliki ${one}.`,
      readOnly: `Anda dapat melihat ${one}, tetapi tidak dapat mengubahnya.`,
      changedMeanwhile: `Seseorang sudah mengubah urutan sementara itu, jadi urutan Anda belum disimpan. Daftar sekarang menampilkan ${one} terbaru dalam urutan Anda. Periksa dahulu, lalu simpan lagi.`,
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 100 karakter.",
      nameTaken: `${oneAtStart} lain di ${placeName} ini memakai nama ini. Pilih nama lain.`,
      color: "Warna",
      colorHint: "Tanda pagar dan enam digit heksadesimal, misalnya #30a46c.",
      colorInvalid: "Masukkan tanda pagar dan enam digit heksadesimal, misalnya #30a46c.",
      description: "Deskripsi (opsional)",
      descriptionInvalid: "Masukkan deskripsi sepanjang paling banyak 2.000 karakter.",
    },
    create: {
      title: `Buat ${one} baru`,
      hint: `${oneAtStart} ini menjadi yang terakhir.`,
      submit: `Buat ${one}`,
      submitting: `Membuat ${one}`,
      created: (name) => `${oneAtStart} ${name} sudah dibuat.`,
      full: (most) =>
        `${placeAtStart} ini memiliki ${most} ${one}, yaitu jumlah terbanyak yang dimungkinkan. Hapus salah satu sebelum membuat yang lain.`,
    },
    edit: {
      open: "Ubah",
      title: (name) => `Ubah ${name}`,
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      saved: (name) => `Perubahan pada ${name} sudah disimpan.`,
      changedMeanwhile: `Seseorang sudah mengubah ${one} ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan ${one} terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.`,
      storedNow: (value) => `Tersimpan sekarang: ${value}`,
    },
    remove: {
      submit: "Hapus",
      question: (name) => `Hapus ${one} ${name}? Tindakan ini tidak dapat dibatalkan.`,
      removed: (name) => `${oneAtStart} ${name} sudah dihapus.`,
      gone: (name) => `Seseorang sudah menghapus ${one} ${name} sementara itu.`,
      inUse: `${oneAtStart} ini sedang dipakai.`,
    },
  };
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}
