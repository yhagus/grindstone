export const fileExportMessages = defineMessages({
  en: {
    items: "Export work items",
    selection:
      "The file includes every matching work item across all pages, with the fields you can see when the file is created.",
    audit: "Audit exports",
    dates: "Both dates are optional and use UTC. A range with both dates can cover up to 366 days.",
    invalid: "Check the dates and choose at most 366 days.",
    events:
      "Download installation audit events from all workspaces. Only you can open files in this history.",
    limit: "You already have five files in progress. Wait for one to finish.",
    failures: {
      TOO_LARGE: "There are too many rows. Narrow the selection and try again.",
      ACCESS_LOST: "You no longer had permission when the file was created.",
      GENERATION_FAILED: "The file could not be created. Try again.",
    },
  },
  id: {
    items: "Ekspor item kerja",
    selection:
      "File mencakup semua item kerja yang cocok di seluruh halaman, beserta bidang yang dapat Anda lihat saat file dibuat.",
    audit: "Ekspor audit",
    dates:
      "Kedua tanggal bersifat opsional dan menggunakan UTC. Rentang dengan dua tanggal paling lama 366 hari.",
    invalid: "Periksa tanggal dan pilih paling lama 366 hari.",
    events:
      "Unduh peristiwa audit instalasi dari semua ruang kerja. Hanya Anda yang dapat membuka file dalam riwayat ini.",
    limit: "Lima file Anda sedang dibuat. Tunggu hingga salah satunya selesai.",
    failures: {
      TOO_LARGE: "Terlalu banyak baris. Persempit pilihan dan coba lagi.",
      ACCESS_LOST: "Anda tidak lagi memiliki izin saat file dibuat.",
      GENERATION_FAILED: "File tidak dapat dibuat. Coba lagi.",
    },
  },
});
