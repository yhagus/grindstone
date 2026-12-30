/** The inbox of a workspace. What a notification says is in `notifications`, by its kind. */
export const inboxMessages = defineMessages({
  en: {
    title: "Inbox",
    detail:
      "What concerns you in this workspace. Clearing an entry never changes the work it is about.",
    /** Read out in place of the number on a counter. */
    unread: (count: number) =>
      count === 1 ? "1 unread notification" : `${count} unread notifications`,
    tabs: "Views of the inbox",
    views: {
      all: "All",
      unread: "Unread",
      mentions: "Mentions",
      replies: "Replies",
      assigned_comments: "Assigned comments",
      assigned_work_items: "Assigned work items",
      reminders: "Reminders",
      snoozed: "Snoozed",
      archived: "Archived",
    },
    empty: {
      all: "You have dealt with everything. News about work that you follow arrives here.",
      unread: "You have read everything.",
      mentions: "Nobody has mentioned you.",
      replies: "Nobody has replied in your threads.",
      assigned_comments: "No comment is assigned to you.",
      assigned_work_items: "There is no news about work items assigned to you.",
      reminders: "No reminder is due.",
      snoozed: "Nothing is snoozed.",
      archived: "Nothing is archived.",
    },
    loading: "Loading the inbox",
    more: "Show older entries",
    readAll: "Mark all as read",
    entries: "Entries",
    choose: (entry: string) => `Select ${entry}`,
    choosePage: "Select all entries shown",
    selection: "Selected entries",
    chosen: (count: number) => `${count} selected`,
    clear: "Clear selection",
    actions: {
      read: "Mark as read",
      unread: "Mark as unread",
      snooze: "Snooze",
      unsnooze: "End snooze",
      archive: "Archive",
      unarchive: "Unarchive",
    },
    convert: "Create work item",
    /** The name of a button in the row of one entry. */
    actionFor: (action: string, entry: string) => `${action}: ${entry}`,
    done: {
      read: (count: number) => `Marked as read: ${count}`,
      unread: (count: number) => `Marked as unread: ${count}`,
      snooze: (count: number) => `Snoozed: ${count}`,
      unsnooze: (count: number) => `No longer snoozed: ${count}`,
      archive: (count: number) => `Archived: ${count}`,
      unarchive: (count: number) => `Brought back from the archive: ${count}`,
      readAll: "Everything here is marked as read.",
    },
    lost: "Some entries are no longer available.",
    /** Before an entry leaves the view with something that the user typed into it. */
    inputLoss: {
      question: "Give up what you typed?",
      detail:
        "The entry leaves this view, and the reason that you typed there is not sent. It is lost then.",
      submit: "Give it up",
    },
    noneLeft: "What you chose is no longer in this view, so nothing was snoozed.",
    arrived: "The inbox has new entries.",
    snooze: {
      hours: (time: string) => `In 3 hours (${time})`,
      tomorrow: (time: string) => `Tomorrow (${time})`,
      week: (time: string) => `In a week (${time})`,
      other: "Choose a date and time",
      title: "Snooze until",
      detail: "The entry returns to your inbox at this time. Nobody else notices.",
      moment: "Date and time",
      invalid: "Enter a date and time in the future.",
      submit: "Snooze",
      cancel: "Cancel",
    },
    snoozedUntil: (time: string) => `Snoozed until ${time}`,
    isUnread: "Unread",
    showOthers: (count: number) =>
      count === 1 ? "1 more notification" : `${count} more notifications`,
    earlier: (count: number) => (count === 1 ? "and 1 earlier one" : `and ${count} earlier ones`),
    notifications: {
      assigned_item: (actor: string) => `${actor} assigned this work item to you`,
      assigned_comment: (actor: string) => `${actor} assigned a comment to you`,
      mentionInComment: (actor: string) => `${actor} mentioned you in a comment`,
      mentionInDescription: (actor: string) => `${actor} mentioned you in the description`,
      mentionOnPage: (actor: string) => `${actor} mentioned you on this page`,
      /** Without anybody who is known to have done it. */
      mentioned: "You are mentioned on this page",
      reply: (actor: string) => `${actor} replied in a thread`,
      status: (actor: string, before: string, after: string) =>
        `${actor} changed the status from ${before} to ${after}`,
      /** Also for a kind that this build does not know. */
      other: (actor: string, action: string) => `${actor} ${action}`,
      fields: (actor: string, fields: string) => `${actor} changed: ${fields}`,
      due: "The due date is near",
      dueOn: (day: string) => `Due on ${day}`,
      automation: (rule: string) => `${rule} notified you of this work item`,
      approval_requested: (actor: string, from: string, to: string) =>
        `${actor} asks for your review: ${from} → ${to}`,
      approval_granted: (actor: string, from: string, to: string) =>
        `${actor} gave the last approval of your request: ${from} → ${to}`,
      approval_rejected: (actor: string, from: string, to: string) =>
        `${actor} rejected your request for approval: ${from} → ${to}`,
      approval_invalidated: (actor: string, from: string, to: string) =>
        `${actor} made an approval invalid that you were part of: ${from} → ${to}`,
      intake_message: (actor: string) => `${actor} wrote about this intake request`,
      /** The status can be a later one than that of the decision. */
      intake_decided: (actor: string, status: string) =>
        `${actor} decided about your intake request. Its status is now ${status}`,
    },
    following: {
      follow: "Follow",
      unfollow: "Unfollow",
      started: "You get the updates of this work item in your inbox.",
      stopped:
        "You no longer get the updates of this work item. Assignments and mentions still arrive.",
      startedPage: "You get the news of the discussion of this page in your inbox.",
      stoppedPage:
        "You no longer get the news of the discussion of this page. Assignments and mentions still arrive.",
    },
  },
  id: {
    title: "Kotak masuk",
    detail:
      "Yang menyangkut Anda di ruang kerja ini. Membereskan entri tidak pernah mengubah pekerjaannya.",
    unread: (count: number) => `${count} notifikasi belum dibaca`,
    tabs: "Tampilan kotak masuk",
    views: {
      all: "Semua",
      unread: "Belum dibaca",
      mentions: "Sebutan",
      replies: "Balasan",
      assigned_comments: "Komentar yang ditugaskan",
      assigned_work_items: "Item kerja yang ditugaskan",
      reminders: "Pengingat",
      snoozed: "Ditunda",
      archived: "Diarsipkan",
    },
    empty: {
      all: "Semuanya sudah Anda bereskan. Kabar tentang pekerjaan yang Anda ikuti akan muncul di sini.",
      unread: "Anda sudah membaca semuanya.",
      mentions: "Belum ada yang menyebut Anda.",
      replies: "Belum ada yang membalas di utas Anda.",
      assigned_comments: "Tidak ada komentar yang ditugaskan kepada Anda.",
      assigned_work_items: "Tidak ada kabar tentang item kerja yang ditugaskan kepada Anda.",
      reminders: "Tidak ada pengingat yang jatuh tempo.",
      snoozed: "Tidak ada yang ditunda.",
      archived: "Tidak ada yang diarsipkan.",
    },
    loading: "Memuat kotak masuk",
    more: "Tampilkan entri yang lebih lama",
    readAll: "Tandai semua sudah dibaca",
    entries: "Entri",
    choose: (entry: string) => `Pilih ${entry}`,
    choosePage: "Pilih semua entri yang tampil",
    selection: "Entri terpilih",
    chosen: (count: number) => `${count} dipilih`,
    clear: "Hapus pilihan",
    actions: {
      read: "Tandai sudah dibaca",
      unread: "Tandai belum dibaca",
      snooze: "Tunda",
      unsnooze: "Akhiri penundaan",
      archive: "Arsipkan",
      unarchive: "Keluarkan dari arsip",
    },
    convert: "Buat item kerja",
    actionFor: (action: string, entry: string) => `${action}: ${entry}`,
    done: {
      read: (count: number) => `Ditandai sudah dibaca: ${count}`,
      unread: (count: number) => `Ditandai belum dibaca: ${count}`,
      snooze: (count: number) => `Ditunda: ${count}`,
      unsnooze: (count: number) => `Tidak lagi ditunda: ${count}`,
      archive: (count: number) => `Diarsipkan: ${count}`,
      unarchive: (count: number) => `Dikembalikan dari arsip: ${count}`,
      readAll: "Semua di sini ditandai sudah dibaca.",
    },
    lost: "Beberapa entri tidak lagi tersedia.",
    inputLoss: {
      question: "Buang yang sudah Anda ketik?",
      detail:
        "Entri ini keluar dari tampilan ini, dan alasan yang Anda ketik di sana belum dikirim. Alasan itu akan hilang.",
      submit: "Buang",
    },
    noneLeft: "Yang Anda pilih tidak ada lagi di tampilan ini, jadi tidak ada yang ditunda.",
    arrived: "Ada entri baru di kotak masuk.",
    snooze: {
      hours: (time: string) => `Dalam 3 jam (${time})`,
      tomorrow: (time: string) => `Besok (${time})`,
      week: (time: string) => `Dalam seminggu (${time})`,
      other: "Pilih tanggal dan waktu",
      title: "Tunda sampai",
      detail: "Entri ini kembali ke kotak masuk Anda pada waktu tersebut. Orang lain tidak tahu.",
      moment: "Tanggal dan waktu",
      invalid: "Masukkan tanggal dan waktu yang akan datang.",
      submit: "Tunda",
      cancel: "Batal",
    },
    snoozedUntil: (time: string) => `Ditunda sampai ${time}`,
    isUnread: "Belum dibaca",
    showOthers: (count: number) => `${count} notifikasi lainnya`,
    earlier: (count: number) => `dan ${count} yang lebih lama`,
    notifications: {
      assigned_item: (actor: string) => `${actor} menugaskan item kerja ini kepada Anda`,
      assigned_comment: (actor: string) => `${actor} menugaskan komentar kepada Anda`,
      mentionInComment: (actor: string) => `${actor} menyebut Anda dalam komentar`,
      mentionInDescription: (actor: string) => `${actor} menyebut Anda dalam deskripsi`,
      mentionOnPage: (actor: string) => `${actor} menyebut Anda di halaman ini`,
      mentioned: "Anda disebut di halaman ini",
      reply: (actor: string) => `${actor} membalas di sebuah utas`,
      status: (actor: string, before: string, after: string) =>
        `${actor} mengubah status dari ${before} menjadi ${after}`,
      other: (actor: string, action: string) => `${actor} ${action}`,
      fields: (actor: string, fields: string) => `${actor} mengubah: ${fields}`,
      due: "Tenggatnya sudah dekat",
      dueOn: (day: string) => `Jatuh tempo pada ${day}`,
      automation: (rule: string) => `${rule} memberi tahu Anda tentang item kerja ini`,
      approval_requested: (actor: string, from: string, to: string) =>
        `${actor} meminta tinjauan Anda: ${from} → ${to}`,
      approval_granted: (actor: string, from: string, to: string) =>
        `${actor} memberikan persetujuan terakhir untuk permintaan Anda: ${from} → ${to}`,
      approval_rejected: (actor: string, from: string, to: string) =>
        `${actor} menolak permintaan persetujuan Anda: ${from} → ${to}`,
      approval_invalidated: (actor: string, from: string, to: string) =>
        `${actor} membuat persetujuan yang melibatkan Anda tidak berlaku lagi: ${from} → ${to}`,
      intake_message: (actor: string) => `${actor} menulis tentang permintaan masuk ini`,
      intake_decided: (actor: string, status: string) =>
        `${actor} memutuskan permintaan masuk Anda. Statusnya sekarang ${status}`,
    },
    following: {
      follow: "Ikuti",
      unfollow: "Berhenti mengikuti",
      started: "Pembaruan item kerja ini masuk ke kotak masuk Anda.",
      stopped:
        "Anda tidak lagi menerima pembaruan item kerja ini. Penugasan dan sebutan tetap masuk.",
      startedPage: "Kabar diskusi halaman ini masuk ke kotak masuk Anda.",
      stoppedPage:
        "Anda tidak lagi menerima kabar diskusi halaman ini. Penugasan dan sebutan tetap masuk.",
    },
  },
});
