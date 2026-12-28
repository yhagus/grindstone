/** The workload, the scope changes and the results of a cycle. */
export const cycleReportMessages = defineMessages({
  en: {
    loading: "Loading the report",
    items: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    effectCount: (effect: string, count: number) => `${effect}: ${count}`,
    estimate: (unit: string, sum: string) => `${unit}: ${sum}`,
    workload: {
      title: "Workload",
      detail:
        "Shows who has the work items now. A longer bar stands for more of them, without the cancelled ones.",
      recordedDetail:
        "Shows who had the work items when the cycle was closed. A longer bar stands for more of them, without the cancelled ones.",
      shared: "A work item with several assignees counts for each of them.",
      scale: (name: string) => `The estimates use the scale ${name}.`,
      unassigned: "Nobody assigned",
      empty: "There is no work to divide yet.",
      hidden: "You may not view who the work items are assigned to.",
    },
    scope: {
      title: "Scope changes",
      detail: "Compares the work items that the cycle has now with those at its start.",
      recordedDetail:
        "Compares the work items that the cycle had when it was closed with those at its start.",
      both: "A work item that was added and removed again counts in both.",
      withCancelled: "The estimates include cancelled work items.",
      initial: "At the start",
      added: "Added since",
      removed: "Removed since",
      noneAdded: "Nothing was added.",
      noneRemoved: "Nothing was removed.",
      more: (count: number) => (count === 1 ? "1 more" : `${count} more`),
    },
    results: {
      title: "Results",
      detail:
        "The work items as they were when the cycle was closed. A link opens the work item as it is now.",
      empty: "The cycle had no work items that you may view.",
      category: (name: string) => `Category: ${name}`,
      estimate: (label: string) => `Estimate: ${label}`,
      assignees: (names: string) => `Assignees: ${names}`,
      isAdded: "Added after the start",
      isTransferred: "Transferred",
      isTrashed: "In the Trash now",
    },
  },
  id: {
    loading: "Memuat laporan",
    items: (count: number) => `${count} item kerja`,
    effectCount: (effect: string, count: number) => `${effect}: ${count}`,
    estimate: (unit: string, sum: string) => `${unit}: ${sum}`,
    workload: {
      title: "Beban kerja",
      detail:
        "Menampilkan siapa yang memegang item kerja sekarang. Batang yang lebih panjang berarti lebih banyak item kerja, tanpa yang dibatalkan.",
      recordedDetail:
        "Menampilkan siapa yang memegang item kerja saat siklus ditutup. Batang yang lebih panjang berarti lebih banyak item kerja, tanpa yang dibatalkan.",
      shared: "Item kerja dengan beberapa penerima tugas dihitung untuk masing-masing.",
      scale: (name: string) => `Estimasinya memakai skala ${name}.`,
      unassigned: "Belum ditugaskan",
      empty: "Belum ada pekerjaan untuk dibagi.",
      hidden: "Anda tidak dapat melihat kepada siapa item kerja ditugaskan.",
    },
    scope: {
      title: "Perubahan cakupan",
      detail:
        "Membandingkan item kerja yang dimiliki siklus sekarang dengan yang ada saat dimulai.",
      recordedDetail:
        "Membandingkan item kerja yang dimiliki siklus saat ditutup dengan yang ada saat dimulai.",
      both: "Item kerja yang ditambahkan lalu dikeluarkan lagi dihitung di keduanya.",
      withCancelled: "Estimasinya mencakup item kerja yang dibatalkan.",
      initial: "Saat dimulai",
      added: "Ditambahkan sesudahnya",
      removed: "Dikeluarkan sesudahnya",
      noneAdded: "Tidak ada yang ditambahkan.",
      noneRemoved: "Tidak ada yang dikeluarkan.",
      more: (count: number) => `${count} lainnya`,
    },
    results: {
      title: "Hasil",
      detail:
        "Item kerja seperti keadaannya saat siklus ditutup. Tautan membuka item kerja dalam keadaan sekarang.",
      empty: "Siklus ini tidak memiliki item kerja yang dapat Anda lihat.",
      category: (name: string) => `Kategori: ${name}`,
      estimate: (label: string) => `Estimasi: ${label}`,
      assignees: (names: string) => `Penerima tugas: ${names}`,
      isAdded: "Ditambahkan setelah dimulai",
      isTransferred: "Dipindahkan",
      isTrashed: "Sekarang di Sampah",
    },
  },
});
