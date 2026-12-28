/** The connection that brings the changes of others. */
export const liveUpdateMessages = defineMessages({
  en: {
    lost: "You might not see the latest changes by others. Reconnecting.",
    /** The user was at a work item in a list. */
    gone: (key: string) => `${key} is no longer available to you.`,
  },
  id: {
    lost: "Perubahan terbaru dari orang lain mungkin belum terlihat. Menghubungkan kembali.",
    gone: (key: string) => `${key} tidak lagi tersedia untuk Anda.`,
  },
});
