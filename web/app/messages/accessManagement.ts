/** The pages on which an Administrator manages users, their identities and their sessions. */
export const accessManagementMessages = defineMessages({
  en: {
    users: {
      title: "Users",
      detail: "Everyone with an account, whether their email is verified and what they can open.",
      verified: "Email verified",
      unverified: "Email not verified",
      identities: "Identities",
    },
    identities: {
      title: "Identities",
      detail:
        "An identity opens its dashboard. What a user can do there depends on their roles, which stay when you disable it.",
      bothDisabled:
        "A user with both identities disabled cannot sign in, and their open sessions stop working. The account itself stays.",
      filter: "Show",
      everyone: "Everyone",
      holders: {
        administrator: "Holders of the Administrator identity",
        staff: "Holders of the Staff identity",
      },
    },
    administrators: {
      title: "Administrators",
      detail:
        "Everyone with the Administrator identity. Disable it to demote someone. At least one active administrator always remains.",
    },
    sessions: {
      title: "Sessions",
      detail: "Where people are signed in now. Revoking a session signs it out at once.",
      current: "This session",
      provider: "Signed in with",
      password: "Email and password",
      activeIdentity: "Active identity",
      notChosen: "Not chosen yet",
      device: "Device",
      address: "IP address",
      lastUsed: "Last used",
      unknown: "Unknown",
      revoke: "Revoke",
      revokeQuestion: (email: string) => `Sign ${email} out of this session?`,
      revokeCurrentQuestion: "This is the session you are using. Revoking it signs you out here.",
      revoked: (email: string) => `The session of ${email} has ended.`,
      empty: "There are no sessions.",
    },
    identity: {
      enabled: "Enabled",
      disabled: "Disabled",
      missing: "Not given",
      roles: (names: string) => `Roles: ${names}`,
      noRoles: "No roles",
      enable: (identity: string) => `Enable ${identity}`,
      disable: (identity: string) => `Disable ${identity}`,
      disableQuestion: (email: string, identity: string) =>
        `${email} loses ${identity} access at once, in open sessions too.`,
      disableLastQuestion: (email: string) =>
        `${email} has no other enabled identity. They can no longer sign in, and their open sessions stop working.`,
    },
    search: { label: "Name or email", submit: "Search" },
    noUsers: "No users match.",
    cancel: "Cancel",
    loading: "Loading the list",
    paging: {
      name: "Pages",
      position: (page: number, pages: number) => `Page ${page} of ${pages}`,
      previous: "Previous",
      next: "Next",
    },
  },
  id: {
    users: {
      title: "Pengguna",
      detail:
        "Semua orang yang memiliki akun, apakah emailnya terverifikasi, dan apa yang dapat mereka buka.",
      verified: "Email terverifikasi",
      unverified: "Email belum terverifikasi",
      identities: "Identitas",
    },
    identities: {
      title: "Identitas",
      detail:
        "Identitas membuka dasbornya. Apa yang dapat dilakukan pengguna di sana bergantung pada perannya, yang tetap tersimpan saat identitas dinonaktifkan.",
      bothDisabled:
        "Pengguna yang kedua identitasnya dinonaktifkan tidak dapat masuk, dan sesinya yang terbuka berhenti berfungsi. Akunnya tetap ada.",
      filter: "Tampilkan",
      everyone: "Semua orang",
      holders: {
        administrator: "Pemilik identitas Administrator",
        staff: "Pemilik identitas Staf",
      },
    },
    administrators: {
      title: "Para Administrator",
      detail:
        "Semua orang dengan identitas Administrator. Nonaktifkan identitas itu untuk mencabut akses administrasi seseorang. Minimal satu administrator aktif selalu tersisa.",
    },
    sessions: {
      title: "Sesi",
      detail: "Tempat orang sedang masuk saat ini. Mencabut sesi langsung mengakhirinya.",
      current: "Sesi ini",
      provider: "Masuk dengan",
      password: "Email dan kata sandi",
      activeIdentity: "Identitas aktif",
      notChosen: "Belum dipilih",
      device: "Perangkat",
      address: "Alamat IP",
      lastUsed: "Terakhir digunakan",
      unknown: "Tidak diketahui",
      revoke: "Cabut",
      revokeQuestion: (email: string) => `Keluarkan ${email} dari sesi ini?`,
      revokeCurrentQuestion:
        "Ini sesi yang sedang Anda gunakan. Jika dicabut, Anda akan keluar di sini.",
      revoked: (email: string) => `Sesi ${email} sudah berakhir.`,
      empty: "Tidak ada sesi.",
    },
    identity: {
      enabled: "Aktif",
      disabled: "Nonaktif",
      missing: "Tidak diberikan",
      roles: (names: string) => `Peran: ${names}`,
      noRoles: "Tidak ada peran",
      enable: (identity: string) => `Aktifkan ${identity}`,
      disable: (identity: string) => `Nonaktifkan ${identity}`,
      disableQuestion: (email: string, identity: string) =>
        `${email} langsung kehilangan akses ${identity}, juga di sesi yang terbuka.`,
      disableLastQuestion: (email: string) =>
        `${email} tidak memiliki identitas aktif lain. Pengguna ini tidak dapat masuk lagi, dan sesinya yang terbuka berhenti berfungsi.`,
    },
    search: { label: "Nama atau email", submit: "Cari" },
    noUsers: "Tidak ada pengguna yang cocok.",
    cancel: "Batal",
    loading: "Memuat daftar",
    paging: {
      name: "Halaman",
      position: (page: number, pages: number) => `Halaman ${page} dari ${pages}`,
      previous: "Sebelumnya",
      next: "Berikutnya",
    },
  },
});
