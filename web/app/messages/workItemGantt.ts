export const workItemGanttMessages = defineMessages({
  en: {
    scale: { label: "Columns", options: { day: "Days", week: "Weeks", month: "Months" } },
    previous: { day: "Previous month", week: "Previous quarter", month: "Previous year" },
    next: { day: "Next month", week: "Next quarter", month: "Next year" },
    today: "Today",
    chart: "Gantt",
    total: (count: number) =>
      count === 1 ? "1 work item in this period" : `${count} work items in this period`,
    links: {
      title: "Dependencies",
      summary: (count: number) => `Dependencies: ${count}`,
      hint: "A line goes from the end of the work item that comes first to the start of the other one.",
      kind: (name: string, inverseName: string) => `${name} / ${inverseName}`,
      hidden: "No line",
      first: (reading: string) => `The one that reads “${reading}” comes first`,
      standard: "The layout chooses the kinds until you do.",
      reset: "Use the standard kinds",
      none: "No kind of relationship here has a direction.",
      gone: "A kind of relationship that was removed",
      remove: "Remove",
    },
    dependencies: {
      /** The button on a row. */
      open: (key: string, count: number) =>
        count === 1 ? `1 dependency of ${key}` : `${count} dependencies of ${key}`,
      title: (key: string) => `Dependencies of ${key}`,
      contradicted: "The dates contradict this order.",
      contradictions: (count: number) =>
        count === 1
          ? "1 dependency contradicts the dates"
          : `${count} dependencies contradict the dates`,
      undated: "Without dates",
    },
  },
  id: {
    scale: { label: "Kolom", options: { day: "Hari", week: "Minggu", month: "Bulan" } },
    previous: { day: "Bulan sebelumnya", week: "Kuartal sebelumnya", month: "Tahun sebelumnya" },
    next: { day: "Bulan berikutnya", week: "Kuartal berikutnya", month: "Tahun berikutnya" },
    today: "Hari ini",
    chart: "Gantt",
    total: (count: number) => `${count} item kerja dalam periode ini`,
    links: {
      title: "Ketergantungan",
      summary: (count: number) => `Ketergantungan: ${count}`,
      hint: "Garis berjalan dari akhir item kerja yang lebih dahulu ke awal item kerja lainnya.",
      kind: (name: string, inverseName: string) => `${name} / ${inverseName}`,
      hidden: "Tanpa garis",
      first: (reading: string) => `Yang bertuliskan “${reading}” lebih dahulu`,
      standard: "Tata letak memilih jenisnya sampai Anda memilih sendiri.",
      reset: "Gunakan jenis standar",
      none: "Tidak ada jenis hubungan dengan arah di sini.",
      gone: "Jenis hubungan yang sudah dihapus",
      remove: "Hapus",
    },
    dependencies: {
      open: (key: string, count: number) => `${count} ketergantungan ${key}`,
      title: (key: string) => `Ketergantungan ${key}`,
      contradicted: "Tanggalnya bertentangan dengan urutan ini.",
      contradictions: (count: number) => `${count} ketergantungan bertentangan dengan tanggalnya`,
      undated: "Tanpa tanggal",
    },
  },
});
