export const workItemCalendarMessages = defineMessages({
  en: {
    scale: { label: "Period", options: { month: "Month", week: "Week" } },
    previous: { month: "Previous month", week: "Previous week" },
    next: { month: "Next month", week: "Next week" },
    today: "Today",
    total: (count: number) =>
      count === 1 ? "1 work item on these days" : `${count} work items on these days`,
    /** What a screen reader says about a day. */
    day: (day: string, count: number) => {
      if (count === 0) return `${day}, no work items`;
      return count === 1 ? `${day}, 1 work item` : `${day}, ${count} work items`;
    },
    more: (count: number) => `+${count} more`,
    moreOn: (count: number, day: string) => `+${count} more on ${day}`,
    /** The days as a table, for screen readers. */
    grid: (period: string) => `Calendar, ${period}`,
    emptyDay: "No work items on this day.",
    keys: "The arrow keys, Home, End, Page Up and Page Down move between the days. Enter goes to the work items of the day, and Escape back. On a work item, Enter opens it and F2 changes its dates.",
  },
  id: {
    scale: { label: "Periode", options: { month: "Bulan", week: "Minggu" } },
    previous: { month: "Bulan sebelumnya", week: "Minggu sebelumnya" },
    next: { month: "Bulan berikutnya", week: "Minggu berikutnya" },
    today: "Hari ini",
    total: (count: number) => `${count} item kerja pada hari-hari ini`,
    day: (day: string, count: number) =>
      count === 0 ? `${day}, tidak ada item kerja` : `${day}, ${count} item kerja`,
    more: (count: number) => `+${count} lagi`,
    moreOn: (count: number, day: string) => `+${count} lagi pada ${day}`,
    grid: (period: string) => `Kalender, ${period}`,
    emptyDay: "Tidak ada item kerja pada tanggal ini.",
    keys: "Tombol panah, Home, End, Page Up, dan Page Down berpindah antarhari. Enter menuju item kerja pada hari itu, dan Escape kembali. Pada item kerja, Enter membukanya dan F2 mengubah tanggalnya.",
  },
});
