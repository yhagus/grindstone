/** The download of a page as a file. The API writes the words inside the file. */
export const pageExportMessages = defineMessages({
  en: {
    action: "Export as Markdown or PDF",
    title: (name: string) => `Export ${name}`,
    detail: "Downloads the saved text of this page as a file. The pages below it are not included.",
    format: "Format",
    formats: { markdown: "Markdown", pdf: "PDF" },
    omissions: {
      title: "What the file leaves out",
      markdown: "Images, videos and files appear only by name, and underlining is dropped.",
      pdf: "Videos and files appear only by name. Emoji and some scripts, such as Chinese and Arabic, appear as codes. Markdown keeps them.",
      references: "Anything mentioned that you cannot open appears as “(not available)”.",
    },
    unsaved:
      "Some of your edits are not saved yet, so the file will not have them. Close this to go back to them, or export the page as it is saved.",
    submit: "Export",
    submitWithoutEdits: "Export without them",
    stop: "Stop",
    steps: {
      saving: "Saving your last edits",
      writing: "Preparing the file",
      receiving: "Downloading the file",
      stopped: "The export was stopped.",
    },
    progress: "Downloaded",
    done: (file: string) => `${file} is downloaded.`,
    failed: {
      busy: "Too many pages are being exported right now. Try again in a few seconds.",
      busyFor: (seconds: number) =>
        `Too many pages are being exported right now. Try again in ${seconds} ${seconds === 1 ? "second" : "seconds"}.`,
      tooLarge: {
        markdown: "This page is too large to export. Move part of it to another page first.",
        pdf: "This page is too large for a PDF. Try Markdown, or move part of it to another page first.",
      },
      gone: "Nothing was exported. The page was deleted, or it is closed to you now.",
    },
  },
  id: {
    action: "Ekspor ke Markdown atau PDF",
    title: (name: string) => `Ekspor ${name}`,
    detail:
      "Mengunduh teks halaman ini yang sudah disimpan sebagai berkas. Halaman di bawahnya tidak disertakan.",
    format: "Format",
    formats: { markdown: "Markdown", pdf: "PDF" },
    omissions: {
      title: "Yang tidak ada di dalam berkas",
      markdown: "Gambar, video, dan berkas hanya muncul sebagai nama, dan garis bawah dihilangkan.",
      pdf: "Video dan berkas hanya muncul sebagai nama. Emoji dan beberapa aksara, seperti Tionghoa dan Arab, muncul sebagai kode. Markdown mempertahankannya.",
      references:
        "Apa pun yang disebut tetapi tidak dapat Anda buka muncul sebagai “(tidak tersedia)”.",
    },
    unsaved:
      "Sebagian perubahan Anda belum disimpan, jadi tidak akan ada di dalam berkas. Tutup dialog ini untuk kembali ke perubahan itu, atau ekspor halaman seperti yang tersimpan.",
    submit: "Ekspor",
    submitWithoutEdits: "Ekspor tanpa perubahan itu",
    stop: "Hentikan",
    steps: {
      saving: "Menyimpan perubahan terakhir Anda",
      writing: "Menyiapkan berkas",
      receiving: "Mengunduh berkas",
      stopped: "Ekspor dihentikan.",
    },
    progress: "Terunduh",
    done: (file: string) => `${file} sudah diunduh.`,
    failed: {
      busy: "Terlalu banyak halaman yang sedang diekspor. Coba lagi dalam beberapa detik.",
      busyFor: (seconds: number) =>
        `Terlalu banyak halaman yang sedang diekspor. Coba lagi dalam ${seconds} detik.`,
      tooLarge: {
        markdown:
          "Halaman ini terlalu besar untuk diekspor. Pindahkan sebagian isinya ke halaman lain dahulu.",
        pdf: "Halaman ini terlalu besar untuk PDF. Coba Markdown, atau pindahkan sebagian isinya ke halaman lain dahulu.",
      },
      gone: "Tidak ada yang diekspor. Halaman dihapus, atau sekarang tertutup bagi Anda.",
    },
  },
});
