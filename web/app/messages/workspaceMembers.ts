/** The members of a workspace, the invitations into it and leaving it. */
export const workspaceMemberMessages = defineMessages({
  en: {
    title: "Members",
    detail: (workspace: string) => `Everyone who can open ${workspace}.`,
    list: {
      title: "All members",
      empty: "This workspace has no members.",
      count: (total: number) => (total === 1 ? "1 member" : `${total} members`),
      owner: "Owner",
    },
    remove: {
      submit: "Remove",
      question: (email: string) =>
        `Remove ${email} from this workspace? They lose access to it at once.`,
      removed: (email: string) => `${email} is no longer a member.`,
    },
    invite: {
      title: "Invite someone",
      email: "Email",
      hint: "The address of the account they sign in with.",
      alreadyMember: "This person is already a member.",
      submit: "Invite",
      submitting: "Inviting",
      issued: (email: string) =>
        `${email} is invited. No mail is sent, so tell them yourself: they find the invitation on their Staff dashboard.`,
      admission:
        "Someone without an account has to be admitted to this installation first. Ask an administrator for that.",
    },
    invitations: {
      title: "Invitations",
      empty: "Nobody has been invited yet.",
      revokeQuestion: (email: string) =>
        `Revoke the invitation for ${email}? They can then no longer accept it.`,
    },
    leave: {
      title: "Leave this workspace",
      detail: "You lose access at once. To return, you need a new invitation.",
      ownerDetail:
        "You own this workspace. Transfer the ownership to another member before you leave.",
      submit: "Leave workspace",
      question: (workspace: string) => `Leave ${workspace}? You lose access to it at once.`,
    },
    received: {
      title: "Invitations for you",
      empty: "You have no open invitations.",
      accept: "Accept",
    },
  },
  id: {
    title: "Anggota",
    detail: (workspace: string) => `Semua orang yang dapat membuka ${workspace}.`,
    list: {
      title: "Semua anggota",
      empty: "Ruang kerja ini tidak memiliki anggota.",
      count: (total: number) => `${total} anggota`,
      owner: "Pemilik",
    },
    remove: {
      submit: "Keluarkan",
      question: (email: string) =>
        `Keluarkan ${email} dari ruang kerja ini? Aksesnya langsung hilang.`,
      removed: (email: string) => `${email} bukan anggota lagi.`,
    },
    invite: {
      title: "Undang seseorang",
      email: "Email",
      hint: "Alamat akun yang dipakai orang itu untuk masuk.",
      alreadyMember: "Orang ini sudah menjadi anggota.",
      submit: "Undang",
      submitting: "Mengundang",
      issued: (email: string) =>
        `${email} sudah diundang. Tidak ada email yang dikirim, jadi beri tahu sendiri: undangannya ada di Dasbor Staf orang itu.`,
      admission:
        "Orang yang belum memiliki akun harus diterima dahulu di instalasi ini. Mintalah hal itu kepada administrator.",
    },
    invitations: {
      title: "Undangan",
      empty: "Belum ada yang diundang.",
      revokeQuestion: (email: string) =>
        `Cabut undangan untuk ${email}? Undangan itu lalu tidak dapat diterima lagi.`,
    },
    leave: {
      title: "Keluar dari ruang kerja ini",
      detail: "Akses Anda langsung hilang. Untuk kembali, Anda memerlukan undangan baru.",
      ownerDetail:
        "Anda pemilik ruang kerja ini. Alihkan kepemilikannya kepada anggota lain sebelum Anda keluar.",
      submit: "Keluar dari ruang kerja",
      question: (workspace: string) => `Keluar dari ${workspace}? Akses Anda langsung hilang.`,
    },
    received: {
      title: "Undangan untuk Anda",
      empty: "Anda tidak memiliki undangan yang terbuka.",
      accept: "Terima",
    },
  },
});
