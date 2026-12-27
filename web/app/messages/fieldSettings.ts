/** Which custom fields the work items of a project or list have. */
export const fieldSettingsMessages = defineMessages({
  en: {
    title: "Custom fields",
    /** The page of a list. */
    listPage: { title: "Fields", navigation: "Pages of the list", list: "List" },
    detail: {
      project:
        "Which custom fields the work items of this project have. A list can decide otherwise for itself.",
      list: "Which custom fields the work items of this list have. It follows its project until you decide otherwise here.",
    },
    loading: "Loading the custom fields",
    readOnly: "You can see these fields but not change them.",
    define: "Define custom fields",
    noDefinitions: "The workspace has no custom fields yet.",
    noFields: {
      project: "This project uses no custom fields.",
      list: "This list has no custom fields.",
    },
    decision: { project: "In this project", list: "In this list" },
    decisions: {
      project: { on: "Used", inherited: "Not used" },
      list: { inherited: "As in the project", on: "Set for this list", off: "Not used" },
    },
    sources: { project: "Set by the project", list: "Set for this list" },
    inherited: {
      unused: "The project does not use this field.",
      unknown: "You cannot open the project, so its settings show here once you have saved.",
      used: (settings: string) => `In the project: ${settings}.`,
    },
    isRequired: "Work items need a value",
    defaultValue: (field: string) => `Default for ${field}`,
    noDefault: "Fields for other work items have no default.",
    /** Parts of a sentence. */
    settings: {
      required: "required",
      optional: "optional",
      off: "not used",
      inherited: "as in the project",
      noDefault: "no default",
      default: (value: string) => `default: ${value}`,
    },
    storedNow: (settings: string) => `Stored now: ${settings}`,
    add: {
      name: "Add a field",
      choose: "Choose one",
      submit: "Add field",
      added: (field: string) => `Added, not saved yet: ${field}.`,
    },
    fieldGone: "This field no longer exists, or you may not view it here. Leave it out.",
    submit: "Save fields",
    submitting: "Saving fields",
    discard: "Discard changes",
    unsaved: "The fields have unsaved changes.",
    saved: "The fields are saved.",
    rejected: "Nothing is saved yet. Correct the marked fields.",
    changedMeanwhile:
      "Somebody changed these fields in the meantime, so nothing is saved yet. The form now shows the current state with your changes on top. Check it, then save again.",
    preview: {
      title: "What people fill in",
      detail:
        "The custom fields of a new work item, with their defaults. You can try them out: nothing here is saved.",
      hidden: "Whoever may not view a field with their role does not see it in the form.",
      unsaved: "This includes your changes, which are not saved yet.",
      none: "The form has no custom fields.",
    },
  },
  id: {
    title: "Bidang khusus",
    listPage: { title: "Bidang", navigation: "Halaman daftar ini", list: "Daftar" },
    detail: {
      project:
        "Bidang khusus yang dimiliki item kerja di proyek ini. Sebuah daftar dapat menentukan lain untuk dirinya sendiri.",
      list: "Bidang khusus yang dimiliki item kerja di daftar ini. Daftar ini mengikuti proyeknya sampai Anda menentukan lain di sini.",
    },
    loading: "Memuat bidang khusus",
    readOnly: "Anda dapat melihat bidang ini, tetapi tidak dapat mengubahnya.",
    define: "Tentukan bidang khusus",
    noDefinitions: "Ruang kerja ini belum memiliki bidang khusus.",
    noFields: {
      project: "Proyek ini tidak memakai bidang khusus.",
      list: "Daftar ini tidak memiliki bidang khusus.",
    },
    decision: { project: "Di proyek ini", list: "Di daftar ini" },
    decisions: {
      project: { on: "Dipakai", inherited: "Tidak dipakai" },
      list: { inherited: "Seperti di proyek", on: "Diatur untuk daftar ini", off: "Tidak dipakai" },
    },
    sources: { project: "Diatur oleh proyek", list: "Diatur untuk daftar ini" },
    inherited: {
      unused: "Proyek tidak memakai bidang ini.",
      unknown:
        "Anda tidak dapat membuka proyeknya, jadi pengaturannya baru tampil di sini setelah Anda menyimpan.",
      used: (settings: string) => `Di proyek: ${settings}.`,
    },
    isRequired: "Item kerja memerlukan nilai",
    defaultValue: (field: string) => `Nilai bawaan untuk ${field}`,
    noDefault: "Bidang untuk item kerja lain tidak memiliki nilai bawaan.",
    settings: {
      required: "wajib",
      optional: "opsional",
      off: "tidak dipakai",
      inherited: "seperti di proyek",
      noDefault: "tanpa nilai bawaan",
      default: (value: string) => `nilai bawaan: ${value}`,
    },
    storedNow: (settings: string) => `Tersimpan sekarang: ${settings}`,
    add: {
      name: "Tambah bidang",
      choose: "Pilih satu",
      submit: "Tambah bidang",
      added: (field: string) => `Ditambahkan, belum disimpan: ${field}.`,
    },
    fieldGone:
      "Bidang ini sudah tidak ada, atau Anda tidak boleh melihatnya di sini. Jangan pakai bidang ini.",
    submit: "Simpan bidang",
    submitting: "Menyimpan bidang",
    discard: "Buang perubahan",
    unsaved: "Ada perubahan bidang yang belum disimpan.",
    saved: "Bidang sudah disimpan.",
    rejected: "Belum ada yang disimpan. Perbaiki isian yang ditandai.",
    changedMeanwhile:
      "Seseorang sudah mengubah bidang ini sementara itu, jadi belum ada yang disimpan. Formulir sekarang menampilkan keadaan terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
    preview: {
      title: "Yang diisi orang",
      detail:
        "Bidang khusus pada item kerja baru, dengan nilai bawaannya. Anda dapat mencobanya: tidak ada yang disimpan di sini.",
      hidden: "Orang yang perannya tidak boleh melihat sebuah bidang tidak melihatnya di formulir.",
      unsaved: "Ini mencakup perubahan Anda yang belum disimpan.",
      none: "Formulir ini tidak memiliki bidang khusus.",
    },
  },
});
