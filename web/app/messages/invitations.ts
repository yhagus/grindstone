/** Inviting a colleague as an Administrator, and accepting that invitation. */
export const invitationMessages = defineMessages({
  en: {
    title: "Invitations",
    detail:
      "Invite colleagues to join as Staff. You hand each of them a link, because no mail is sent.",
    issue: {
      title: "Invite a colleague",
      email: "Email",
      hint: "They sign in with this address. It receives no mail.",
      emailTaken: "This address already has an account.",
      unavailable:
        "Private invitations are only for installations without a mail server, and this one has one. Under Authentication, choose who can register instead.",
      submit: "Create invitation",
      submitting: "Creating invitation",
    },
    link: {
      titleFor: (email: string) => `Link for ${email}`,
      label: "Invitation link",
      warning:
        "Anyone who has this link can use it. Hand it over privately, only to the person you invited. It is shown only now and works once.",
      copy: "Copy link",
      copied: "The link is copied.",
      notCopied:
        "The browser did not copy the link. It is selected, so copy it with the keyboard or menu.",
    },
    list: {
      title: "All invitations",
      detail:
        "Links are not shown again. When one is lost, invite the address again. The earlier link then stops working.",
      loading: "Loading the invitations",
      empty: "Nobody has been invited yet.",
      statuses: { open: "Open", expired: "Expired", accepted: "Accepted", revoked: "Revoked" },
      expiresAt: (date: string) => `Expires ${date}`,
      expiredAt: (date: string) => `Since ${date}`,
      happenedAt: (date: string) => `On ${date}`,
      pages: "Pages of invitations",
      pageOf: (page: number, count: number) => `Page ${page} of ${count}`,
      newer: "Newer",
      older: "Older",
    },
    revoke: {
      start: "Revoke",
      startFor: (email: string) => `Revoke the invitation for ${email}`,
      question: (email: string) =>
        `Revoke the invitation for ${email}? Its link stops working at once.`,
      confirm: "Revoke invitation",
      submitting: "Revoking",
      cancel: "Keep it",
      noLongerOpen: "This invitation was no longer open.",
    },
    accept: {
      name: "Name",
      password: "Password",
      passwordHint: "Use 8 to 128 characters.",
      invalidName: "Enter your name.",
      invalidPassword: "Choose a password of 8 to 128 characters.",
      submit: "Create account",
      submitting: "Creating account",
      signOut: "Sign out and continue",
      signingOut: "Signing out",
      staySignedIn: "Stay signed in",
      goToDashboard: "Go to the dashboard",
      goToSignIn: "Go to sign in",
      views: {
        form: {
          title: "Accept your invitation",
          detail: "Enter your name and choose a password. You are then signed in.",
        },
        "signed-in": {
          title: "You are already signed in",
          detail:
            "The invitation creates a new account, so you have to sign out here to accept it. If you stay signed in, open the link again when you want to use it.",
        },
        created: {
          title: "Your account is created",
          detail:
            "This browser was signed in to another account meanwhile, and still is. To use the new account, sign out on the dashboard, then sign in with the email address that was invited.",
        },
        "link-missing": {
          title: "Open your invitation link again",
          detail:
            "This page needs the complete link that an administrator gave you, and reloading the page discards it. Open the link again.",
        },
        "link-refused": {
          title: "This invitation link no longer works",
          detail:
            "It may have been used already, have expired or have been revoked. If you already created your account with it, sign in. Otherwise, ask an administrator for a new invitation.",
        },
        "email-taken": {
          title: "This address already has an account",
          detail:
            "The account was created after the invitation, and the invitation does not change it. Sign in to that account, or ask an administrator for help.",
        },
        unavailable: {
          title: "Invitations are turned off here",
          detail:
            "This installation no longer accepts invitation links. Ask an administrator how to get an account.",
        },
      },
    },
  },
  id: {
    title: "Undangan",
    detail:
      "Undang rekan kerja untuk bergabung sebagai Staf. Anda menyerahkan tautan kepada masing-masing, karena tidak ada email yang dikirim.",
    issue: {
      title: "Undang rekan kerja",
      email: "Email",
      hint: "Mereka masuk dengan alamat ini. Tidak ada email yang dikirim ke sana.",
      emailTaken: "Alamat ini sudah memiliki akun.",
      unavailable:
        "Undangan pribadi hanya untuk instalasi tanpa server email, sedangkan instalasi ini memilikinya. Sebagai gantinya, tentukan siapa yang dapat mendaftar di halaman Autentikasi.",
      submit: "Buat undangan",
      submitting: "Membuat undangan",
    },
    link: {
      titleFor: (email: string) => `Tautan untuk ${email}`,
      label: "Tautan undangan",
      warning:
        "Siapa pun yang memiliki tautan ini dapat memakainya. Serahkan secara pribadi, hanya kepada orang yang Anda undang. Tautan hanya ditampilkan sekarang dan berlaku satu kali.",
      copy: "Salin tautan",
      copied: "Tautan sudah disalin.",
      notCopied:
        "Browser tidak menyalin tautan. Tautan sudah dipilih, jadi salin dengan papan ketik atau menu.",
    },
    list: {
      title: "Semua undangan",
      detail:
        "Tautan tidak ditampilkan lagi. Jika hilang, undang alamat itu sekali lagi. Tautan sebelumnya lalu tidak berlaku lagi.",
      loading: "Memuat undangan",
      empty: "Belum ada yang diundang.",
      statuses: {
        open: "Terbuka",
        expired: "Kedaluwarsa",
        accepted: "Diterima",
        revoked: "Dicabut",
      },
      expiresAt: (date: string) => `Berlaku sampai ${date}`,
      expiredAt: (date: string) => `Sejak ${date}`,
      happenedAt: (date: string) => `Pada ${date}`,
      pages: "Halaman undangan",
      pageOf: (page: number, count: number) => `Halaman ${page} dari ${count}`,
      newer: "Lebih baru",
      older: "Lebih lama",
    },
    revoke: {
      start: "Cabut",
      startFor: (email: string) => `Cabut undangan untuk ${email}`,
      question: (email: string) =>
        `Cabut undangan untuk ${email}? Tautannya langsung tidak berlaku lagi.`,
      confirm: "Cabut undangan",
      submitting: "Mencabut",
      cancel: "Batal",
      noLongerOpen: "Undangan ini sudah tidak terbuka.",
    },
    accept: {
      name: "Nama",
      password: "Kata sandi",
      passwordHint: "Gunakan 8 sampai 128 karakter.",
      invalidName: "Masukkan nama Anda.",
      invalidPassword: "Pilih kata sandi sepanjang 8 sampai 128 karakter.",
      submit: "Buat akun",
      submitting: "Membuat akun",
      signOut: "Keluar dan lanjutkan",
      signingOut: "Sedang keluar",
      staySignedIn: "Tetap masuk",
      goToDashboard: "Ke dasbor",
      goToSignIn: "Ke halaman masuk",
      views: {
        form: {
          title: "Terima undangan Anda",
          detail: "Masukkan nama Anda dan pilih kata sandi. Setelah itu Anda langsung masuk.",
        },
        "signed-in": {
          title: "Anda sudah masuk",
          detail:
            "Undangan ini membuat akun baru, jadi Anda harus keluar di sini untuk menerimanya. Jika tetap masuk, buka lagi tautannya saat Anda ingin memakainya.",
        },
        created: {
          title: "Akun Anda sudah dibuat",
          detail:
            "Sementara itu, browser ini masuk dengan akun lain dan masih demikian. Untuk memakai akun yang baru, keluar dari dasbor, lalu masuk dengan alamat email yang diundang.",
        },
        "link-missing": {
          title: "Buka lagi tautan undangan Anda",
          detail:
            "Halaman ini memerlukan tautan lengkap dari administrator, dan memuat ulang halaman menghapusnya. Buka lagi tautan itu.",
        },
        "link-refused": {
          title: "Tautan undangan ini tidak berlaku lagi",
          detail:
            "Tautan mungkin sudah dipakai, kedaluwarsa, atau dicabut. Jika Anda sudah membuat akun dengan tautan ini, silakan masuk. Jika belum, minta undangan baru kepada administrator.",
        },
        "email-taken": {
          title: "Alamat ini sudah memiliki akun",
          detail:
            "Akun itu dibuat setelah undangan, dan undangan tidak mengubahnya. Masuk ke akun itu, atau minta bantuan administrator.",
        },
        unavailable: {
          title: "Undangan dinonaktifkan di sini",
          detail:
            "Instalasi ini tidak lagi menerima tautan undangan. Tanyakan kepada administrator cara mendapatkan akun.",
        },
      },
    },
  },
});
