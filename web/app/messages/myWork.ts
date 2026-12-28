/** The personal work of the user in a workspace. */
export const myWorkMessages = defineMessages({
  en: {
    title: "My Work",
    detail: (workspace: string) =>
      `Your part of the work in ${workspace}, from every project that you can open.`,
    groupNavigation: "Groups of My Work",
    groups: {
      today: "Today",
      overdue: "Overdue",
      upcoming: "Upcoming",
      no_due_date: "No due date",
      created: "Created by me",
      subscribed: "Subscribed",
      delegated: "Delegated by me",
      completed: "Completed",
    },
    /** Read out in place of the number beside a group. */
    count: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    empty: {
      today: "Nothing assigned to you is due today.",
      overdue: "Nothing assigned to you is overdue.",
      upcoming: "Nothing assigned to you is due after today.",
      no_due_date: "Everything assigned to you has a due date.",
      created: "You have no open work items that you created.",
      subscribed: "You follow no open work items.",
      delegated: "You have assigned no open work items to anybody else.",
      completed: "Nothing assigned to you is completed yet.",
    },
  },
  id: {
    title: "Pekerjaan Saya",
    detail: (workspace: string) =>
      `Bagian Anda dari pekerjaan di ${workspace}, dari semua proyek yang dapat Anda buka.`,
    groupNavigation: "Kelompok Pekerjaan Saya",
    groups: {
      today: "Hari ini",
      overdue: "Terlambat",
      upcoming: "Mendatang",
      no_due_date: "Tanpa tenggat",
      created: "Saya buat",
      subscribed: "Saya ikuti",
      delegated: "Saya delegasikan",
      completed: "Selesai",
    },
    count: (count: number) => `${count} item kerja`,
    empty: {
      today: "Tidak ada tugas Anda yang jatuh tempo hari ini.",
      overdue: "Tidak ada tugas Anda yang terlambat.",
      upcoming: "Tidak ada tugas Anda yang jatuh tempo setelah hari ini.",
      no_due_date: "Semua tugas Anda memiliki tenggat.",
      created: "Tidak ada item kerja terbuka yang Anda buat.",
      subscribed: "Anda tidak mengikuti item kerja terbuka apa pun.",
      delegated: "Anda belum menugaskan item kerja terbuka kepada orang lain.",
      completed: "Belum ada tugas Anda yang selesai.",
    },
  },
});
