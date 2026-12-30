export const apiErrorMessages = defineMessages({
  en: {
    unreachable: "The server could not be reached. Check your connection and try again.",
    rateLimited: "Too many attempts. Wait a few minutes and try again.",
    registrationClosed: "Registration is closed. Ask an administrator for an account.",
    localSignInDisabled:
      "Signing in with a password is turned off here. Ask an administrator how to sign in.",
    forbidden: "You do not have permission for this. Ask an administrator for access.",
    identityUnavailable:
      "You cannot open that dashboard with this sign-in. Ask an administrator for access.",
    identityRequired: "Choose a dashboard before you continue.",
    lastAdministrator:
      "This is the last active administrator. Give someone else active Administrator access first.",
    workspaceOwnerProtected:
      "The owner of a workspace has to transfer its ownership to somebody else first.",
    delegationExceeded:
      "Nothing was changed. This would give more than you may pass on. You can only give permissions that your own roles contain, with the same limits.",
    projectArchived:
      "Nothing was changed, because this project is archived. It has to be unarchived first.",
    workItemArchived:
      "Nothing was changed, because a work item that this is about is archived. It has to be brought back from the archive first.",
    hiddenSubItems:
      "Nothing was changed. Sub-items belong to this that you may not view, or that you lack the permission for. Ask somebody who has access to all of them.",
    hiddenSubpages:
      "Nothing was changed. Below this page are others that you may not view, or that you may not delete. Ask somebody who has access to all of them.",
    pageOwnerExcluded:
      "Nothing was changed. At this place, the owner of the page, or of one that goes along, could no longer open it. Choose another place, or ask the owner to do it.",
    publicSharingDisabled:
      "Nothing was published, because public sharing is turned off for this installation. Only an administrator can turn it on.",
    viewNotPublishable:
      "Nothing was published, because this view uses something that readers must not learn. Go back to see what to change.",
    notFound: "This no longer exists. Reload the page to see what is there now.",
    unexpected: "Something went wrong on the server. Try again later.",
    invalidEmail: "Enter a valid email address, such as name@example.com.",
  },
  id: {
    unreachable: "Server tidak dapat dihubungi. Periksa koneksi Anda, lalu coba lagi.",
    rateLimited: "Terlalu banyak percobaan. Tunggu beberapa menit, lalu coba lagi.",
    registrationClosed: "Pendaftaran ditutup. Minta akun kepada administrator.",
    localSignInDisabled:
      "Masuk dengan kata sandi dinonaktifkan di sini. Tanyakan kepada administrator cara masuk.",
    forbidden: "Anda tidak memiliki izin untuk ini. Minta akses kepada administrator.",
    identityUnavailable:
      "Anda tidak dapat membuka dasbor itu dengan sesi masuk ini. Minta akses kepada administrator.",
    identityRequired: "Pilih dasbor sebelum melanjutkan.",
    lastAdministrator:
      "Ini administrator aktif terakhir. Beri dahulu orang lain akses Administrator yang aktif.",
    workspaceOwnerProtected:
      "Pemilik ruang kerja harus mengalihkan kepemilikannya kepada orang lain terlebih dahulu.",
    delegationExceeded:
      "Tidak ada yang diubah. Ini akan memberikan lebih dari yang boleh Anda teruskan. Anda hanya dapat memberikan izin yang ada dalam peran Anda sendiri, dengan batasan yang sama.",
    projectArchived:
      "Tidak ada yang diubah, karena proyek ini diarsipkan. Pengarsipannya harus dibatalkan dahulu.",
    workItemArchived:
      "Tidak ada yang diubah, karena item kerja yang terkait dengan ini diarsipkan. Item itu harus dikembalikan dari arsip dahulu.",
    hiddenSubItems:
      "Tidak ada yang diubah. Ada subitem yang ikut serta, tetapi tidak dapat Anda lihat atau Anda tidak memiliki izinnya. Minta bantuan orang yang memiliki akses ke semuanya.",
    hiddenSubpages:
      "Tidak ada yang diubah. Di bawah halaman ini ada halaman lain yang tidak dapat Anda lihat atau tidak boleh Anda hapus. Minta bantuan orang yang memiliki akses ke semuanya.",
    pageOwnerExcluded:
      "Tidak ada yang diubah. Di tempat ini, pemilik halaman itu, atau pemilik halaman yang ikut serta, tidak lagi dapat membukanya. Pilih tempat lain, atau minta pemiliknya melakukannya.",
    publicSharingDisabled:
      "Tidak ada yang diterbitkan, karena berbagi ke publik dinonaktifkan untuk instalasi ini. Hanya administrator yang dapat mengaktifkannya.",
    viewNotPublishable:
      "Tidak ada yang diterbitkan, karena tampilan ini memakai sesuatu yang tidak boleh diketahui pembaca. Kembali untuk melihat apa yang harus diubah.",
    notFound: "Data ini sudah tidak ada. Muat ulang halaman untuk melihat keadaan terbaru.",
    unexpected: "Terjadi kesalahan pada server. Coba lagi nanti.",
    invalidEmail: "Masukkan alamat email yang valid, misalnya nama@example.com.",
  },
});
