export const workItemTimelineMessages = defineMessages({
  en: {
    scale: { label: "Period", options: { week: "Week", month: "Month", quarter: "Quarter" } },
    previous: { week: "Previous week", month: "Previous month", quarter: "Previous quarter" },
    next: { week: "Next week", month: "Next month", quarter: "Next quarter" },
    today: "Today",
    chart: "Timeline",
    all: "All work items",
    hint: "The numbers say how many work items are on the days of their column. Moving a bar changes its dates, never its row.",
    count: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    atLeast: (count: number) =>
      count === 1 ? "at least 1 work item" : `at least ${count} work items`,
    unknown: "not known yet",
    /** What a number is about: some days, or somebody. */
    on: (days: string, count: string) => `${days}: ${count}`,
    incomplete:
      "Not every work item is loaded. A number with ≥ can be higher, and ? means that none is loaded yet. The number beside each name is complete.",
  },
  id: {
    scale: { label: "Periode", options: { week: "Minggu", month: "Bulan", quarter: "Kuartal" } },
    previous: {
      week: "Minggu sebelumnya",
      month: "Bulan sebelumnya",
      quarter: "Kuartal sebelumnya",
    },
    next: { week: "Minggu berikutnya", month: "Bulan berikutnya", quarter: "Kuartal berikutnya" },
    today: "Hari ini",
    chart: "Linimasa",
    all: "Semua item kerja",
    hint: "Angka menunjukkan jumlah item kerja pada hari-hari di kolomnya. Menggeser batang mengubah tanggalnya, bukan barisnya.",
    count: (count: number) => `${count} item kerja`,
    atLeast: (count: number) => `sedikitnya ${count} item kerja`,
    unknown: "belum diketahui",
    on: (days: string, count: string) => `${days}: ${count}`,
    incomplete:
      "Belum semua item kerja dimuat. Angka dengan ≥ bisa lebih tinggi, dan ? berarti belum ada yang dimuat. Angka di samping setiap nama sudah lengkap.",
  },
});
