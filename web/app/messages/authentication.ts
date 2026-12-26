/** The page on which an Administrator decides who joins the installation and how users sign in. */
export const authenticationMessages = defineMessages({
  en: {
    title: "Authentication",
    detail: "Decide who can create an account and how people sign in.",
    loading: "Loading the settings",
    registration: {
      title: "Who can register",
      modes: {
        invitation_only: {
          name: "By invitation only",
          detail: "Visitors cannot create an account themselves.",
          unavailable: "This option is not available. Choose another one.",
        },
        open: {
          name: "Anyone",
          detail: "Every visitor can create an account. Needs a mail server.",
          unavailable:
            "Open registration needs a mail server. Set one up in the deployment settings, or choose another option.",
        },
        approved_domains: {
          name: "Approved email domains",
          detail:
            "Visitors with an address from one of the domains below. Needs a mail server and email verification.",
          unavailable:
            "Approved domains need a mail server and email verification. Turn on both in the deployment settings, or choose another option.",
        },
      },
    },
    domains: {
      label: "Approved domains",
      hint: "One on each line, such as example.com. Add subdomains separately. They only count while approved email domains can register.",
      missing: "Enter at least one domain, such as example.com.",
      invalid:
        "Enter up to 100 domains such as example.com, each on its own line and only once. Leave out @ and https://. Write international domains in their xn-- form.",
    },
    signIn: {
      title: "Sign-in",
      local: "Allow sign-in with a password",
      hint: "Without it, nobody can register, sign in or recover an account with a password. Open sessions continue.",
      providerRequired:
        "Nobody could manage this installation without passwords. First give an active administrator another way to sign in.",
    },
    save: "Save changes",
    saving: "Saving",
    saved: "Your changes are saved.",
  },
  id: {
    title: "Autentikasi",
    detail: "Tentukan siapa yang dapat membuat akun dan bagaimana pengguna masuk.",
    loading: "Memuat pengaturan",
    registration: {
      title: "Siapa yang dapat mendaftar",
      modes: {
        invitation_only: {
          name: "Hanya dengan undangan",
          detail: "Pengunjung tidak dapat membuat akun sendiri.",
          unavailable: "Opsi ini tidak tersedia. Pilih yang lain.",
        },
        open: {
          name: "Siapa saja",
          detail: "Setiap pengunjung dapat membuat akun. Memerlukan server email.",
          unavailable:
            "Pendaftaran terbuka memerlukan server email. Siapkan di pengaturan deployment, atau pilih opsi lain.",
        },
        approved_domains: {
          name: "Domain email yang disetujui",
          detail:
            "Pengunjung dengan alamat dari salah satu domain di bawah. Memerlukan server email dan verifikasi email.",
          unavailable:
            "Domain yang disetujui memerlukan server email dan verifikasi email. Aktifkan keduanya di pengaturan deployment, atau pilih opsi lain.",
        },
      },
    },
    domains: {
      label: "Domain yang disetujui",
      hint: "Satu di setiap baris, misalnya example.com. Tambahkan subdomain secara terpisah. Daftar ini hanya berlaku selama pendaftaran dibuka untuk domain email yang disetujui.",
      missing: "Masukkan minimal satu domain, misalnya example.com.",
      invalid:
        "Masukkan paling banyak 100 domain seperti example.com, masing-masing di baris sendiri dan hanya sekali. Jangan sertakan @ dan https://. Tulis domain internasional dalam bentuk xn--.",
    },
    signIn: {
      title: "Cara masuk",
      local: "Izinkan masuk dengan kata sandi",
      hint: "Tanpa ini, tidak ada yang dapat mendaftar, masuk, atau memulihkan akun dengan kata sandi. Sesi yang terbuka tetap berjalan.",
      providerRequired:
        "Tanpa kata sandi, tidak ada yang dapat mengelola instalasi ini. Beri dahulu seorang administrator aktif cara masuk yang lain.",
    },
    save: "Simpan perubahan",
    saving: "Menyimpan",
    saved: "Perubahan Anda sudah disimpan.",
  },
});
