/** Creating an account and verifying its email address. */
export const registrationMessages = defineMessages({
  en: {
    title: "Create an account",
    name: "Name",
    email: "Email",
    password: "Password",
    passwordHint: "Use 8 to 128 characters.",
    submit: "Create account",
    submitting: "Creating account",
    signInInstead: "Sign in instead",
    forgotPassword: "Forgot your password?",
    invalidName: "Enter your name.",
    emailTaken:
      "An account with this email address already exists. Sign in, or enter another address.",
    invalidPassword: "Choose a password of 8 to 128 characters.",
    loading: "Checking who can register",
    notSetUp: "This installation is still being set up. Come back later to create an account.",
    byInvitation:
      "You cannot create an account here yourself. Ask an administrator for an account.",
    approvedDomainsHint: "Use an address from a domain that your administrator has approved.",
    domainNotAllowed:
      "Addresses from this domain cannot register. Use another address, or ask an administrator to approve the domain.",
    created: {
      title: "Your account is created",
      detail:
        "You are still signed in to another account. To use the new one, sign out on the dashboard, then sign in. If its email address has to be verified first, we have sent it a link.",
    },
    goToDashboard: "Go to the dashboard",
    backToSignIn: "Back to sign in",
    verify: {
      title: "Verify your email address",
      detail:
        "Confirm that you created an account with this email address. If you did not, close this page.",
      submit: "Verify email address",
      submitting: "Verifying",
    },
    verified: {
      title: "Your email address is verified",
      detail:
        "You are signed in already. To use a different account, sign out on the dashboard first.",
    },
    linkMissing: {
      title: "Open your verification link again",
      detail:
        "This page needs the link from your email, and reloading the page discards it. Open the link again, or enter your email address for a new one.",
    },
    linkRefused: {
      title: "This link no longer works",
      detail:
        "It may have been used already, have expired or have been replaced by a newer link. If you already verified your address, sign in. Otherwise, enter your email address for a new link.",
    },
    resend: {
      submit: "Send a new link",
      submitting: "Sending",
      // The API answers the same for every address, so this must not suggest that one is known.
      sentBeforeEmail: "If",
      sentAfterEmail:
        "still has to be verified, we have sent it a new link. Only the newest link works.",
      nothingArrived:
        "Nothing after a few minutes? Check your spam folder and the spelling of the address.",
    },
  },
  id: {
    title: "Buat akun",
    name: "Nama",
    email: "Email",
    password: "Kata sandi",
    passwordHint: "Gunakan 8 sampai 128 karakter.",
    submit: "Buat akun",
    submitting: "Membuat akun",
    signInInstead: "Masuk dengan akun yang ada",
    forgotPassword: "Lupa kata sandi?",
    invalidName: "Masukkan nama Anda.",
    emailTaken: "Akun dengan alamat email ini sudah ada. Masuk, atau gunakan alamat yang lain.",
    invalidPassword: "Pilih kata sandi sepanjang 8 sampai 128 karakter.",
    loading: "Memeriksa siapa yang dapat mendaftar",
    notSetUp: "Instalasi ini masih disiapkan. Kembalilah nanti untuk membuat akun.",
    byInvitation: "Anda tidak dapat membuat akun sendiri di sini. Minta akun kepada administrator.",
    approvedDomainsHint: "Gunakan alamat dari domain yang sudah disetujui administrator.",
    domainNotAllowed:
      "Alamat dari domain ini tidak dapat mendaftar. Gunakan alamat lain, atau minta administrator menyetujui domainnya.",
    created: {
      title: "Akun Anda sudah dibuat",
      detail:
        "Anda masih masuk dengan akun lain. Untuk memakai akun yang baru, keluar dari dasbor, lalu masuk lagi. Jika alamat emailnya harus diverifikasi dahulu, kami sudah mengirimkan tautan ke alamat itu.",
    },
    goToDashboard: "Ke dasbor",
    backToSignIn: "Kembali ke halaman masuk",
    verify: {
      title: "Verifikasi alamat email Anda",
      detail:
        "Konfirmasikan bahwa Anda membuat akun dengan alamat email ini. Jika bukan Anda, tutup halaman ini.",
      submit: "Verifikasi alamat email",
      submitting: "Memverifikasi",
    },
    verified: {
      title: "Alamat email Anda sudah diverifikasi",
      detail: "Anda sudah masuk. Untuk memakai akun lain, keluar dahulu dari dasbor.",
    },
    linkMissing: {
      title: "Buka lagi tautan verifikasi Anda",
      detail:
        "Halaman ini memerlukan tautan dari email Anda, dan memuat ulang halaman menghapusnya. Buka lagi tautan itu, atau masukkan alamat email Anda untuk mendapatkan yang baru.",
    },
    linkRefused: {
      title: "Tautan ini tidak berlaku lagi",
      detail:
        "Tautan mungkin sudah dipakai, kedaluwarsa, atau diganti dengan tautan yang lebih baru. Jika alamat Anda sudah diverifikasi, silakan masuk. Jika belum, masukkan alamat email Anda untuk mendapatkan tautan baru.",
    },
    resend: {
      submit: "Kirim tautan baru",
      submitting: "Mengirim",
      sentBeforeEmail: "Jika",
      sentAfterEmail:
        "masih perlu diverifikasi, kami sudah mengirimkan tautan baru ke alamat itu. Hanya tautan terbaru yang berlaku.",
      nothingArrived:
        "Belum ada email setelah beberapa menit? Periksa folder spam dan ejaan alamatnya.",
    },
  },
});
