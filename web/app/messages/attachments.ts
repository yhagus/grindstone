/** The section with the files of the open work item. Sizes come with their unit, such as "1.5 MB". */
export const attachmentMessages = defineMessages({
  en: {
    title: "Attachments",
    loading: "Loading the attachments",
    none: "No files yet.",
    attachedBy: (person: string) => `Attached by ${person}`,
    download: {
      submit: "Download",
      started: (name: string) => `The browser is saving ${name}.`,
      gone: "This file is no longer available to you.",
    },
    add: {
      choose: "Choose files",
      drop: "or drop them on this section.",
      dropNow: "Drop the files to attach them.",
      largest: (size: string) => `Up to ${size} per file`,
      room: (size: string) => `${size} left in the workspace`,
      types: (names: string) => `Allowed types: ${names}`,
      withoutStorage:
        "Files cannot be added here, because this installation has no storage for files. Ask an administrator.",
    },
    upload: {
      title: "Uploads",
      progress: (name: string) => `Upload of ${name}`,
      steps: {
        waiting: "Waiting for other uploads",
        sending: (percent: string, size: string) => `${percent} of ${size}`,
        confirming: "Checking the file",
        cancelling: "Cancelling",
      },
      cancel: "Cancel",
      retry: "Try again",
      dismiss: "Dismiss",
    },
    outcome: {
      attached: (names: string) => `Attached: ${names}`,
      cancelled: (name: string) => `Not attached: ${name}`,
    },
    refused: {
      type: "Files of this type cannot be attached here.",
      size: (largest: string) => `This file is larger than ${largest}.`,
      room: (room: string) =>
        `This file does not fit into the ${room} that are left in the workspace.`,
      empty: "This file is empty.",
      name: "The name of this file is too long. Use up to 255 characters.",
    },
    failed: {
      interrupted: "The transfer was interrupted. Check your connection and try again.",
      outcomeUnknown:
        "No answer arrived, so it is not known whether the file is attached. Trying again never attaches it twice.",
      typeNotAllowed: "Files of this type cannot be attached here any more.",
      tooLarge: "This file is larger than what is allowed now.",
      quotaExceeded: "The workspace does not have enough room left for this file.",
      limit:
        "No more files can be added here. On a page, people who may not edit it can together add only part of the files that it holds.",
      notUploaded: "The file did not arrive completely. Try again to send it once more.",
      mismatch:
        "What arrived is not the file that you chose. It may have changed meanwhile. Try again to send it once more.",
      expired: "The upload took too long and has ended. Try again to start it anew.",
      storageUnavailable: "The storage for files does not answer. Try again later.",
      forbidden: "You can no longer add files here.",
    },
  },
  id: {
    title: "Lampiran",
    loading: "Memuat lampiran",
    none: "Belum ada berkas.",
    attachedBy: (person: string) => `Dilampirkan oleh ${person}`,
    download: {
      submit: "Unduh",
      started: (name: string) => `Peramban sedang menyimpan ${name}.`,
      gone: "Berkas ini tidak lagi tersedia bagi Anda.",
    },
    add: {
      choose: "Pilih berkas",
      drop: "atau letakkan di bagian ini.",
      dropNow: "Lepaskan berkas untuk melampirkannya.",
      largest: (size: string) => `Maksimal ${size} per berkas`,
      room: (size: string) => `Sisa ${size} di ruang kerja`,
      types: (names: string) => `Jenis yang diizinkan: ${names}`,
      withoutStorage:
        "Berkas tidak dapat ditambahkan di sini, karena instalasi ini tidak memiliki penyimpanan berkas. Hubungi administrator.",
    },
    upload: {
      title: "Unggahan",
      progress: (name: string) => `Unggahan ${name}`,
      steps: {
        waiting: "Menunggu unggahan lain",
        sending: (percent: string, size: string) => `${percent} dari ${size}`,
        confirming: "Memeriksa berkas",
        cancelling: "Membatalkan",
      },
      cancel: "Batalkan",
      retry: "Coba lagi",
      dismiss: "Tutup",
    },
    outcome: {
      attached: (names: string) => `Dilampirkan: ${names}`,
      cancelled: (name: string) => `Tidak dilampirkan: ${name}`,
    },
    refused: {
      type: "Berkas dengan jenis ini tidak dapat dilampirkan di sini.",
      size: (largest: string) => `Berkas ini lebih besar dari ${largest}.`,
      room: (room: string) => `Berkas ini tidak muat dalam sisa ${room} di ruang kerja.`,
      empty: "Berkas ini kosong.",
      name: "Nama berkas ini terlalu panjang. Gunakan paling banyak 255 karakter.",
    },
    failed: {
      interrupted: "Pengiriman terputus. Periksa koneksi Anda, lalu coba lagi.",
      outcomeUnknown:
        "Tidak ada jawaban, jadi belum diketahui apakah berkas ini sudah dilampirkan. Mencoba lagi tidak akan melampirkannya dua kali.",
      typeNotAllowed: "Berkas dengan jenis ini tidak dapat lagi dilampirkan di sini.",
      tooLarge: "Berkas ini lebih besar dari yang diizinkan sekarang.",
      quotaExceeded: "Ruang kerja tidak lagi memiliki cukup ruang untuk berkas ini.",
      limit:
        "Tidak ada lagi berkas yang dapat ditambahkan di sini. Di sebuah halaman, orang yang tidak boleh mengubahnya bersama-sama hanya dapat menambahkan sebagian dari jumlah berkas yang dapat dimuatnya.",
      notUploaded: "Berkas tidak sampai seutuhnya. Coba lagi untuk mengirimnya sekali lagi.",
      mismatch:
        "Yang sampai bukan berkas yang Anda pilih. Mungkin berkas itu berubah sementara itu. Coba lagi untuk mengirimnya sekali lagi.",
      expired: "Unggahan terlalu lama dan sudah berakhir. Coba lagi untuk memulainya dari awal.",
      storageUnavailable: "Penyimpanan berkas tidak menjawab. Coba lagi nanti.",
      forbidden: "Anda tidak lagi dapat menambahkan berkas di sini.",
    },
  },
});
