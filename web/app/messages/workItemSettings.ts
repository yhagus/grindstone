import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

const types = {
  en: describeCatalogInEnglish("type", "types", "workspace"),
  id: describeCatalogInIndonesian("jenis", "workspace"),
};
const priorities = {
  en: describeCatalogInEnglish("priority", "priorities", "workspace"),
  id: describeCatalogInIndonesian("prioritas", "workspace"),
};
const labels = {
  en: describeCatalogInEnglish("label", "labels", "project"),
  id: describeCatalogInIndonesian("label", "project"),
};

/** What the work items of a workspace can be, and which of that a project offers. */
export const workItemSettingsMessages = defineMessages({
  en: {
    title: "Work item settings",
    detail: (workspace: string) => `What people in ${workspace} can choose for their work items.`,
    navigation: "Pages of the work item settings",
    types: {
      title: "Types",
      detail:
        "A type says what kind of work an item is. Every project offers all of them, unless its settings select some. The name permits nothing.",
      texts: {
        ...types.en,
        remove: {
          ...types.en.remove,
          /** For the refusal WORK_ITEM_TYPE_IN_USE. */
          inUse:
            "This type is still needed. A project offers no other one, possibly a project in the Trash, or work items have this type.",
        },
      },
    },
    priorities: {
      title: "Priorities",
      detail:
        "The order is the rank: the first priority is the most urgent and the last one the least. The name says nothing about it.",
      texts: {
        ...priorities.en,
        list: { ...priorities.en.list, order: "Rank, most urgent first" },
        create: {
          ...priorities.en.create,
          hint: "It becomes the last one, which is the least urgent. Move it up afterwards to rank it higher.",
        },
        remove: {
          ...priorities.en.remove,
          /** For the refusal WORK_ITEM_PRIORITY_IN_USE. */
          inUse:
            "Work items have this priority, possibly some in the Trash or some that you cannot open. Give them another one first.",
        },
      },
    },
    labels: {
      title: "Labels",
      detail: "Only this project has these labels. Everybody finds them by name.",
      texts: {
        ...labels.en,
        list: { ...labels.en.list, order: "All labels" },
        create: { ...labels.en.create, hint: "The list shows it in its place by name." },
      },
    },
    project: {
      loading: "Loading the types and labels",
      types: {
        title: "Work item types",
        detail: "Which types people can choose for the work items of this project.",
        offer: "The project offers",
        offers: { every: "Every type of the workspace", selected: "Only the selected types" },
        offerHint: "Every type includes those that the workspace adds later.",
        selection: "Selected types",
        empty: "Select at least one type.",
        noTypes: "The workspace has no types.",
        submit: "Save types",
        submitting: "Saving types",
        discard: "Discard changes",
        unsaved: "The selection is not saved yet.",
        saved: "The selection is saved.",
        changedMeanwhile:
          "Somebody changed this project in the meantime, so nothing is saved yet. The selection now shows the current state with your changes on top. Check it, then save again.",
        typeGone:
          "Nothing is saved yet, because one of the types no longer exists. The selection now shows the current types. Check it, then save again.",
      },
      preview: {
        title: "What people can choose",
        detail: "These are the choices for a work item in this project.",
        unsaved: "The types include your selection, which is not saved yet.",
        priorities: "Priorities, most urgent first",
        none: "None",
      },
    },
  },
  id: {
    title: "Pengaturan item kerja",
    detail: (workspace: string) =>
      `Apa yang dapat dipilih orang di ${workspace} untuk item kerja mereka.`,
    navigation: "Halaman pengaturan item kerja",
    types: {
      title: "Jenis",
      detail:
        "Jenis menyatakan macam pekerjaan sebuah item. Setiap proyek menawarkan semuanya, kecuali pengaturannya memilih sebagian. Namanya tidak memberi izin apa pun.",
      texts: {
        ...types.id,
        remove: {
          ...types.id.remove,
          inUse:
            "Jenis ini masih diperlukan. Ada proyek yang tidak menawarkan jenis lain, mungkin proyek di Sampah, atau ada item kerja dengan jenis ini.",
        },
      },
    },
    priorities: {
      title: "Prioritas",
      detail:
        "Urutan adalah peringkatnya: prioritas pertama paling mendesak dan yang terakhir paling tidak mendesak. Namanya tidak menentukan hal itu.",
      texts: {
        ...priorities.id,
        list: { ...priorities.id.list, order: "Peringkat, paling mendesak lebih dahulu" },
        create: {
          ...priorities.id.create,
          hint: "Prioritas ini menjadi yang terakhir, yaitu yang paling tidak mendesak. Setelah itu, naikkan untuk memberinya peringkat lebih tinggi.",
        },
        remove: {
          ...priorities.id.remove,
          inUse:
            "Ada item kerja dengan prioritas ini, mungkin di Sampah atau yang tidak dapat Anda buka. Beri item itu prioritas lain terlebih dahulu.",
        },
      },
    },
    labels: {
      title: "Label",
      detail: "Label ini hanya ada di proyek ini. Semua orang melihatnya menurut nama.",
      texts: {
        ...labels.id,
        list: { ...labels.id.list, order: "Semua label" },
        create: {
          ...labels.id.create,
          hint: "Daftar menampilkannya di tempatnya menurut nama.",
        },
      },
    },
    project: {
      loading: "Memuat jenis dan label",
      types: {
        title: "Jenis item kerja",
        detail: "Jenis yang dapat dipilih orang untuk item kerja di proyek ini.",
        offer: "Proyek ini menawarkan",
        offers: { every: "Semua jenis di ruang kerja", selected: "Hanya jenis yang dipilih" },
        offerHint: "Semua jenis mencakup yang ditambahkan ruang kerja nanti.",
        selection: "Jenis yang dipilih",
        empty: "Pilih paling sedikit satu jenis.",
        noTypes: "Ruang kerja ini tidak memiliki jenis.",
        submit: "Simpan jenis",
        submitting: "Menyimpan jenis",
        discard: "Buang perubahan",
        unsaved: "Pilihan ini belum disimpan.",
        saved: "Pilihan sudah disimpan.",
        changedMeanwhile:
          "Seseorang sudah mengubah proyek ini sementara itu, jadi belum ada yang disimpan. Pilihan sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
        typeGone:
          "Belum ada yang disimpan, karena salah satu jenis sudah tidak ada. Pilihan sekarang menampilkan jenis terbaru. Periksa dahulu, lalu simpan lagi.",
      },
      preview: {
        title: "Yang dapat dipilih orang",
        detail: "Inilah pilihan untuk item kerja di proyek ini.",
        unsaved: "Jenisnya mencakup pilihan Anda yang belum disimpan.",
        priorities: "Prioritas, paling mendesak lebih dahulu",
        none: "Tidak ada",
      },
    },
  },
});
