/** Asking for a reset link and choosing the new password. */
export const passwordRecoveryMessages = defineMessages({
  en: {
    backToSignIn: "Back to sign in",
    request: {
      title: "Forgot your password?",
      detail:
        "Enter the email address of your account. We will send you a link to choose a new password.",
      email: "Email",
      submit: "Send reset link",
      submitting: "Sending",
    },
    requested: {
      title: "Check your email",
      // The API never says whether the account exists, so this must not suggest an answer either.
      beforeEmail: "If there is an account for",
      afterEmail:
        ", we have sent it a link to choose a new password. The link works once, for a limited time.",
      nothingArrived:
        "Nothing after a few minutes? Check your spam folder and the spelling of the address.",
    },
    reset: {
      title: "Choose a new password",
      detail: "Saving it signs you out on all your devices.",
      password: "New password",
      passwordHint: "Use 8 to 128 characters.",
      invalidPassword: "Choose a password of 8 to 128 characters.",
      submit: "Save new password",
      submitting: "Saving",
    },
    linkMissing: {
      title: "Open your reset link again",
      detail:
        "This page needs the link from your email, and reloading the page discards it. Open the link again, or request a new one.",
    },
    linkRefused: {
      title: "This link no longer works",
      detail:
        "It may have been used already, have expired or have been replaced by a newer link. If you already chose a new password, sign in with it. Otherwise, request a new link.",
    },
    requestNewLink: "Request a new link",
  },
  id: {
    backToSignIn: "Kembali ke halaman masuk",
    request: {
      title: "Lupa kata sandi?",
      detail:
        "Masukkan alamat email akun Anda. Kami akan mengirimkan tautan untuk memilih kata sandi baru.",
      email: "Email",
      submit: "Kirim tautan",
      submitting: "Mengirim",
    },
    requested: {
      title: "Periksa email Anda",
      beforeEmail: "Jika ada akun untuk",
      afterEmail:
        ", kami sudah mengirimkan tautan untuk memilih kata sandi baru ke alamat itu. Tautan berlaku sekali, dalam waktu terbatas.",
      nothingArrived:
        "Belum ada email setelah beberapa menit? Periksa folder spam dan ejaan alamatnya.",
    },
    reset: {
      title: "Pilih kata sandi baru",
      detail: "Setelah disimpan, Anda akan keluar dari semua perangkat.",
      password: "Kata sandi baru",
      passwordHint: "Gunakan 8 sampai 128 karakter.",
      invalidPassword: "Pilih kata sandi sepanjang 8 sampai 128 karakter.",
      submit: "Simpan kata sandi baru",
      submitting: "Menyimpan",
    },
    linkMissing: {
      title: "Buka lagi tautan reset Anda",
      detail:
        "Halaman ini memerlukan tautan dari email Anda, dan memuat ulang halaman menghapusnya. Buka lagi tautan itu, atau minta yang baru.",
    },
    linkRefused: {
      title: "Tautan ini tidak berlaku lagi",
      detail:
        "Tautan mungkin sudah dipakai, kedaluwarsa, atau diganti dengan tautan yang lebih baru. Jika Anda sudah memilih kata sandi baru, masuk dengan kata sandi itu. Jika belum, minta tautan baru.",
    },
    requestNewLink: "Minta tautan baru",
  },
});
