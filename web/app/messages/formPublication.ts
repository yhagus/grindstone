/** Why an intake form cannot be published now, what the public sees of it, and what an edit does to its link. */
export const formPublicationMessages = defineMessages({
  en: {
    seen: (questions: string) =>
      `They see the name, the description and these questions: ${questions}.`,
    seenWithoutQuestions:
      "They see the name and the description. The form asks for nothing but a title.",
    question: (label: string, choices: string) =>
      choices ? `“${label}” with the choices ${choices}` : `“${label}”`,
    files: {
      none: "They cannot send files.",
      optional: "They can send files with a request.",
      required: "They have to send at least one file with a request.",
    },
    fieldChanges:
      "The link closes when the choices or limits of a custom field that the form asks for change, whoever changes them, or when the list no longer uses the field.",
    unsaved: "Your changes that are not saved yet are not published.",
    obstacles: {
      projectArchived: "The project of this form is archived. Nothing in it can be published.",
      archived: "This form is archived, so it takes no requests. Restore it first.",
      listGone:
        "This form takes no requests, because its list is not available. Choose another list and save the form first.",
      noPermission:
        "Your roles do not let you publish forms here. Ask somebody who manages the roles of the project.",
    },
    closesLink:
      "People without an account can send requests through the public link of this form. You may not publish it, so its link closes when you save these changes. It opens again once the form is as it was. Somebody who may publish the form can make a new link.",
    linkClosed: "The form is saved, and its public link is closed now.",
    showAccess: "Show public access",
    archiveQuestion: (form: string) =>
      `Archive ${form}? People without an account use it through its public link. The link lets nobody in while the form is archived, and works again once you restore it.`,
    onlyPublishing: "You can publish this form, but you may not change it.",
  },
  id: {
    seen: (questions) => `Mereka melihat nama, deskripsi, dan pertanyaan ini: ${questions}.`,
    seenWithoutQuestions: "Mereka melihat nama dan deskripsi. Formulir ini hanya menanyakan judul.",
    question: (label, choices) => (choices ? `“${label}” dengan pilihan ${choices}` : `“${label}”`),
    files: {
      none: "Mereka tidak dapat mengirim berkas.",
      optional: "Mereka dapat mengirim berkas bersama permintaan.",
      required: "Mereka harus mengirim minimal satu berkas bersama permintaan.",
    },
    fieldChanges:
      "Tautan tertutup jika pilihan atau batas bidang khusus yang ditanyakan formulir ini berubah, siapa pun yang mengubahnya, atau jika daftarnya tidak lagi memakai bidang itu.",
    unsaved: "Perubahan Anda yang belum disimpan tidak ikut diterbitkan.",
    obstacles: {
      projectArchived:
        "Proyek formulir ini diarsipkan. Tidak ada yang dapat diterbitkan dari dalamnya.",
      archived:
        "Formulir ini diarsipkan, jadi tidak menerima permintaan. Pulihkan formulir ini dahulu.",
      listGone:
        "Formulir ini tidak menerima permintaan, karena daftarnya tidak tersedia. Pilih daftar lain dan simpan formulir dahulu.",
      noPermission:
        "Peran Anda tidak mengizinkan Anda menerbitkan formulir di sini. Tanyakan kepada orang yang mengelola peran proyek ini.",
    },
    closesLink:
      "Orang tanpa akun dapat mengirim permintaan melalui tautan publik formulir ini. Anda tidak boleh menerbitkannya, jadi tautannya tertutup saat Anda menyimpan perubahan ini. Tautan terbuka lagi setelah formulir kembali seperti semula. Orang yang boleh menerbitkan formulir ini dapat membuat tautan baru.",
    linkClosed: "Formulir sudah disimpan, dan tautan publiknya sekarang tertutup.",
    showAccess: "Tampilkan akses publik",
    archiveQuestion: (form) =>
      `Arsipkan ${form}? Orang tanpa akun memakainya melalui tautan publik. Tautan itu tidak dapat dibuka siapa pun selama formulir diarsipkan, dan berfungsi lagi setelah Anda memulihkannya.`,
    onlyPublishing: "Anda dapat menerbitkan formulir ini, tetapi tidak boleh mengubahnya.",
  },
});
