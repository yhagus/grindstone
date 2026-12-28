/** How far the work of a cycle or module is, in one line of a list. */
export const itemProgressMessages = defineMessages({
  en: {
    empty: "No work items",
    completedOf: (completed: number, total: number) =>
      `${completed} of ${total} work items completed`,
    inProgress: (count: number) => `${count} in progress`,
  },
  id: {
    empty: "Tidak ada item kerja",
    completedOf: (completed: number, total: number) =>
      `${completed} dari ${total} item kerja selesai`,
    inProgress: (count: number) => `${count} sedang berjalan`,
  },
});
