/** A chart with work items as bars over days. */
export const timeChartMessages = defineMessages({
  en: {
    /** What a screen reader says about a bar. */
    bar: (title: string, dates: string) => `${title}, ${dates}`,
    empty: "No work items in this period.",
    keys: "On a bar, Shift with the left or right arrow moves both dates by a day, Alt and Shift with an arrow moves only the due date, and Ctrl and Shift only the start date. Escape undoes that until it is saved a moment later. F2 changes the dates in fields, and Enter opens the work item.",
  },
  id: {
    bar: (title: string, dates: string) => `${title}, ${dates}`,
    empty: "Tidak ada item kerja dalam periode ini.",
    keys: "Pada batang, Shift dengan panah kiri atau kanan menggeser kedua tanggal satu hari, Alt dan Shift dengan panah hanya menggeser tenggat, dan Ctrl dan Shift hanya tanggal mulai. Escape membatalkannya sebelum disimpan sesaat kemudian. F2 mengubah tanggal dalam isian, dan Enter membuka item kerja.",
  },
});
