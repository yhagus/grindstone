import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

const types = {
  en: describeCatalogInEnglish("type", "types", "workspace"),
  id: describeCatalogInIndonesian("jenis", "workspace"),
};
const priorities = {
  en: describeCatalogInEnglish("priority", "priorities", "workspace"),
  id: describeCatalogInIndonesian("prioritas", "workspace"),
};
const relationshipKinds = {
  en: describeCatalogInEnglish("kind of relationship", "kinds of relationships", "workspace"),
  id: describeCatalogInIndonesian("jenis hubungan", "workspace"),
};
const workspaceTemplates = {
  en: describeCatalogInEnglish("template", "templates", "workspace"),
  id: describeCatalogInIndonesian("templat", "workspace"),
};
const projectTemplates = {
  en: describeCatalogInEnglish("template", "templates", "project"),
  id: describeCatalogInIndonesian("templat", "project"),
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
    relationships: {
      title: "Relationships",
      detail:
        "A relationship links two work items, also of different projects. Its kind says what the one is to the other, and the name permits nothing.",
      texts: {
        ...relationshipKinds.en,
        list: { ...relationshipKinds.en.list, order: "All kinds" },
        fields: {
          ...relationshipKinds.en.fields,
          /** For the refusal RELATIONSHIP_KIND_NAME_TAKEN, which can be about either name. */
          nameTaken:
            "Another kind of relationship has one of these names, in either direction. Choose another one.",
        },
        remove: {
          ...relationshipKinds.en.remove,
          /** For the refusal RELATIONSHIP_KIND_IN_USE. */
          inUse:
            "This kind is still needed. Work items are linked with it, possibly some in the Trash or some that you cannot open, or a transition requires it.",
        },
      },
      direction: "What the two work items read",
      directionHint: "You cannot change this once the kind exists.",
      directionFixed: "This cannot be changed.",
      directions: {
        one: "Both read the same name",
        two: "Each reads a name of its own",
      },
      inverseName: "Name for the other work item",
      inverseNameHint: "If the first one reads “Blocks”, the other one could read “Blocked by”.",
      inverseNameInvalid:
        "Enter a name of up to 100 characters that is not the same as the first one.",
      namesInvalid: "Nothing is saved yet. Check the names.",
      otherReads: (name: string) => `The other work item reads: ${name}`,
      bothRead: "Both work items read this name.",
    },
    templates: {
      title: "Templates",
      workspace: {
        detail:
          "A template fills in the form for a new work item. Every list of the workspace offers these.",
        texts: {
          ...workspaceTemplates.en,
          list: { ...workspaceTemplates.en.list, order: "All templates" },
          create: {
            ...workspaceTemplates.en.create,
            hint: "The list shows it in its place by name.",
          },
        },
      },
      project: {
        detail:
          "A template fills in the form for a new work item. Only the lists of this project offer these, besides those of the workspace.",
        texts: {
          ...projectTemplates.en,
          list: { ...projectTemplates.en.list, order: "All templates" },
          create: {
            ...projectTemplates.en.create,
            hint: "The list shows it in its place by name.",
          },
        },
      },
      notPermitted:
        "You may not manage the templates of the workspace. The form for a new work item offers them where you can use them.",
      values: "What it fills in",
      valuesHint:
        "What you leave empty is not part of the template, and the form starts as usual there.",
      unset: "Not part of the template",
      statusHint: "Work starts in one of these statuses. Only lists with that workflow use it.",
      addField: "Add a custom field",
      addFieldHint:
        "Without a value, the template empties the field, even if the list has a default.",
      chooseField: "Choose a field",
      leaveOut: (field: string) => `Leave out ${field}`,
      valuesRefused:
        "Nothing is saved yet. Check the values that the template fills in. One of them is no longer possible here, or all of them together are too long.",
      fillsIn: (fields: string) => `Fills in: ${fields}`,
      fillsInNothing: "Fills in nothing yet.",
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
    relationships: {
      title: "Hubungan",
      detail:
        "Hubungan menautkan dua item kerja, juga dari proyek yang berbeda. Jenisnya menyatakan kaitan yang satu dengan yang lain, dan namanya tidak memberi izin apa pun.",
      texts: {
        ...relationshipKinds.id,
        list: { ...relationshipKinds.id.list, order: "Semua jenis" },
        fields: {
          ...relationshipKinds.id.fields,
          nameTaken:
            "Jenis hubungan lain memakai salah satu nama ini, dalam salah satu arah. Pilih nama lain.",
        },
        remove: {
          ...relationshipKinds.id.remove,
          inUse:
            "Jenis ini masih diperlukan. Ada item kerja yang ditautkan dengannya, mungkin di Sampah atau yang tidak dapat Anda buka, atau ada transisi yang mensyaratkannya.",
        },
      },
      direction: "Yang dibaca kedua item kerja",
      directionHint: "Ini tidak dapat Anda ubah setelah jenisnya dibuat.",
      directionFixed: "Ini tidak dapat diubah.",
      directions: {
        one: "Keduanya membaca nama yang sama",
        two: "Masing-masing membaca namanya sendiri",
      },
      inverseName: "Nama untuk item kerja lain",
      inverseNameHint:
        "Jika yang pertama membaca “Memblokir”, yang lain dapat membaca “Diblokir oleh”.",
      inverseNameInvalid:
        "Masukkan nama sepanjang paling banyak 100 karakter yang tidak sama dengan nama pertama.",
      namesInvalid: "Belum ada yang disimpan. Periksa namanya.",
      otherReads: (name: string) => `Item kerja lain membaca: ${name}`,
      bothRead: "Kedua item kerja membaca nama ini.",
    },
    templates: {
      title: "Templat",
      workspace: {
        detail:
          "Templat mengisi formulir untuk item kerja baru. Setiap daftar di ruang kerja menawarkan templat ini.",
        texts: {
          ...workspaceTemplates.id,
          list: { ...workspaceTemplates.id.list, order: "Semua templat" },
          create: {
            ...workspaceTemplates.id.create,
            hint: "Daftar menampilkannya di tempatnya menurut nama.",
          },
        },
      },
      project: {
        detail:
          "Templat mengisi formulir untuk item kerja baru. Hanya daftar di proyek ini yang menawarkannya, di samping templat ruang kerja.",
        texts: {
          ...projectTemplates.id,
          list: { ...projectTemplates.id.list, order: "Semua templat" },
          create: {
            ...projectTemplates.id.create,
            hint: "Daftar menampilkannya di tempatnya menurut nama.",
          },
        },
      },
      notPermitted:
        "Anda tidak dapat mengelola templat ruang kerja. Formulir untuk item kerja baru menawarkannya di tempat Anda dapat memakainya.",
      values: "Yang diisinya",
      valuesHint:
        "Yang Anda kosongkan bukan bagian dari templat, dan formulir dimulai seperti biasa di situ.",
      unset: "Bukan bagian dari templat",
      statusHint:
        "Pekerjaan dimulai dalam salah satu status ini. Hanya daftar dengan alur kerja itu yang memakainya.",
      addField: "Tambah bidang khusus",
      addFieldHint:
        "Tanpa nilai, templat mengosongkan bidang itu, walaupun daftar memiliki nilai bawaan.",
      chooseField: "Pilih bidang",
      leaveOut: (field: string) => `Keluarkan ${field}`,
      valuesRefused:
        "Belum ada yang disimpan. Periksa nilai yang diisi templat. Salah satunya tidak lagi dimungkinkan di sini, atau semuanya bersama-sama terlalu panjang.",
      fillsIn: (fields: string) => `Mengisi: ${fields}`,
      fillsInNothing: "Belum mengisi apa pun.",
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
