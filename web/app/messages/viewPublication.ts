/** Why a view cannot be published now and what to change, and which of its columns readers see. */
export const viewPublicationMessages = defineMessages({
  en: {
    loading: "Loading what readers would see",
    shown: (columns: string) => `Readers see these columns: ${columns}.`,
    withheld: (columns: string) => `These columns of the view stay out: ${columns}.`,
    unsaved: "Your changes that are not saved yet are not published.",
    problems: {
      visibility:
        "This view is personal. Choose Share in its menu first, so that the members here find it too.",
      place:
        "This view covers the whole workspace. Only a view of a project, a folder or a list can be public. Save it there as a new view.",
      archived:
        "This view shows archived work items, which cannot be public. Show the active ones, then save the view.",
      other:
        "This view uses something that cannot be public. Check its filter, order and groups, then save the view.",
      /** The field can be public, but it is no column. Without that, the choice of the rows would tell what it holds. */
      noColumn: {
        filter: (field: string) =>
          `The filter uses ${field}, which readers would not see. Add ${field} to the properties or take it out of the filter, then save the view.`,
        sorts: (field: string) =>
          `The order uses ${field}, which readers would not see. Add ${field} to the properties or take it out of the order, then save the view.`,
        groupBy: (field: string) =>
          `The groups use ${field}, which readers would not see. Choose other groups, then save the view.`,
      },
      private: {
        filter: (field: string) =>
          `The filter uses ${field}, which is never public. Take it out of the filter, then save the view.`,
        sorts: (field: string) =>
          `The order uses ${field}, which is never public. Take it out of the order, then save the view.`,
        groupBy: (field: string) =>
          `The groups use ${field}, which is never public. Choose other groups, then save the view.`,
      },
      gone: {
        filter:
          "The filter uses a field that no longer exists. Take it out of the filter, then save the view.",
        sorts:
          "The order uses a field that no longer exists. Take it out of the order, then save the view.",
        groupBy:
          "The groups use a field that no longer exists. Choose other groups, then save the view.",
      },
      value: (field: string) =>
        `The filter compares ${field} with something that no longer exists or cannot be public. Change that condition, then save the view.`,
    },
    rights: {
      archived: "The project of this view is archived. Nothing in it can be published.",
      noPermission:
        "Your roles do not let you publish views here. Ask somebody who manages the project.",
      notEditable:
        "Only those who may change this view can publish it: its owner, and whoever manages this place.",
      notReached:
        "You cannot see everything that readers would get, because a place below or one of the columns is closed to you. Ask somebody who can see all of it to publish the view.",
    },
  },
  id: {
    loading: "Memuat apa yang akan dilihat pembaca",
    shown: (columns: string) => `Pembaca melihat kolom ini: ${columns}.`,
    withheld: (columns: string) => `Kolom tampilan ini tidak ikut diterbitkan: ${columns}.`,
    unsaved: "Perubahan Anda yang belum disimpan tidak ikut diterbitkan.",
    problems: {
      visibility:
        "Tampilan ini pribadi. Pilih Bagikan di menunya dahulu, supaya anggota di sini juga menemukannya.",
      place:
        "Tampilan ini mencakup seluruh ruang kerja. Hanya tampilan proyek, folder, atau daftar yang dapat menjadi publik. Simpan di sana sebagai tampilan baru.",
      archived:
        "Tampilan ini menampilkan item kerja yang diarsipkan, yang tidak dapat menjadi publik. Tampilkan yang aktif, lalu simpan tampilan ini.",
      other:
        "Tampilan ini memakai sesuatu yang tidak dapat menjadi publik. Periksa filter, urutan, dan grupnya, lalu simpan tampilan ini.",
      noColumn: {
        filter: (field: string) =>
          `Filter memakai ${field}, yang tidak akan dilihat pembaca. Tambahkan ${field} ke properti atau hapus dari filter, lalu simpan tampilan ini.`,
        sorts: (field: string) =>
          `Urutan memakai ${field}, yang tidak akan dilihat pembaca. Tambahkan ${field} ke properti atau hapus dari urutan, lalu simpan tampilan ini.`,
        groupBy: (field: string) =>
          `Grup memakai ${field}, yang tidak akan dilihat pembaca. Pilih grup lain, lalu simpan tampilan ini.`,
      },
      private: {
        filter: (field: string) =>
          `Filter memakai ${field}, yang tidak pernah menjadi publik. Hapus dari filter, lalu simpan tampilan ini.`,
        sorts: (field: string) =>
          `Urutan memakai ${field}, yang tidak pernah menjadi publik. Hapus dari urutan, lalu simpan tampilan ini.`,
        groupBy: (field: string) =>
          `Grup memakai ${field}, yang tidak pernah menjadi publik. Pilih grup lain, lalu simpan tampilan ini.`,
      },
      gone: {
        filter:
          "Filter memakai bidang yang sudah tidak ada. Hapus dari filter, lalu simpan tampilan ini.",
        sorts:
          "Urutan memakai bidang yang sudah tidak ada. Hapus dari urutan, lalu simpan tampilan ini.",
        groupBy:
          "Grup memakai bidang yang sudah tidak ada. Pilih grup lain, lalu simpan tampilan ini.",
      },
      value: (field: string) =>
        `Filter membandingkan ${field} dengan sesuatu yang sudah tidak ada atau tidak dapat menjadi publik. Ubah syarat itu, lalu simpan tampilan ini.`,
    },
    rights: {
      archived: "Proyek tampilan ini diarsipkan. Tidak ada yang dapat diterbitkan dari dalamnya.",
      noPermission:
        "Peran Anda tidak mengizinkan Anda menerbitkan tampilan di sini. Tanyakan kepada orang yang mengelola proyek ini.",
      notEditable:
        "Hanya orang yang boleh mengubah tampilan ini yang dapat menerbitkannya: pemiliknya, dan orang yang mengelola tempat ini.",
      notReached:
        "Anda tidak dapat melihat semua yang akan didapat pembaca, karena sebuah tempat di bawahnya atau salah satu kolomnya tertutup bagi Anda. Minta orang yang dapat melihat semuanya untuk menerbitkan tampilan ini.",
    },
  },
});
