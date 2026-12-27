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
    ownershipLost: "Nothing was changed. You no longer own this workspace.",
    permissionLost: "Nothing was changed. You no longer have the permission for this.",
    roles: {
      held: (roles: string) => `Roles: ${roles}`,
      none: "No roles",
      change: "Change roles",
      title: (email: string) => `Roles of ${email}`,
      loading: "Loading the roles",
      previewIn: "See the effect in",
      preview: "See the effect",
      previewing: "Working out the effect",
      effect: "With these roles",
      submit: "Save roles",
      submitting: "Saving roles",
      saved: (email: string) => `The roles of ${email} are saved.`,
      changedMeanwhile:
        "Somebody changed the roles of this member in the meantime, so nothing is saved yet. The list now shows the current roles with your changes on top. Check it, then save again.",
      rejected:
        "Nothing was changed. A selected role was deleted in the meantime, or you selected more than 50. The list now shows the current roles.",
    },
    transfer: {
      submit: "Transfer ownership",
      onlyMember:
        "Nobody else is a member yet. Somebody has to join before you can transfer the ownership.",
      question: (name: string, email: string) =>
        `Make ${name} (${email}) the owner of this workspace? They receive the preset Owner and you get the preset Member in its place, if the workspace still has them. All other roles stay. You can leave afterwards, but you cannot take the ownership back yourself.`,
      transferred: (email: string) =>
        `${email} now owns this workspace. You are still a member and can leave.`,
      ineligible: (email: string) =>
        `Nothing was changed. ${email} cannot become the owner, because they left the workspace or lost their Staff access.`,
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
      roles: "Roles they get when they accept",
      wholeWorkspace: "Roles in the whole workspace, from when they accept",
      scopes: {
        title: "Roles in projects and folders",
        detail:
          "A role there replaces what the person has in the whole workspace. Without any role in the workspace, they see only what you add here.",
        add: "Add a project or folder",
        choose: "Choose a project or folder",
        submit: "Add",
        rolesIn: (place: string) => `Roles in ${place}`,
        remove: "Leave out",
        noRoles: "Choose at least one role here, or leave this place out.",
        gone: "Nobody was invited. A project or folder that you chose is gone or closed to you. Leave it out, then invite again.",
      },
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
      roles: (roles: string) => `Roles: ${roles}`,
      rolesIn: (place: string, roles: string) => `Roles in ${place}: ${roles}`,
      noRoles: "No roles",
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
      closed:
        "This invitation is no longer open. Ask somebody who can invite people to the workspace for a new one.",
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
    ownershipLost: "Tidak ada yang diubah. Anda bukan lagi pemilik ruang kerja ini.",
    permissionLost: "Tidak ada yang diubah. Anda tidak lagi memiliki izin untuk ini.",
    roles: {
      held: (roles: string) => `Peran: ${roles}`,
      none: "Tanpa peran",
      change: "Ubah peran",
      title: (email: string) => `Peran ${email}`,
      loading: "Memuat peran",
      previewIn: "Lihat dampak di",
      preview: "Lihat dampaknya",
      previewing: "Menghitung dampaknya",
      effect: "Dengan peran ini",
      submit: "Simpan peran",
      submitting: "Menyimpan peran",
      saved: (email: string) => `Peran ${email} sudah disimpan.`,
      changedMeanwhile:
        "Seseorang sudah mengubah peran anggota ini sementara itu, jadi belum ada yang disimpan. Daftar sekarang menampilkan peran terbaru dengan perubahan Anda di atasnya. Periksa dahulu, lalu simpan lagi.",
      rejected:
        "Tidak ada yang diubah. Salah satu peran yang dipilih sudah dihapus, atau Anda memilih lebih dari 50. Daftar sekarang menampilkan peran terbaru.",
    },
    transfer: {
      submit: "Alihkan kepemilikan",
      onlyMember:
        "Belum ada anggota lain. Seseorang harus bergabung dahulu sebelum Anda dapat mengalihkan kepemilikan.",
      question: (name: string, email: string) =>
        `Jadikan ${name} (${email}) pemilik ruang kerja ini? Orang itu menerima preset Pemilik dan Anda mendapat preset Anggota sebagai gantinya, jika ruang kerja ini masih memilikinya. Semua peran lain tetap. Setelah itu Anda dapat keluar, tetapi tidak dapat mengambil kembali kepemilikannya sendiri.`,
      transferred: (email: string) =>
        `${email} sekarang memiliki ruang kerja ini. Anda tetap anggota dan dapat keluar.`,
      ineligible: (email: string) =>
        `Tidak ada yang diubah. ${email} tidak dapat menjadi pemilik, karena sudah keluar dari ruang kerja ini atau kehilangan akses Staf.`,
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
      roles: "Peran yang diterima saat undangan disetujui",
      wholeWorkspace: "Peran di seluruh ruang kerja sejak undangan disetujui",
      scopes: {
        title: "Peran di proyek dan folder",
        detail:
          "Peran di sana menggantikan yang dimiliki orang itu di seluruh ruang kerja. Tanpa peran di ruang kerja, orang itu hanya melihat yang Anda tambahkan di sini.",
        add: "Tambahkan proyek atau folder",
        choose: "Pilih proyek atau folder",
        submit: "Tambahkan",
        rolesIn: (place: string) => `Peran di ${place}`,
        remove: "Jangan sertakan",
        noRoles: "Pilih setidaknya satu peran di sini, atau jangan sertakan tempat ini.",
        gone: "Tidak ada yang diundang. Proyek atau folder yang Anda pilih sudah tidak ada atau tertutup bagi Anda. Jangan sertakan tempat itu, lalu undang lagi.",
      },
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
      roles: (roles: string) => `Peran: ${roles}`,
      rolesIn: (place: string, roles: string) => `Peran di ${place}: ${roles}`,
      noRoles: "Tanpa peran",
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
      closed:
        "Undangan ini sudah tidak terbuka. Minta undangan baru kepada orang yang dapat mengundang ke ruang kerja itu.",
    },
  },
});
