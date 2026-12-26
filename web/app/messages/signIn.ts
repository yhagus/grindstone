export const signInMessages = defineMessages({
  en: {
    title: "Sign in",
    email: "Email",
    password: "Password",
    submit: "Sign in",
    submitting: "Signing in",
    forgotPassword: "Forgot your password?",
    createAccount: "Create an account",
    invalidPassword: "Enter your password. It has at least 8 characters.",
    invalidCredentials: "The email or password is incorrect.",
    noIdentity: "Your account has no access to a dashboard. Ask an administrator for access.",
    unverified: {
      beforeEmail: "Verify your email address first. Open the link in our email to",
      afterEmail: ", then sign in. If you cannot find that email, ask for a new link.",
    },
    sessionEnded: {
      "sign-out": "You are signed out.",
      "unconfirmed-sign-out":
        "You are signed out here, but the server did not confirm it, so your session may still be active. On a shared device, sign in and sign out again.",
      expired: "Your session has ended. Sign in again to continue.",
    },
    stepCompleted: {
      // The browser cannot know whether this API asks for verification, so this is true either way.
      "account-created":
        "Your account is created. Sign in to continue. If your email address has to be verified first, we have sent you a link.",
      "email-verified": "Your email address is verified. Sign in to continue.",
      "password-reset": "Your password is changed. Sign in with the new one.",
      "invitation-accepted":
        "Your account is ready. Sign in with the email address that was invited and the password you just chose.",
    },
  },
  id: {
    title: "Masuk",
    email: "Email",
    password: "Kata sandi",
    submit: "Masuk",
    submitting: "Sedang masuk",
    forgotPassword: "Lupa kata sandi?",
    createAccount: "Buat akun",
    invalidPassword: "Masukkan kata sandi Anda. Panjangnya minimal 8 karakter.",
    invalidCredentials: "Email atau kata sandi salah.",
    noIdentity: "Akun Anda tidak memiliki akses ke dasbor. Minta akses kepada administrator.",
    unverified: {
      beforeEmail: "Verifikasi alamat email Anda dahulu. Buka tautan dalam email kami ke",
      afterEmail: ", lalu masuk. Jika Anda tidak menemukan email itu, minta tautan baru.",
    },
    sessionEnded: {
      "sign-out": "Anda sudah keluar.",
      "unconfirmed-sign-out":
        "Anda sudah keluar di sini, tetapi server belum mengonfirmasinya, sehingga sesi Anda mungkin masih aktif. Di perangkat bersama, masuk lalu keluar sekali lagi.",
      expired: "Sesi Anda sudah berakhir. Masuk lagi untuk melanjutkan.",
    },
    stepCompleted: {
      "account-created":
        "Akun Anda sudah dibuat. Masuk untuk melanjutkan. Jika alamat email Anda harus diverifikasi dahulu, kami sudah mengirimkan tautan kepada Anda.",
      "email-verified": "Alamat email Anda sudah diverifikasi. Masuk untuk melanjutkan.",
      "password-reset": "Kata sandi Anda sudah diganti. Masuk dengan kata sandi yang baru.",
      "invitation-accepted":
        "Akun Anda sudah siap. Masuk dengan alamat email yang diundang dan kata sandi yang baru saja Anda pilih.",
    },
  },
});
