import type { CustomFieldType } from "~/utils/customFields";
import type { IntakeAttachments } from "~/utils/intake";

import { customFieldMessages } from "./customFields";

const attachmentChoices = defineMessages<Record<IntakeAttachments, string>>({
  en: { none: "No files", optional: "Files are welcome", required: "At least one file" },
  id: {
    none: "Tanpa berkas",
    optional: "Boleh menyertakan berkas",
    required: "Minimal satu berkas",
  },
});
const types: Record<Locale, Record<CustomFieldType, string>> = {
  en: customFieldMessages.en.types,
  id: customFieldMessages.id.types,
};

/** The intake of a project: its forms, the submission of requests and the queue for their review. */
export const intakeMessages = defineMessages({
  en: {
    title: "Intake",
    titleOf: (project: string) => `Intake of ${project}`,
    back: "Back to the intake",
    deletedPerson: "Deleted user",
    anonymous: "Anonymous",
    notPermitted:
      "You do not have permission to submit or review requests in this project. Ask somebody who manages its roles for access.",
    states: { waiting: "Waiting for files" },
    unavailable: {
      form: "This form is not available",
      request: "This request is not available",
      detail: "The address may be wrong, or you may not have access. Ask the team of the project.",
    },
    start: {
      title: "Submit a request",
      detail:
        "Tell the team what you need. They review each request before they decide whether to plan work for it.",
      forms: "Forms",
      noForms: "No form takes requests at the moment.",
      notPermitted:
        "You do not have permission to submit requests in this project. Ask somebody who manages its roles for access.",
      waiting: "Not submitted yet",
      waitingDetail:
        "These requests wait for files. Nobody else sees them, and they are deleted 24 hours after you started them.",
      own: "Your requests",
      noOwn: "You have not submitted any request here.",
    },
    submission: {
      title: "Title",
      titleHint: "What it is about, in one line.",
      titleInvalid: "Enter a title of up to 500 characters.",
      answerMissing: "This question needs an answer.",
      answersRefused: "Nothing is submitted yet. Correct the marked answers.",
      formChanged:
        "Nothing is submitted yet, because somebody changed this form in the meantime. You now see its current questions. Check your answers, then try again.",
      filesRequired: "This form needs at least one file. You add it in the next step.",
      addFiles: "Add files",
      addFilesHint: "You choose them in the next step, before the request is submitted.",
      submit: "Submit request",
      submitting: "Submitting the request",
      continueToFiles: "Continue to files",
      sendAgain: "Send again",
      uncertain:
        "No answer arrived, so it is not known whether your request was submitted. Send it again to find out. That never makes a second request. Until then, it stays as it is.",
      done: "Request submitted",
      doneDetail: (title: string) => `The team can now review “${title}”.`,
      openRequest: "Open your request",
      another: "Submit another request",
      closed: "This form does not take requests at the moment.",
    },
    files: {
      final: "Nobody can add or remove files after the request is submitted.",
      unfinished:
        "The request is not submitted yet, because a file is not attached. Wait for it, try it again or dismiss it.",
    },
    request: {
      loading: "Loading the request",
      author: "Submitted by",
      anonymousDetail:
        "Somebody sent this without an account, through the public link of the form. They hear nothing of what happens here and cannot answer.",
      submittedAt: "Submitted on",
      form: "Form",
      destination: "Intended for",
      closedDestination: "A list that you cannot open",
      deletedDestination: (list: string) => `${list} (deleted)`,
      answers: "Answers",
      noQuestions: "The form asked no questions.",
      noAnswer: "No answer",
      waiting: (isFileRequired: boolean): string =>
        isFileRequired
          ? "This request is not submitted yet. Add at least one file, then submit it. Without that, it is deleted after 24 hours."
          : "This request is not submitted yet. Add your files, then submit it. Without that, it is deleted after 24 hours.",
      justSubmitted: "The request is submitted. The team can now review it.",
    },
    queue: {
      title: "Review",
      detail:
        "Requests that people submitted, the newest first. None of them is planned work until somebody accepts it.",
      filter: "Form",
      everyForm: "All forms",
      archivedForm: (name: string) => `${name} (archived)`,
      unknownForm: "A form that you cannot open",
      count: (total: number) => (total === 1 ? "1 request" : `${total} requests`),
      by: (name: string) => `By ${name}`,
      empty: "Nobody has submitted a request yet.",
      emptyForm: "Nobody has submitted a request through this form.",
    },
    forms: {
      title: "Forms",
      detail: "Each form asks its own questions and leads to a list of this project.",
      filter: "Show forms",
      filters: { active: "Active", archived: "Archived" },
      loading: "Loading the forms",
      loadingOne: "Loading the form",
      empty: { active: "There are no active forms.", archived: "There are no archived forms." },
      leadsTo: (list: string) => `For ${list}`,
      closedDestination: "Its list is not available to you",
      questionCount: (count: number) => (count === 1 ? "1 question" : `${count} questions`),
      closed: "Takes no requests at the moment",
      notPermitted:
        "You do not have permission to manage the forms of this project. Ask somebody who manages its roles for access.",
    },
    fields: {
      name: "Name",
      description: "Description (optional)",
      descriptionHint: "People read it above the questions.",
      list: "List",
      chooseList: "Choose a list",
      listHint: "Requests are meant for this list. Nothing is added to it before a review.",
      listMissing:
        "The list of this form is gone, or you cannot open it. Choose another one to change that.",
      attachments: "Files",
      attachmentChoices: attachmentChoices.en,
      storedNow: (value: string) => `Saved now: ${value || "Nothing"}`,
    },
    questions: {
      title: "Questions",
      none: "No questions yet. Every request has a title.",
      types: types.en,
      unnamed: (position: number) => `Question ${position}`,
      required: "Required",
      ofField: "Custom field",
      edit: "Edit",
      editNamed: (question: string) => `Edit: ${question}`,
      remove: "Remove",
      removeNamed: (question: string) => `Remove: ${question}`,
      notAsked:
        "Nobody is asked this now, because the list does not use its custom field any more.",
      full: (most: number) => `A form can have at most ${most} questions.`,
      add: "Add question",
      field: "Custom field",
      addField: "Ask for this field",
      noFields: "The list has no other custom field that a form can ask for.",
      listFirst: "Choose a list to ask for its custom fields.",
      label: "Question",
      type: "Type of answer",
      fieldHint: "The type, options and limits come from the custom field.",
      help: "Help (optional)",
      isRequired: "An answer is required",
      default: "Default answer (optional)",
      newOptionsHint: "Save the form to choose a new option here.",
    },
    invalid: {
      name: "Enter a name of up to 100 characters. If yours is one, the project already has 200 forms that are not archived, which is the most it can have.",
      description: "Enter a description of up to 10,000 characters.",
      listId: "Choose a list of this project that you can open.",
      questions: "Use at most 50 questions.",
      label: "Enter a question of up to 200 characters.",
      help: "Enter up to 2,000 characters.",
      field:
        "The list does not use this custom field, or the form asks for it twice. Remove the question.",
    },
    refused: {
      invalid: "Nothing is saved yet. Correct the marked fields.",
      changedMeanwhile:
        "Somebody changed this form in the meantime, so nothing is saved yet. You now see the current state, with your changes on top if you made any. Check it, then try again.",
      archived: "This form is archived and takes neither changes nor requests.",
      destinationGone:
        "This form takes no requests at the moment, because its list is not available.",
      fileMissing: "This form needs at least one file. Add it, then submit the request.",
      withoutStorage:
        "The storage for files does not answer. Try again later, or submit the request without files if the form allows that.",
    },
    create: {
      title: "Create a form",
      detail: "People with permission can use it as soon as it is created.",
      submit: "Create form",
      submitting: "Creating the form",
      projectArchived: "This project is archived, so nothing in it can be changed.",
    },
    edit: {
      submit: "Save changes",
      submitting: "Saving",
      discard: "Discard changes",
      unsaved: "Your changes are not saved yet.",
      saved: "The changes are saved.",
    },
    archive: {
      submit: "Archive",
      restore: "Restore",
      title: (date: string) => `Archived on ${date}`,
      detail: "Nobody can submit this form. The requests that people made with it stay.",
      done: (form: string) => `${form} is archived.`,
      restored: (form: string) => `${form} is active again.`,
    },
  },
  id: {
    title: "Permintaan masuk",
    titleOf: (project) => `Permintaan masuk ${project}`,
    back: "Kembali ke permintaan masuk",
    deletedPerson: "Pengguna yang dihapus",
    anonymous: "Anonim",
    notPermitted:
      "Anda tidak memiliki izin untuk mengirim atau meninjau permintaan di proyek ini. Minta akses kepada orang yang mengelola perannya.",
    states: { waiting: "Menunggu berkas" },
    unavailable: {
      form: "Formulir ini tidak tersedia",
      request: "Permintaan ini tidak tersedia",
      detail:
        "Alamatnya mungkin salah, atau Anda tidak memiliki akses. Tanyakan kepada tim proyek.",
    },
    start: {
      title: "Kirim permintaan",
      detail:
        "Sampaikan kebutuhan Anda kepada tim. Mereka meninjau setiap permintaan sebelum memutuskan apakah akan merencanakan pekerjaannya.",
      forms: "Formulir",
      noForms: "Saat ini tidak ada formulir yang menerima permintaan.",
      notPermitted:
        "Anda tidak memiliki izin untuk mengirim permintaan di proyek ini. Minta akses kepada orang yang mengelola perannya.",
      waiting: "Belum dikirim",
      waitingDetail:
        "Permintaan ini menunggu berkas. Orang lain tidak melihatnya, dan permintaan ini dihapus 24 jam setelah Anda memulainya.",
      own: "Permintaan Anda",
      noOwn: "Anda belum mengirim permintaan di sini.",
    },
    submission: {
      title: "Judul",
      titleHint: "Pokok permintaan dalam satu baris.",
      titleInvalid: "Masukkan judul sepanjang paling banyak 500 karakter.",
      answerMissing: "Pertanyaan ini memerlukan jawaban.",
      answersRefused: "Belum ada yang dikirim. Perbaiki jawaban yang ditandai.",
      formChanged:
        "Belum ada yang dikirim, karena seseorang mengubah formulir ini sementara itu. Sekarang Anda melihat pertanyaan terbarunya. Periksa jawaban Anda, lalu coba lagi.",
      filesRequired:
        "Formulir ini memerlukan minimal satu berkas. Anda menambahkannya di langkah berikutnya.",
      addFiles: "Tambah berkas",
      addFilesHint: "Anda memilihnya di langkah berikutnya, sebelum permintaan dikirim.",
      submit: "Kirim permintaan",
      submitting: "Mengirim permintaan",
      continueToFiles: "Lanjut ke berkas",
      sendAgain: "Kirim lagi",
      uncertain:
        "Tidak ada jawaban, jadi belum diketahui apakah permintaan Anda terkirim. Kirim lagi untuk mengetahuinya. Itu tidak akan membuat permintaan kedua. Sampai saat itu, isinya tetap seperti sekarang.",
      done: "Permintaan terkirim",
      doneDetail: (title) => `Tim sekarang dapat meninjau “${title}”.`,
      openRequest: "Buka permintaan Anda",
      another: "Kirim permintaan lain",
      closed: "Saat ini formulir ini tidak menerima permintaan.",
    },
    files: {
      final: "Setelah permintaan dikirim, berkasnya tidak dapat ditambah atau dihapus.",
      unfinished:
        "Permintaan belum dikirim, karena ada berkas yang belum terlampir. Tunggu, coba lagi, atau tutup berkas itu.",
    },
    request: {
      loading: "Memuat permintaan",
      author: "Dikirim oleh",
      anonymousDetail:
        "Seseorang mengirim ini tanpa akun, melalui tautan publik formulir. Orang itu tidak diberi tahu apa pun yang terjadi di sini dan tidak dapat menjawab.",
      submittedAt: "Dikirim pada",
      form: "Formulir",
      destination: "Ditujukan untuk",
      closedDestination: "Daftar yang tidak dapat Anda buka",
      deletedDestination: (list) => `${list} (dihapus)`,
      answers: "Jawaban",
      noQuestions: "Formulir ini tidak mengajukan pertanyaan.",
      noAnswer: "Tidak ada jawaban",
      waiting: (isFileRequired) =>
        isFileRequired
          ? "Permintaan ini belum dikirim. Tambahkan minimal satu berkas, lalu kirim. Jika tidak, permintaan ini dihapus setelah 24 jam."
          : "Permintaan ini belum dikirim. Tambahkan berkas Anda, lalu kirim. Jika tidak, permintaan ini dihapus setelah 24 jam.",
      justSubmitted: "Permintaan sudah dikirim. Tim sekarang dapat meninjaunya.",
    },
    queue: {
      title: "Tinjauan",
      detail:
        "Permintaan yang dikirim orang, dari yang terbaru. Tidak satu pun menjadi pekerjaan terencana sebelum seseorang menerimanya.",
      filter: "Formulir",
      everyForm: "Semua formulir",
      archivedForm: (name) => `${name} (diarsipkan)`,
      unknownForm: "Formulir yang tidak dapat Anda buka",
      count: (total) => `${total} permintaan`,
      by: (name) => `Oleh ${name}`,
      empty: "Belum ada yang mengirim permintaan.",
      emptyForm: "Belum ada yang mengirim permintaan melalui formulir ini.",
    },
    forms: {
      title: "Formulir",
      detail:
        "Setiap formulir memiliki pertanyaannya sendiri dan mengarah ke satu daftar di proyek ini.",
      filter: "Tampilkan formulir",
      filters: { active: "Aktif", archived: "Diarsipkan" },
      loading: "Memuat formulir",
      loadingOne: "Memuat formulir",
      empty: {
        active: "Tidak ada formulir aktif.",
        archived: "Tidak ada formulir yang diarsipkan.",
      },
      leadsTo: (list) => `Untuk ${list}`,
      closedDestination: "Daftarnya tidak tersedia untuk Anda",
      questionCount: (count) => `${count} pertanyaan`,
      closed: "Saat ini tidak menerima permintaan",
      notPermitted:
        "Anda tidak memiliki izin untuk mengelola formulir proyek ini. Minta akses kepada orang yang mengelola perannya.",
    },
    fields: {
      name: "Nama",
      description: "Deskripsi (opsional)",
      descriptionHint: "Orang membacanya di atas pertanyaan.",
      list: "Daftar",
      chooseList: "Pilih daftar",
      listHint:
        "Permintaan ditujukan untuk daftar ini. Tidak ada yang ditambahkan ke sana sebelum ditinjau.",
      listMissing:
        "Daftar formulir ini sudah tidak ada, atau Anda tidak dapat membukanya. Pilih daftar lain untuk mengubahnya.",
      attachments: "Berkas",
      attachmentChoices: attachmentChoices.id,
      storedNow: (value) => `Tersimpan sekarang: ${value || "Kosong"}`,
    },
    questions: {
      title: "Pertanyaan",
      none: "Belum ada pertanyaan. Setiap permintaan memiliki judul.",
      types: types.id,
      unnamed: (position) => `Pertanyaan ${position}`,
      required: "Wajib",
      ofField: "Bidang khusus",
      edit: "Ubah",
      editNamed: (question) => `Ubah: ${question}`,
      remove: "Hapus",
      removeNamed: (question) => `Hapus: ${question}`,
      notAsked:
        "Pertanyaan ini sekarang tidak diajukan, karena daftarnya tidak lagi memakai bidang khusus ini.",
      full: (most) => `Satu formulir dapat memiliki paling banyak ${most} pertanyaan.`,
      add: "Tambah pertanyaan",
      field: "Bidang khusus",
      addField: "Tanyakan bidang ini",
      noFields: "Daftar ini tidak memiliki bidang khusus lain yang dapat ditanyakan formulir.",
      listFirst: "Pilih daftar untuk menanyakan bidang khususnya.",
      label: "Pertanyaan",
      type: "Jenis jawaban",
      fieldHint: "Jenis, opsi, dan batasnya berasal dari bidang khusus.",
      help: "Bantuan (opsional)",
      isRequired: "Jawaban wajib diisi",
      default: "Jawaban bawaan (opsional)",
      newOptionsHint: "Simpan formulir untuk memilih opsi baru di sini.",
    },
    invalid: {
      name: "Masukkan nama sepanjang paling banyak 100 karakter. Jika nama yang dimasukkan sudah sesuai, proyek ini sudah memiliki 200 formulir yang belum diarsipkan, yaitu jumlah terbanyak yang dimungkinkan.",
      description: "Masukkan deskripsi sepanjang paling banyak 10.000 karakter.",
      listId: "Pilih daftar di proyek ini yang dapat Anda buka.",
      questions: "Gunakan paling banyak 50 pertanyaan.",
      label: "Masukkan pertanyaan sepanjang paling banyak 200 karakter.",
      help: "Masukkan paling banyak 2.000 karakter.",
      field:
        "Daftar ini tidak memakai bidang khusus ini, atau formulir menanyakannya dua kali. Hapus pertanyaan ini.",
    },
    refused: {
      invalid: "Belum ada yang disimpan. Perbaiki bidang yang ditandai.",
      changedMeanwhile:
        "Seseorang mengubah formulir ini sementara itu, jadi belum ada yang disimpan. Sekarang Anda melihat keadaan terbarunya, dengan perubahan Anda di atasnya jika ada. Periksa, lalu coba lagi.",
      archived: "Formulir ini diarsipkan dan tidak menerima perubahan maupun permintaan.",
      destinationGone:
        "Saat ini formulir ini tidak menerima permintaan, karena daftarnya tidak tersedia.",
      fileMissing: "Formulir ini memerlukan minimal satu berkas. Tambahkan, lalu kirim permintaan.",
      withoutStorage:
        "Penyimpanan berkas tidak menjawab. Coba lagi nanti, atau kirim permintaan tanpa berkas jika formulirnya mengizinkan.",
    },
    create: {
      title: "Buat formulir",
      detail: "Orang yang memiliki izin dapat memakainya begitu formulir dibuat.",
      submit: "Buat formulir",
      submitting: "Membuat formulir",
      projectArchived: "Proyek ini diarsipkan, jadi isinya tidak dapat diubah.",
    },
    edit: {
      submit: "Simpan perubahan",
      submitting: "Menyimpan",
      discard: "Buang perubahan",
      unsaved: "Perubahan Anda belum disimpan.",
      saved: "Perubahan sudah disimpan.",
    },
    archive: {
      submit: "Arsipkan",
      restore: "Pulihkan",
      title: (date) => `Diarsipkan pada ${date}`,
      detail:
        "Tidak ada yang dapat mengirim formulir ini. Permintaan yang pernah dibuat dengannya tetap ada.",
      done: (form) => `${form} sudah diarsipkan.`,
      restored: (form) => `${form} aktif kembali.`,
    },
  },
});
