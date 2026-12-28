/** The page where an Administrator sees whether the storage of files works and what it holds. */
export const storageDiagnosticsMessages = defineMessages({
  en: {
    title: "Storage",
    detail: "See whether the storage of files works and how much of it is in use.",
    loading: "Checking the storage",
    status: {
      title: "Status",
      checkAgain: "Check again",
      checking: "Checking the storage",
      checked: (time: string) => `Checked ${time}`,
      ready: {
        label: "Ready",
        meaning: "The server reaches the storage, so people can add and download files.",
        advice:
          "There is nothing to do. If transfers still fail in a browser, check the address that browsers use, STORAGE_PUBLIC_ENDPOINT.",
      },
      unreachable: {
        label: "Unreachable",
        meaning:
          "The storage does not answer. Nobody can add or download files, but the lists of files still open.",
        advice:
          "Start the storage, or correct its address, STORAGE_ENDPOINT, or the network. After a new address, restart the server. Otherwise transfers continue on their own.",
      },
      misconfigured: {
        label: "Refuses the server",
        meaning:
          "The storage answers, but it refuses the keys of the server or has no such bucket. Nobody can add or download files.",
        advice:
          "Compare STORAGE_ACCESS_KEY, STORAGE_SECRET_KEY, STORAGE_REGION and STORAGE_BUCKET with the storage, and the clocks of both. Restart the server after a change. The guide docs/installation.md says how to create a missing bucket.",
      },
      not_configured: {
        label: "Not set up",
        meaning: "The server has no keys for a storage, so nobody can add files.",
        advice:
          "Follow the part about the storage in the guide docs/installation.md, then restart the server.",
      },
    },
    usage: {
      title: "Usage",
      detail:
        "Files that no work item has any more also count as complete until they are removed, so do not add these numbers up.",
      files: (count: number, shown: string) => (count === 1 ? "1 file" : `${shown} files`),
      complete: { label: "Complete", detail: "Files that arrived in full." },
      pending: {
        label: "Pending",
        detail: "Uploads on their way, with the room that is reserved for them.",
      },
      reclaimable: { label: "Reclaimable", detail: "What the next cleanup removes." },
    },
    limits: {
      title: "Limits",
      maxFile: "Largest file",
      workspaceQuota: "Quota of each workspace",
    },
    workspaces: {
      title: "Largest workspaces",
      detail: "At most ten, the largest first. Pending uploads count too.",
      empty: "No workspace holds files yet.",
      share: (percentage: string) => `${percentage} of the quota`,
      smallShare: "less than 1% of the quota",
    },
  },
  id: {
    title: "Penyimpanan",
    detail: "Lihat apakah penyimpanan berkas berfungsi dan seberapa banyak yang terpakai.",
    loading: "Memeriksa penyimpanan",
    status: {
      title: "Status",
      checkAgain: "Periksa lagi",
      checking: "Memeriksa penyimpanan",
      checked: (time) => `Diperiksa ${time}`,
      ready: {
        label: "Siap",
        meaning:
          "Server dapat menjangkau penyimpanan, sehingga berkas dapat ditambahkan dan diunduh.",
        advice:
          "Tidak ada yang perlu dilakukan. Jika transfer tetap gagal di browser, periksa alamat yang dipakai browser, STORAGE_PUBLIC_ENDPOINT.",
      },
      unreachable: {
        label: "Tidak terjangkau",
        meaning:
          "Penyimpanan tidak menjawab. Tidak ada yang dapat menambahkan atau mengunduh berkas, tetapi daftar berkas tetap dapat dibuka.",
        advice:
          "Jalankan penyimpanan, atau perbaiki alamatnya, STORAGE_ENDPOINT, atau jaringannya. Setelah alamatnya diubah, mulai ulang server. Selain itu, transfer berlanjut dengan sendirinya.",
      },
      misconfigured: {
        label: "Menolak server",
        meaning:
          "Penyimpanan menjawab, tetapi menolak kunci server atau tidak memiliki bucket yang dimaksud. Tidak ada yang dapat menambahkan atau mengunduh berkas.",
        advice:
          "Cocokkan STORAGE_ACCESS_KEY, STORAGE_SECRET_KEY, STORAGE_REGION, dan STORAGE_BUCKET dengan penyimpanan, serta jam keduanya. Mulai ulang server setelah ada perubahan. Panduan docs/installation.md menjelaskan cara membuat bucket yang belum ada.",
      },
      not_configured: {
        label: "Belum disiapkan",
        meaning:
          "Server tidak memiliki kunci penyimpanan, sehingga tidak ada yang dapat menambahkan berkas.",
        advice:
          "Ikuti bagian tentang penyimpanan dalam panduan docs/installation.md, lalu mulai ulang server.",
      },
    },
    usage: {
      title: "Pemakaian",
      detail:
        "Berkas yang tidak lagi dimiliki item kerja mana pun juga terhitung sebagai selesai sampai dihapus, jadi jangan menjumlahkan angka-angka ini.",
      files: (_count, shown) => `${shown} berkas`,
      complete: { label: "Selesai", detail: "Berkas yang sudah diterima seluruhnya." },
      pending: {
        label: "Tertunda",
        detail: "Unggahan yang sedang berjalan, beserta ruang yang dicadangkan untuknya.",
      },
      reclaimable: {
        label: "Dapat dibersihkan",
        detail: "Yang akan dihapus oleh pembersihan berikutnya.",
      },
    },
    limits: {
      title: "Batas",
      maxFile: "Berkas terbesar",
      workspaceQuota: "Kuota setiap ruang kerja",
    },
    workspaces: {
      title: "Ruang kerja terbesar",
      detail: "Paling banyak sepuluh, dimulai dari yang terbesar. Unggahan tertunda ikut dihitung.",
      empty: "Belum ada ruang kerja yang menyimpan berkas.",
      share: (percentage) => `${percentage} dari kuota`,
      smallShare: "kurang dari 1% dari kuota",
    },
  },
});
