/** The roles of a workspace: the list, one role and the editor of what it permits. */
export const workspaceRoleMessages = defineMessages({
  en: {
    title: "Roles",
    detail: (workspace: string) =>
      `What members may do in ${workspace}. Every workspace has roles of its own.`,
    notPermitted: "You do not have permission to see the roles of this workspace.",
    preset: {
      owner: "Preset: Owner",
      admin: "Preset: Admin",
      member: "Preset: Member",
      guest: "Preset: Guest",
    },
    list: { title: "All roles", empty: "This workspace has no roles." },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 100 characters.",
      nameTaken: "Another role in this workspace has this name. Choose another one.",
      description: "Description (optional)",
      descriptionInvalid: "Enter up to 1000 characters.",
    },
    create: {
      title: "Create a role",
      hint: "You choose its permissions next.",
      submit: "Create role",
      submitting: "Creating role",
    },
    duplicate: {
      open: "Duplicate",
      title: (role: string) => `Duplicate ${role}`,
      name: "Name of the copy",
      suggestion: (role: string) => `Copy of ${role}`,
      submit: "Create copy",
      submitting: "Creating copy",
    },
    remove: {
      submit: "Delete",
      question: (role: string) => `Delete the role ${role}? This cannot be undone.`,
      removed: (role: string) => `The role ${role} is deleted.`,
      inUse:
        "This role is in use. Take it from every member first, and revoke the open invitations that include it.",
    },
    role: {
      loading: "Loading the role",
      detail: (workspace: string) => `What members with this role may do in ${workspace}.`,
      ownership: "This role is separate from the ownership. Changing it never changes the owner.",
      missing: "This role does not exist",
      missingDetail: "It may have been deleted.",
      backToList: "Go to the roles",
      readOnly: "You can see this role but not change it.",
      permissions: "Permissions",
      noPermissions: "This role permits nothing.",
      submit: "Save changes",
      submitting: "Saving changes",
      saved: "The changes are saved.",
      unsaved: "You have unsaved changes.",
      changedMeanwhile:
        "Somebody changed this role in the meantime, so nothing is saved yet. The form now shows the current role with your changes on top. Check it, then save again.",
      storedNow: (value: string) => (value ? `Stored now: ${value}` : "Stored now: nothing"),
      discard: "Discard my changes",
      leaveUnsaved:
        "Your changes to this role are not saved. They are lost when you leave the page.",
      unavailable:
        "Nothing was saved. You added a permission that is not available yet. Remove it, then save again.",
      grantsInvalid:
        "Nothing was saved. Check the fields and transitions that you limited a permission to. A transition may have been deleted in the meantime.",
    },
    editor: {
      search: "Search permissions",
      selected: (count: number, total: number) => `${count} of ${total} selected`,
      results: (count: number) => (count === 1 ? "1 result" : `${count} results`),
      noResults: "No permission matches your search.",
      selectAll: "Select all",
      clear: "Clear",
      selectResults: "Select all results",
      clearResults: "Clear all results",
      unavailable: "Not available yet",
      condition: "Applies to",
      field: "Fields",
      oneField: "One field",
      fieldKey: "Field key",
      fieldKeyInvalid: "Use up to 64 letters, digits, dashes and underscores.",
      addLimit: "Add another",
      removeLimit: "Remove",
    },
  },
  id: {
    title: "Peran",
    detail: (workspace: string) =>
      `Apa yang boleh dilakukan anggota di ${workspace}. Setiap ruang kerja memiliki perannya sendiri.`,
    notPermitted: "Anda tidak memiliki izin untuk melihat peran di ruang kerja ini.",
    preset: {
      owner: "Preset: Pemilik",
      admin: "Preset: Admin",
      member: "Preset: Anggota",
      guest: "Preset: Tamu",
    },
    list: { title: "Semua peran", empty: "Ruang kerja ini tidak memiliki peran." },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 100 karakter.",
      nameTaken: "Peran lain di ruang kerja ini memakai nama ini. Pilih nama lain.",
      description: "Deskripsi (opsional)",
      descriptionInvalid: "Masukkan paling banyak 1000 karakter.",
    },
    create: {
      title: "Buat peran baru",
      hint: "Izinnya Anda pilih setelah ini.",
      submit: "Buat peran",
      submitting: "Membuat peran",
    },
    duplicate: {
      open: "Duplikat",
      title: (role: string) => `Duplikat ${role}`,
      name: "Nama salinan",
      suggestion: (role: string) => `Salinan ${role}`,
      submit: "Buat salinan",
      submitting: "Membuat salinan",
    },
    remove: {
      submit: "Hapus",
      question: (role: string) => `Hapus peran ${role}? Tindakan ini tidak dapat dibatalkan.`,
      removed: (role: string) => `Peran ${role} sudah dihapus.`,
      inUse:
        "Peran ini sedang dipakai. Cabut dahulu dari setiap anggota, dan cabut undangan terbuka yang menyertakannya.",
    },
    role: {
      loading: "Memuat peran",
      detail: (workspace: string) =>
        `Apa yang boleh dilakukan anggota dengan peran ini di ${workspace}.`,
      ownership:
        "Peran ini terpisah dari kepemilikan. Mengubahnya tidak pernah mengubah pemilik ruang kerja.",
      missing: "Peran ini tidak ada",
      missingDetail: "Mungkin sudah dihapus.",
      backToList: "Ke daftar peran",
      readOnly: "Anda dapat melihat peran ini, tetapi tidak dapat mengubahnya.",
      permissions: "Izin",
      noPermissions: "Peran ini tidak mengizinkan apa pun.",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      saved: "Perubahan sudah disimpan.",
      unsaved: "Ada perubahan yang belum disimpan.",
      changedMeanwhile:
        "Seseorang sudah mengubah peran ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan peran terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      storedNow: (value: string) =>
        value ? `Tersimpan sekarang: ${value}` : "Tersimpan sekarang: kosong",
      discard: "Buang perubahan saya",
      leaveUnsaved:
        "Perubahan Anda pada peran ini belum disimpan dan akan hilang jika Anda meninggalkan halaman ini.",
      unavailable:
        "Tidak ada yang disimpan. Anda menambahkan izin yang belum tersedia. Hapus izin itu, lalu simpan lagi.",
      grantsInvalid:
        "Tidak ada yang disimpan. Periksa bidang dan transisi yang membatasi sebuah izin. Sebuah transisi mungkin sudah dihapus sementara itu.",
    },
    editor: {
      search: "Cari izin",
      selected: (count: number, total: number) => `${count} dari ${total} dipilih`,
      results: (count: number) => `${count} hasil`,
      noResults: "Tidak ada izin yang cocok dengan pencarian Anda.",
      selectAll: "Pilih semua",
      clear: "Kosongkan",
      selectResults: "Pilih semua hasil",
      clearResults: "Kosongkan semua hasil",
      unavailable: "Belum tersedia",
      condition: "Berlaku untuk",
      field: "Bidang",
      oneField: "Satu bidang",
      fieldKey: "Kunci bidang",
      fieldKeyInvalid: "Gunakan paling banyak 64 huruf, angka, tanda hubung, dan garis bawah.",
      addLimit: "Tambah lagi",
      removeLimit: "Hapus",
    },
  },
});
