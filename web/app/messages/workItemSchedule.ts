/** Dates of work items in every layout that shows them over time. */
export const workItemScheduleMessages = defineMessages({
  en: {
    undated: {
      title: "Without dates",
      empty: "No work items without dates.",
      hint: "Drag a work item to a day, or use its button for the dates.",
    },
    loading: "Loading work items",
    more: "Show more work items",
    incomplete: (shown: number, total: number) =>
      `Only ${shown} of ${total} work items on these days are shown.`,
    /** The first and the last day of a work item. */
    span: (first: string, last: string) => `${first} to ${last}`,
    start: (day: string) => `Starts ${day}`,
    due: (day: string) => `Due ${day}`,
    change: (key: string) => `Change dates of ${key}`,
    editor: {
      title: (key: string) => `Dates of ${key}`,
      move: "Move",
      steps: {
        weekEarlier: "1 week earlier",
        dayEarlier: "1 day earlier",
        dayLater: "1 day later",
        weekLater: "1 week later",
      },
      clear: "Remove dates",
      save: "Save dates",
      cancel: "Cancel",
    },
    saved: (key: string, dates: string) => `${key}: ${dates}`,
    cleared: (key: string) => `${key} has no dates now.`,
    refused: (name: string) => `The dates of ${name} are not changed.`,
    reasons: {
      changed: "Somebody changed the work item in the meantime. You see its present dates.",
      forbidden: "You may not change these dates.",
    },
    wanted: (dates: string) => `Your input: ${dates}`,
    tryAgain: "Try again",
    dismiss: "Keep the present dates",
  },
  id: {
    undated: {
      title: "Tanpa tanggal",
      empty: "Tidak ada item kerja tanpa tanggal.",
      hint: "Seret item kerja ke suatu hari, atau gunakan tombol tanggalnya.",
    },
    loading: "Memuat item kerja",
    more: "Tampilkan lebih banyak item kerja",
    incomplete: (shown: number, total: number) =>
      `Hanya ${shown} dari ${total} item kerja pada hari-hari ini yang ditampilkan.`,
    span: (first: string, last: string) => `${first} sampai ${last}`,
    start: (day: string) => `Mulai ${day}`,
    due: (day: string) => `Tenggat ${day}`,
    change: (key: string) => `Ubah tanggal ${key}`,
    editor: {
      title: (key: string) => `Tanggal ${key}`,
      move: "Geser",
      steps: {
        weekEarlier: "1 minggu lebih awal",
        dayEarlier: "1 hari lebih awal",
        dayLater: "1 hari lebih lambat",
        weekLater: "1 minggu lebih lambat",
      },
      clear: "Hapus tanggal",
      save: "Simpan tanggal",
      cancel: "Batal",
    },
    saved: (key: string, dates: string) => `${key}: ${dates}`,
    cleared: (key: string) => `${key} sekarang tanpa tanggal.`,
    refused: (name: string) => `Tanggal ${name} tidak diubah.`,
    reasons: {
      changed: "Seseorang mengubah item kerja ini sementara itu. Anda melihat tanggal terbarunya.",
      forbidden: "Anda tidak boleh mengubah tanggal ini.",
    },
    wanted: (dates: string) => `Isian Anda: ${dates}`,
    tryAgain: "Coba lagi",
    dismiss: "Pertahankan tanggal sekarang",
  },
});
