/** A published intake form as people without an account fill it in. `intakeMessages` has what members read too. */
export const publicFormMessages = defineMessages({
  en: {
    files: {
      title: "Files",
      optional: (most: number) => `You can send up to ${most} files with your request.`,
      required: (most: number) => `Send at least one file with your request, and up to ${most}.`,
      withoutStorage: "Files cannot be sent at the moment. You can send your request without them.",
      unusable: "This form needs a file, and files cannot be sent at the moment. Try again later.",
      noPlace: (most: number, names: string) =>
        `A request can have at most ${most} files, so these were not added: ${names}`,
      waiting: "Not sent yet",
      attached: "Sent",
      remove: "Remove",
      noRoom: "There is no room for this file. Remove it to send your request without it.",
      limit:
        "This request takes no more files. Remove this one, or change your answers to start anew.",
      rateLimited:
        "Too many files were sent from your network. Wait a few minutes, then try again.",
    },
    fileNotSent:
      "Your request is not submitted yet, because a file is missing: it did not arrive, or it cannot be sent. Try it again or remove it, then submit the request.",
    filesLost:
      "Your request is not submitted yet. The page was loaded again, so it no longer has your files. Choose them again, then submit the request.",
    draftGone:
      "Your request is not submitted yet, because its files took too long. Submit it again.",
    rateLimited:
      "Nothing is submitted yet, because too many requests came from your network or through this form. Your text stays here. Wait a few minutes, then try again.",
    tooLarge:
      "Nothing is submitted yet, because your answers are too long together. Shorten them, then try again.",
    answersSent: "Your answers stay as they are while your files are being sent.",
    changeAnswers: "Change answers",
    done: "Your request is submitted",
    doneDetail:
      "The team can review it now. Nobody can open it here again, and the team can reach you only if your answers say how.",
    another: "Submit another request",
    closed: {
      title: "This form no longer takes requests",
      detail:
        "It was closed while you had it open, so your request was not submitted. Your text is still here. Copy it if you want to keep it.",
      uncertain:
        "It was closed before an answer arrived, so it is not known whether your request was submitted. Your text is still here. Copy it if you want to keep it.",
      input: "Your text",
      copy: "Copy your text",
      copied: "Your text is copied.",
      notCopied:
        "The browser did not copy your text. It is selected, so copy it with the keyboard or the menu of your browser.",
    },
  },
  id: {
    files: {
      title: "Berkas",
      optional: (most) => `Anda dapat mengirim paling banyak ${most} berkas bersama permintaan.`,
      required: (most) =>
        `Kirim minimal satu berkas bersama permintaan, dan paling banyak ${most}.`,
      withoutStorage:
        "Saat ini berkas tidak dapat dikirim. Anda dapat mengirim permintaan tanpa berkas.",
      unusable:
        "Formulir ini memerlukan berkas, dan saat ini berkas tidak dapat dikirim. Coba lagi nanti.",
      noPlace: (most, names) =>
        `Satu permintaan dapat memiliki paling banyak ${most} berkas, jadi berkas ini tidak ditambahkan: ${names}`,
      waiting: "Belum dikirim",
      attached: "Terkirim",
      remove: "Hapus",
      noRoom:
        "Tidak ada ruang untuk berkas ini. Hapus berkas ini untuk mengirim permintaan tanpa berkas itu.",
      limit:
        "Permintaan ini tidak menerima berkas lagi. Hapus berkas ini, atau ubah jawaban untuk memulai dari awal.",
      rateLimited:
        "Terlalu banyak berkas dikirim dari jaringan Anda. Tunggu beberapa menit, lalu coba lagi.",
    },
    fileNotSent:
      "Permintaan Anda belum dikirim, karena ada berkas yang kurang: berkas itu tidak sampai atau tidak dapat dikirim. Coba lagi atau hapus berkas itu, lalu kirim permintaan.",
    filesLost:
      "Permintaan Anda belum dikirim. Halaman ini dimuat ulang, jadi berkas Anda tidak ada lagi di sini. Pilih lagi berkasnya, lalu kirim permintaan.",
    draftGone:
      "Permintaan Anda belum dikirim, karena berkasnya memerlukan waktu terlalu lama. Kirim lagi permintaan ini.",
    rateLimited:
      "Belum ada yang dikirim, karena terlalu banyak permintaan datang dari jaringan Anda atau melalui formulir ini. Teks Anda tetap ada di sini. Tunggu beberapa menit, lalu coba lagi.",
    tooLarge:
      "Belum ada yang dikirim, karena jawaban Anda secara keseluruhan terlalu panjang. Persingkat, lalu coba lagi.",
    answersSent: "Jawaban Anda tidak berubah selama berkas dikirim.",
    changeAnswers: "Ubah jawaban",
    done: "Permintaan Anda terkirim",
    doneDetail:
      "Tim sekarang dapat meninjaunya. Permintaan ini tidak dapat dibuka lagi di sini, dan tim hanya dapat menghubungi Anda jika jawaban Anda menyebutkan caranya.",
    another: "Kirim permintaan lain",
    closed: {
      title: "Formulir ini tidak lagi menerima permintaan",
      detail:
        "Formulir ditutup saat Anda membukanya, jadi permintaan Anda tidak terkirim. Teks Anda masih ada di sini. Salin jika Anda ingin menyimpannya.",
      uncertain:
        "Formulir ditutup sebelum ada jawaban, jadi belum diketahui apakah permintaan Anda terkirim. Teks Anda masih ada di sini. Salin jika Anda ingin menyimpannya.",
      input: "Teks Anda",
      copy: "Salin teks Anda",
      copied: "Teks Anda sudah disalin.",
      notCopied:
        "Peramban tidak menyalin teks Anda. Teksnya sudah dipilih, jadi salin dengan papan ketik atau menu peramban.",
    },
  },
});
