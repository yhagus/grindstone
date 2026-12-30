/** Creating, opening and changing workspaces, in both dashboards. */
export const workspaceMessages = defineMessages({
  en: {
    administration: {
      title: "Workspaces",
      detail:
        "Every organization works in a workspace of its own. Creating one here gives you no access to it.",
      createTitle: "Create a workspace",
      listTitle: "All workspaces",
      empty: "There are no workspaces yet.",
      owner: "Owner",
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 200 characters.",
      address: "Address",
      addressHint: "The last part of the link to the workspace, such as atlas-team.",
      addressInvalid:
        "Use 2 to 40 lower-case letters and digits, with single dashes between them, such as atlas-team.",
      addressReserved: "The application uses this address itself. Choose another one.",
      addressTaken: "Another workspace has or had this address. Choose another one.",
      ownerIneligible:
        "This person cannot own a workspace. The owner needs an account with Staff access.",
    },
    owner: {
      title: "Owner",
      hint: "Search for someone with Staff access. They manage the workspace and its members.",
      required: "Choose who owns the workspace.",
      choose: "Choose as owner",
      chooseAnother: "Choose someone else",
      staffDisabled: "Staff access is disabled.",
      email: "Owner's email",
      searchForbidden:
        "You do not have permission to search for users. Enter the address of someone with Staff access.",
    },
    create: {
      title: "Create a workspace",
      detail: "You own the workspace unless you name somebody else.",
      ownerEmail: "Owner's email (optional)",
      ownerHint: "Leave it empty to own the workspace yourself.",
      submit: "Create workspace",
      submitting: "Creating workspace",
      createdFor: (name: string, email: string) => `${name} is created. Its owner is ${email}.`,
      notPermitted:
        "You do not have permission to create a workspace. Ask an administrator for access.",
    },
    mine: {
      title: "Your workspaces",
      empty: "You are not a member of any workspace yet.",
      whatItIs: "A workspace is where a team works together. Only its members see what is in it.",
      howToJoin:
        "To join one, ask a member who can invite people to invite the email address of your account. Open invitations are listed below.",
      howToCreate: "You can also create a workspace of your own.",
    },
    switcher: {
      name: "Workspace switcher",
      /** Read out before the name of the open workspace. */
      openWorkspace: "Workspace:",
      choose: "Choose a workspace",
    },
    loading: "Loading the workspace",
    permissionsLoading: "Loading your permissions",
    unavailable: {
      title: "This workspace is not available",
      detail:
        "The address may be wrong, or you may not be a member. Ask somebody who can invite people to the workspace for access.",
    },
    settings: {
      title: "Settings",
      purpose: (workspace: string) =>
        `What ${workspace} is called, where it is found, what its pages can start with and how it reviews requests.`,
      navigation: "Pages of the settings",
      notPermitted: "You do not have permission to change the settings of this workspace.",
      general: "General",
      formTitle: "Name and address",
      detail: "Links to the former address keep working after a change.",
      submit: "Save changes",
      submitting: "Saving changes",
      saved: "The changes are saved.",
      changedMeanwhile:
        "This workspace was changed in the meantime, so your changes are not saved. The form now shows the current name and address.",
    },
  },
  id: {
    administration: {
      title: "Ruang Kerja",
      detail:
        "Setiap organisasi bekerja di ruang kerjanya sendiri. Membuatnya di sini tidak memberi Anda akses ke dalamnya.",
      createTitle: "Buat ruang kerja baru",
      listTitle: "Semua ruang kerja",
      empty: "Belum ada ruang kerja.",
      owner: "Pemilik",
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama sepanjang paling banyak 200 karakter.",
      address: "Alamat",
      addressHint: "Bagian terakhir dari tautan ke ruang kerja, misalnya tim-atlas.",
      addressInvalid:
        "Gunakan 2 sampai 40 huruf kecil dan angka, dengan satu tanda hubung di antaranya, misalnya tim-atlas.",
      addressReserved: "Alamat ini dipakai oleh aplikasi. Pilih alamat lain.",
      addressTaken: "Alamat ini sedang atau pernah dipakai ruang kerja lain. Pilih alamat lain.",
      ownerIneligible:
        "Orang ini tidak dapat memiliki ruang kerja. Pemilik memerlukan akun dengan akses Staf.",
    },
    owner: {
      title: "Pemilik",
      hint: "Cari orang yang memiliki akses Staf. Ia mengelola ruang kerja dan anggotanya.",
      required: "Pilih siapa pemilik ruang kerja ini.",
      choose: "Pilih sebagai pemilik",
      chooseAnother: "Pilih orang lain",
      staffDisabled: "Akses Staf dinonaktifkan.",
      email: "Email pemilik",
      searchForbidden:
        "Anda tidak memiliki izin untuk mencari pengguna. Masukkan alamat orang yang memiliki akses Staf.",
    },
    create: {
      title: "Buat ruang kerja baru",
      detail: "Anda menjadi pemilik ruang kerja, kecuali Anda menunjuk orang lain.",
      ownerEmail: "Email pemilik (opsional)",
      ownerHint: "Kosongkan jika Anda sendiri pemiliknya.",
      submit: "Buat ruang kerja",
      submitting: "Membuat ruang kerja",
      createdFor: (name: string, email: string) => `${name} sudah dibuat. Pemiliknya ${email}.`,
      notPermitted:
        "Anda tidak memiliki izin untuk membuat ruang kerja. Minta akses kepada administrator.",
    },
    mine: {
      title: "Ruang kerja Anda",
      empty: "Anda belum menjadi anggota ruang kerja mana pun.",
      whatItIs:
        "Ruang kerja adalah tempat sebuah tim bekerja bersama. Hanya anggotanya yang melihat isinya.",
      howToJoin:
        "Untuk bergabung, minta anggota yang dapat mengundang orang untuk mengundang alamat email akun Anda. Undangan yang terbuka ada di bawah ini.",
      howToCreate: "Anda juga dapat membuat ruang kerja sendiri.",
    },
    switcher: {
      name: "Pemilih ruang kerja",
      openWorkspace: "Ruang kerja:",
      choose: "Pilih ruang kerja",
    },
    loading: "Memuat ruang kerja",
    permissionsLoading: "Memuat izin Anda",
    unavailable: {
      title: "Ruang kerja ini tidak tersedia",
      detail:
        "Alamatnya mungkin salah, atau Anda bukan anggotanya. Minta akses kepada orang yang dapat mengundang ke ruang kerja itu.",
    },
    settings: {
      title: "Pengaturan",
      purpose: (workspace: string) =>
        `Nama ${workspace}, alamat untuk membukanya, templat untuk halamannya, dan peninjauan permintaannya.`,
      navigation: "Halaman pengaturan",
      notPermitted: "Anda tidak memiliki izin untuk mengubah pengaturan ruang kerja ini.",
      general: "Umum",
      formTitle: "Nama dan alamat",
      detail: "Tautan ke alamat sebelumnya tetap berfungsi setelah perubahan.",
      submit: "Simpan perubahan",
      submitting: "Menyimpan perubahan",
      saved: "Perubahan sudah disimpan.",
      changedMeanwhile:
        "Ruang kerja ini sudah diubah sementara itu, jadi perubahan Anda tidak disimpan. Formulir sekarang menampilkan nama dan alamat terbaru.",
    },
  },
});
