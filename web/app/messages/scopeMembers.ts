/** Who holds roles in a project or folder itself. */
export const scopeMemberMessages = defineMessages({
  en: {
    loading: "Loading the members",
    listTitle: { project: "Roles in this project", folder: "Roles in this folder" },
    empty: {
      project: "Nobody has a role in the project itself yet.",
      folder: "Nobody has a role in the folder itself yet.",
    },
    remove: "Take roles away",
    question: {
      project: (email: string) =>
        `Take all roles in this project from ${email}? Their roles in the workspace then count here again.`,
      folder: (email: string) =>
        `Take all roles in this folder from ${email}? Roles that they have above it then count here again.`,
    },
    /** Nothing counts there but the roles in it. */
    questionRestricted: {
      project: (email: string) =>
        `Take all roles in this project from ${email}? The project is private, so they can no longer open it.`,
      folder: (email: string) =>
        `Take all roles in this folder from ${email}? The folder is restricted, so they can no longer open it.`,
    },
    questionSelf: {
      project:
        "Take all your own roles in this project from yourself? You may lose access to it and be unable to undo this.",
      folder:
        "Take all your own roles in this folder from yourself? You may lose access to it and be unable to undo this.",
    },
    removed: {
      project: (email: string) => `${email} has no role in the project itself any more.`,
      folder: (email: string) => `${email} has no role in the folder itself any more.`,
    },
    changedMeanwhile:
      "Nothing was removed, because somebody changed these roles in the meantime. The list now shows the current ones.",
    removalExceeds:
      "Nothing was removed. This person would then inherit permissions here that your own roles do not contain. Ask somebody with more permissions here to do it.",
    addTitle: "Give somebody a role",
    addDetail: {
      project: "Everybody in the workspace who has no role in this project yet can be chosen.",
      folder: "Everybody in the workspace who has no role in this folder yet can be chosen.",
    },
    person: "Member of the workspace",
    choosePerson: "Choose a person",
    invite: "Invite somebody new",
  },
  id: {
    loading: "Memuat anggota",
    listTitle: { project: "Peran di proyek ini", folder: "Peran di folder ini" },
    empty: {
      project: "Belum ada yang memiliki peran di proyek itu sendiri.",
      folder: "Belum ada yang memiliki peran di folder itu sendiri.",
    },
    remove: "Cabut peran",
    question: {
      project: (email: string) =>
        `Cabut semua peran ${email} di proyek ini? Perannya di ruang kerja lalu berlaku lagi di sini.`,
      folder: (email: string) =>
        `Cabut semua peran ${email} di folder ini? Peran yang dimilikinya di atas folder lalu berlaku lagi di sini.`,
    },
    questionRestricted: {
      project: (email: string) =>
        `Cabut semua peran ${email} di proyek ini? Proyek ini privat, jadi orang itu tidak dapat membukanya lagi.`,
      folder: (email: string) =>
        `Cabut semua peran ${email} di folder ini? Folder ini terbatas, jadi orang itu tidak dapat membukanya lagi.`,
    },
    questionSelf: {
      project:
        "Cabut semua peran Anda sendiri di proyek ini? Anda mungkin kehilangan akses dan tidak dapat membatalkannya.",
      folder:
        "Cabut semua peran Anda sendiri di folder ini? Anda mungkin kehilangan akses dan tidak dapat membatalkannya.",
    },
    removed: {
      project: (email: string) => `${email} tidak lagi memiliki peran di proyek itu sendiri.`,
      folder: (email: string) => `${email} tidak lagi memiliki peran di folder itu sendiri.`,
    },
    changedMeanwhile:
      "Tidak ada yang dicabut, karena seseorang sudah mengubah peran ini sementara itu. Daftar sekarang menampilkan peran terbaru.",
    removalExceeds:
      "Tidak ada yang dicabut. Orang ini lalu akan mewarisi izin di sini yang tidak ada dalam peran Anda sendiri. Minta orang yang memiliki izin lebih banyak di sini untuk melakukannya.",
    addTitle: "Beri seseorang peran",
    addDetail: {
      project: "Semua orang di ruang kerja yang belum memiliki peran di proyek ini dapat dipilih.",
      folder: "Semua orang di ruang kerja yang belum memiliki peran di folder ini dapat dipilih.",
    },
    person: "Anggota ruang kerja",
    choosePerson: "Pilih orang",
    invite: "Undang orang baru",
  },
});
