import type { TriageKind } from "~/utils/triage";

import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

/** What each status means, whatever the workspace calls it. */
const meanings = defineMessages<Record<TriageKind, string>>({
  en: {
    submitted: "Nobody has looked at the request yet.",
    under_review: "A reviewer is deciding about the request.",
    needs_information: "The author has a question to answer.",
    snoozed: "The request waits until a time that a reviewer chose.",
    duplicate: "The request repeats another one or a work item.",
    rejected: "The team decided against the request.",
    accepted: "The request became a work item.",
  },
  id: {
    submitted: "Belum ada yang melihat permintaan ini.",
    under_review: "Seorang peninjau sedang memutuskan permintaan ini.",
    needs_information: "Pengirim perlu menjawab pertanyaan.",
    snoozed: "Permintaan menunggu sampai waktu yang dipilih peninjau.",
    duplicate: "Permintaan mengulang permintaan lain atau item kerja.",
    rejected: "Tim memutuskan untuk tidak menerima permintaan ini.",
    accepted: "Permintaan sudah menjadi item kerja.",
  },
});

const catalog = {
  en: describeCatalogInEnglish("triage status", "triage statuses", "workspace"),
  id: describeCatalogInIndonesian("status peninjauan", "workspace"),
};

/** The review of intake requests: statuses, decisions, acceptance, discussion and history. */
export const triageMessages = defineMessages({
  en: {
    settings: {
      title: "Triage statuses",
      detail:
        "The stages of the review of intake requests. Every project of the workspace uses them. What a status means stays the same, whatever you call it.",
      meanings: meanings.en,
      texts: catalog.en,
      notPermitted: "You do not have permission to change the triage statuses of this workspace.",
    },
    filter: {
      name: "Status",
      open: "To review",
      every: "All statuses",
      snoozedUntil: (time: string) => `Snoozed until ${time}`,
      empty: "No request has this status.",
      emptyOpen: "No request is waiting for a review.",
    },
    details: {
      snoozedUntil: "Snoozed until",
      duplicateOf: "Repeats",
      workItem: "Work item",
      closed: "Something that you cannot open",
    },
    review: {
      title: "Decision",
      detail: "Choose what happens to this request.",
      accepted: "This request is accepted. The work item follows its list from now on.",
      steps: {
        start: "Start review",
        continue: "Continue review",
        resume: "Resume review",
        reopen: "Reopen",
        submitted: "Mark as not reviewed",
        needs_information: "Ask for information",
        snoozed: "Snooze",
        duplicate: "Mark as duplicate",
        rejected: "Reject",
        accepted: "Accept into a list",
      },
      saved: (status: string) => `The status is now ${status}.`,
      sending: "Saving the decision",
      cancel: "Cancel",
      changed: (status: string) =>
        `Somebody changed this request in the meantime. Its status is now ${status}. Your input is still here and not sent yet. Check it against the current request, then send it.`,
      over: (status: string) =>
        `Somebody changed this request in the meantime. Its status is now ${status}, so this decision is no longer possible. Your input is not sent.`,
      discard: "Discard input",
      notPermitted:
        "You no longer have permission to decide about this request. Your input is still here and not sent.",
      projectArchived: "This project is archived, so nothing in it can be changed.",
    },
    decision: {
      question: "Question",
      questionHint:
        "The author of the request gets this question and answers it in the discussion.",
      questionHintAnonymous:
        "Nobody gets this question, because the request came without an account. It stays in the discussion for the team.",
      reason: "Reason",
      reasonOptional: "Reason (optional)",
      reasonHint: "The author of the request sees this reason in the history.",
      reasonHintAnonymous:
        "Only the team sees this reason in the history. Whoever sent the request without an account does not hear of it.",
      questionMissing: "Enter a question.",
      reasonMissing: "Enter a reason.",
      tooLong: "Use at most 20,000 characters.",
      moment: "Date and time",
      momentInvalid: "Enter a date and time in the future.",
      snoozeDetail:
        "The request returns to the review at this time, or earlier when you resume it.",
      send: {
        needs_information: "Send question",
        snoozed: "Snooze request",
        duplicate: "Mark as duplicate",
        rejected: "Reject request",
        under_review: "Reopen request",
      },
      original: "What does it repeat?",
      originals: { request: "An intake request", item: "A work item" },
      item: "Work item that it repeats",
      originalMissing: "Choose what this request repeats.",
      originalGone: "What you chose is no longer available. Choose something else.",
      cycle: "What you chose is itself a duplicate of this request. Choose something else.",
    },
    requests: {
      title: "Request that it repeats",
      project: "Project",
      search: "Search by title",
      results: "Requests that match",
      loading: "Loading the requests",
      none: "No other request matches.",
      more: (shown: number, total: number) =>
        `The first ${shown} of ${total}. Type more of the title.`,
      chosen: (title: string) => `Chosen: ${title}`,
    },
    acceptance: {
      detail:
        "This creates one work item. The request keeps its answers, files and discussion, and its author sees that it is accepted.",
      detailAnonymous:
        "This creates one work item. The request keeps its answers, files and discussion. Whoever sent it without an account does not hear of it.",
      list: "List",
      chooseList: "Choose a list",
      noList:
        "You cannot create work items in any list of this project, so you cannot accept the request. Ask somebody who manages its roles for access.",
      intendedGone:
        "The list for which the request was meant is not available to you. Choose another one.",
      listRefused:
        "The request is not accepted yet, because this list is gone or you may no longer create work items there. Choose another one.",
      titleHint: "The request keeps its own title.",
      descriptionHint:
        "The description starts with the answers for which this list has no field. You can change it.",
      kept: {
        title: "Answers that stay in the request",
        detail:
          "The work item does not get these answers. Whoever may read the request still finds them there.",
        reasons: {
          notViewable: "You may not view this field, so you cannot carry the answer over.",
          notEditable: "You may not fill in this field, so you cannot carry the answer over.",
          noDescription:
            "This list has no field that takes the answer, and you may not write the description of the work item.",
        },
        leaveOut: (question: string) => `Leave out the answer to ${question}`,
        undecided:
          "The request is not accepted yet, because the work item would lose this answer. Leave it out, or ask somebody who may fill in the field to accept the request.",
      },
      loading: "Loading the fields of the list",
      refused: "The request is not accepted yet. Correct the marked fields.",
      submit: "Accept and create work item",
      submitting: "Accepting the request",
      done: (key: string) => `The request is accepted as ${key}.`,
      doneHidden: "The request is accepted. You cannot view the work item.",
      repeated: (key: string) =>
        `Somebody else had already accepted this request as ${key}. No second work item was created, and your input was not used.`,
      repeatedHidden:
        "Somebody else had already accepted this request. No second work item was created, and your input was not used.",
      open: (key: string) => `Open ${key}`,
    },
    discussion: {
      title: "Discussion",
      loading: "Loading the discussion",
      none: "Nobody has written yet.",
      question: "Question",
      ownMessage: "Message",
      answer: "Your answer",
      asksYou: "The team needs information from you. Your answer sends the request back to them.",
      reviewerHint: "The author of the request reads this too.",
      anonymousHint:
        "Only the team reads this, because the request came without an account and nobody can answer it.",
      authorHint: "The team that reviews the request reads this.",
      missing: "Enter a message.",
      send: "Send message",
      sendAnswer: "Send answer",
      sending: "Sending",
      sent: "Your message is sent.",
      readOnly: "You can read this discussion but not write in it.",
      lost: "You can no longer write here, so your message is not sent.",
      discard: "Discard message",
    },
    history: {
      title: "History",
      loading: "Loading the history",
      none: "Nobody has decided anything yet.",
      moved: (actor: string, status: string) => `${actor} set the status to ${status}`,
      asked: (actor: string) => `${actor} asked for information`,
      answered: (actor: string) => `${actor} answered the question`,
      snoozed: (actor: string, time: string) => `${actor} snoozed the request until ${time}`,
      resumed: (actor: string) => `${actor} resumed the review`,
      expired: "The snooze ended, and the request is back in the review",
      marked_duplicate: (actor: string) => `${actor} marked the request as a duplicate`,
      rejected: (actor: string) => `${actor} rejected the request`,
      reopened: (actor: string) => `${actor} reopened the request`,
      accepted: (actor: string) => `${actor} accepted the request`,
    },
    refused: {
      changed: (status: string) =>
        `Somebody changed this request in the meantime, so nothing was changed now. Its status is now ${status}.`,
    },
  },
  id: {
    settings: {
      title: "Status peninjauan",
      detail:
        "Tahap peninjauan permintaan masuk. Setiap proyek di ruang kerja memakainya. Arti sebuah status tetap sama, apa pun namanya.",
      meanings: meanings.id,
      texts: catalog.id,
      notPermitted: "Anda tidak memiliki izin untuk mengubah status peninjauan ruang kerja ini.",
    },
    filter: {
      name: "Status",
      open: "Perlu ditinjau",
      every: "Semua status",
      snoozedUntil: (time) => `Ditunda sampai ${time}`,
      empty: "Tidak ada permintaan dengan status ini.",
      emptyOpen: "Tidak ada permintaan yang menunggu peninjauan.",
    },
    details: {
      snoozedUntil: "Ditunda sampai",
      duplicateOf: "Mengulang",
      workItem: "Item kerja",
      closed: "Sesuatu yang tidak dapat Anda buka",
    },
    review: {
      title: "Keputusan",
      detail: "Pilih tindakan untuk permintaan ini.",
      accepted: "Permintaan ini diterima. Mulai sekarang item kerjanya mengikuti daftarnya.",
      steps: {
        start: "Mulai peninjauan",
        continue: "Lanjutkan peninjauan",
        resume: "Kembali meninjau",
        reopen: "Buka lagi",
        submitted: "Tandai belum ditinjau",
        needs_information: "Minta informasi",
        snoozed: "Tunda",
        duplicate: "Tandai sebagai duplikat",
        rejected: "Tolak",
        accepted: "Terima ke daftar",
      },
      saved: (status) => `Statusnya sekarang ${status}.`,
      sending: "Menyimpan keputusan",
      cancel: "Batal",
      changed: (status) =>
        `Seseorang mengubah permintaan ini sementara itu. Statusnya sekarang ${status}. Isian Anda masih ada dan belum dikirim. Bandingkan dengan permintaan terbaru, lalu kirim.`,
      over: (status) =>
        `Seseorang mengubah permintaan ini sementara itu. Statusnya sekarang ${status}, jadi keputusan ini tidak dapat diambil lagi. Isian Anda tidak dikirim.`,
      discard: "Buang isian",
      notPermitted:
        "Anda tidak lagi memiliki izin untuk memutuskan permintaan ini. Isian Anda masih ada dan belum dikirim.",
      projectArchived: "Proyek ini diarsipkan, jadi isinya tidak dapat diubah.",
    },
    decision: {
      question: "Pertanyaan",
      questionHint: "Pengirim permintaan menerima pertanyaan ini dan menjawabnya di diskusi.",
      questionHintAnonymous:
        "Tidak ada yang menerima pertanyaan ini, karena permintaannya dikirim tanpa akun. Pertanyaan ini tersimpan di diskusi untuk tim.",
      reason: "Alasan",
      reasonOptional: "Alasan (opsional)",
      reasonHint: "Pengirim permintaan melihat alasan ini di riwayat.",
      reasonHintAnonymous:
        "Hanya tim yang melihat alasan ini di riwayat. Orang yang mengirim permintaan tanpa akun tidak diberi tahu.",
      questionMissing: "Masukkan pertanyaan.",
      reasonMissing: "Masukkan alasan.",
      tooLong: "Gunakan paling banyak 20.000 karakter.",
      moment: "Tanggal dan waktu",
      momentInvalid: "Masukkan tanggal dan waktu yang akan datang.",
      snoozeDetail:
        "Permintaan kembali ditinjau pada waktu ini, atau lebih awal jika Anda melanjutkannya.",
      send: {
        needs_information: "Kirim pertanyaan",
        snoozed: "Tunda permintaan",
        duplicate: "Tandai sebagai duplikat",
        rejected: "Tolak permintaan",
        under_review: "Buka lagi permintaan",
      },
      original: "Apa yang diulang?",
      originals: { request: "Permintaan masuk", item: "Item kerja" },
      item: "Item kerja yang diulang",
      originalMissing: "Pilih apa yang diulang oleh permintaan ini.",
      originalGone: "Pilihan Anda tidak lagi tersedia. Pilih yang lain.",
      cycle: "Pilihan Anda sendiri merupakan duplikat permintaan ini. Pilih yang lain.",
    },
    requests: {
      title: "Permintaan yang diulang",
      project: "Proyek",
      search: "Cari menurut judul",
      results: "Permintaan yang cocok",
      loading: "Memuat permintaan",
      none: "Tidak ada permintaan lain yang cocok.",
      more: (shown, total) => `${shown} pertama dari ${total}. Ketik judul lebih lengkap.`,
      chosen: (title) => `Dipilih: ${title}`,
    },
    acceptance: {
      detail:
        "Ini membuat satu item kerja. Jawaban, berkas, dan diskusi permintaan tetap ada, dan pengirimnya melihat bahwa permintaannya diterima.",
      detailAnonymous:
        "Ini membuat satu item kerja. Jawaban, berkas, dan diskusi permintaan tetap ada. Orang yang mengirimnya tanpa akun tidak diberi tahu.",
      list: "Daftar",
      chooseList: "Pilih daftar",
      noList:
        "Anda tidak dapat membuat item kerja di daftar mana pun dalam proyek ini, jadi Anda tidak dapat menerima permintaan ini. Minta akses kepada orang yang mengelola perannya.",
      intendedGone: "Daftar tujuan permintaan ini tidak tersedia untuk Anda. Pilih daftar lain.",
      listRefused:
        "Permintaan belum diterima, karena daftar ini sudah tidak ada atau Anda tidak lagi dapat membuat item kerja di sana. Pilih daftar lain.",
      titleHint: "Judul permintaannya sendiri tidak berubah.",
      descriptionHint:
        "Deskripsi dimulai dengan jawaban yang tidak memiliki bidang di daftar ini. Anda dapat mengubahnya.",
      kept: {
        title: "Jawaban yang tetap di permintaan",
        detail:
          "Item kerja tidak mendapat jawaban ini. Orang yang boleh membaca permintaannya tetap menemukannya di sana.",
        reasons: {
          notViewable:
            "Anda tidak boleh melihat bidang ini, jadi Anda tidak dapat memindahkan jawabannya.",
          notEditable:
            "Anda tidak boleh mengisi bidang ini, jadi Anda tidak dapat memindahkan jawabannya.",
          noDescription:
            "Daftar ini tidak memiliki bidang untuk jawaban ini, dan Anda tidak boleh menulis deskripsi item kerjanya.",
        },
        leaveOut: (question) => `Jangan sertakan jawaban untuk ${question}`,
        undecided:
          "Permintaan belum diterima, karena item kerja akan kehilangan jawaban ini. Pilih untuk tidak menyertakannya, atau minta orang yang boleh mengisi bidang ini untuk menerima permintaannya.",
      },
      loading: "Memuat bidang daftar",
      refused: "Permintaan belum diterima. Perbaiki bidang yang ditandai.",
      submit: "Terima dan buat item kerja",
      submitting: "Menerima permintaan",
      done: (key) => `Permintaan diterima sebagai ${key}.`,
      doneHidden: "Permintaan diterima. Anda tidak dapat melihat item kerjanya.",
      repeated: (key) =>
        `Orang lain sudah menerima permintaan ini sebagai ${key}. Tidak ada item kerja kedua yang dibuat, dan isian Anda tidak dipakai.`,
      repeatedHidden:
        "Orang lain sudah menerima permintaan ini. Tidak ada item kerja kedua yang dibuat, dan isian Anda tidak dipakai.",
      open: (key) => `Buka ${key}`,
    },
    discussion: {
      title: "Diskusi",
      loading: "Memuat diskusi",
      none: "Belum ada yang menulis.",
      question: "Pertanyaan",
      ownMessage: "Pesan",
      answer: "Jawaban Anda",
      asksYou:
        "Tim memerlukan informasi dari Anda. Jawaban Anda mengembalikan permintaan ini kepada mereka.",
      reviewerHint: "Pengirim permintaan juga membaca ini.",
      anonymousHint:
        "Hanya tim yang membaca ini, karena permintaannya dikirim tanpa akun dan tidak ada yang dapat menjawabnya.",
      authorHint: "Tim yang meninjau permintaan membaca ini.",
      missing: "Masukkan pesan.",
      send: "Kirim pesan",
      sendAnswer: "Kirim jawaban",
      sending: "Mengirim",
      sent: "Pesan Anda sudah dikirim.",
      readOnly: "Anda dapat membaca diskusi ini, tetapi tidak dapat menulis di dalamnya.",
      lost: "Anda tidak lagi dapat menulis di sini, jadi pesan Anda tidak dikirim.",
      discard: "Buang pesan",
    },
    history: {
      title: "Riwayat",
      loading: "Memuat riwayat",
      none: "Belum ada keputusan.",
      moved: (actor, status) => `${actor} mengubah status menjadi ${status}`,
      asked: (actor) => `${actor} meminta informasi`,
      answered: (actor) => `${actor} menjawab pertanyaan`,
      snoozed: (actor, time) => `${actor} menunda permintaan sampai ${time}`,
      resumed: (actor) => `${actor} melanjutkan peninjauan`,
      expired: "Penundaan berakhir, dan permintaan kembali ditinjau",
      marked_duplicate: (actor) => `${actor} menandai permintaan sebagai duplikat`,
      rejected: (actor) => `${actor} menolak permintaan`,
      reopened: (actor) => `${actor} membuka lagi permintaan`,
      accepted: (actor) => `${actor} menerima permintaan`,
    },
    refused: {
      changed: (status) =>
        `Seseorang mengubah permintaan ini sementara itu, jadi tidak ada yang diubah sekarang. Statusnya sekarang ${status}.`,
    },
  },
});
