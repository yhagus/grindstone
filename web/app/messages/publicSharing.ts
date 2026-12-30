/** The page on which an Administrator decides whether published links let anybody in. */
export const publicSharingMessages = defineMessages({
  en: {
    title: "Public sharing",
    detail:
      "Decide whether members can let people without an account read what they publish, or send requests with a form, through a link.",
    loading: "Loading the setting",
    label: "Allow public sharing",
    hint: "Turning it on publishes nothing. Somebody with the permission has to publish each page, board, other view or intake form separately. While it is off, no public link lets anybody in, and members use everything as before.",
    opens: (count: number) => {
      if (count === 0) return "No link opens when you turn it on, because nothing is published.";
      const links = count === 1 ? "1 link that is" : `${count} links that are`;
      return `Turning it on opens ${links} published already.`;
    },
    closes: (count: number) => {
      if (count === 0) return "No public link is open now.";
      const links = count === 1 ? "1 open link" : `${count} open links`;
      return `Turning it off closes ${links} at once. Nothing is withdrawn, so turning it on again opens them again.`;
    },
    save: "Save changes",
    saving: "Saving",
    savedOn: "Public sharing is on.",
    savedOff: "Public sharing is off.",
  },
  id: {
    title: "Berbagi ke publik",
    detail:
      "Tentukan apakah anggota dapat membiarkan orang tanpa akun membaca apa yang mereka terbitkan, atau mengirim permintaan dengan formulir, melalui tautan.",
    loading: "Memuat pengaturan",
    label: "Izinkan berbagi ke publik",
    hint: "Mengaktifkannya tidak menerbitkan apa pun. Seseorang yang memiliki izin harus menerbitkan setiap halaman, papan, tampilan lain, atau formulir permintaan satu per satu. Selama nonaktif, tidak ada tautan publik yang dapat dibuka, dan anggota tetap bekerja seperti biasa.",
    opens: (count: number) =>
      count === 0
        ? "Tidak ada tautan yang terbuka jika Anda mengaktifkannya, karena belum ada yang diterbitkan."
        : `Mengaktifkannya membuka ${count} tautan yang sudah diterbitkan.`,
    closes: (count: number) =>
      count === 0
        ? "Saat ini tidak ada tautan publik yang terbuka."
        : `Menonaktifkannya langsung menutup ${count} tautan yang terbuka. Tidak ada yang ditarik, jadi tautan itu terbuka lagi jika Anda mengaktifkannya kembali.`,
    save: "Simpan perubahan",
    saving: "Menyimpan",
    savedOn: "Berbagi ke publik aktif.",
    savedOff: "Berbagi ke publik nonaktif.",
  },
});
