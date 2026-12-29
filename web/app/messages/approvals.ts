import type {
  ApprovalInvalidation,
  ApprovalOutcome,
  ApprovalStep,
  ApprovalSubmission,
} from "~/utils/approvals";

export interface ApprovalMessages {
  title: string;
  detail: string;
  loading: string;
  none: string;
  earlier: string;
  linkBroken: string;
  /** The transition that a request is about. */
  transition: (from: string, to: string) => string;
  submissionStates: Record<ApprovalSubmission["state"], string>;
  stepStates: Record<ApprovalStep["state"], string>;
  unknownState: string;
  yourTurn: string;
  /** What the user did last, read out. */
  outcome: Record<ApprovalOutcome, string>;
  request: {
    requestedBy: (person: string) => string;
    submission: (number: number, person: string) => string;
    /** What the submission waits for. */
    needs: (step: number, steps: number, approvals: number) => string;
    awaited: (reviewers: string) => string;
    nobodyAwaited: string;
    notCurrent: (from: string, to: string) => string;
    rejection: (person: string) => string;
    /** That the transition takes this approval into account. */
    required: string;
    /** That it does not, although it requires one. */
    notCounting: string;
    /** Which changes of the work item end it. */
    endsWith: (fields: string) => string;
    ready: string;
    notGranted: string;
    showSteps: string;
    hideSteps: string;
  };
  step: {
    title: (number: number) => string;
    approvals: (given: number, needed: number) => string;
    reviewers: string;
    holdersOf: (role: string) => string;
    hiddenRole: string;
    hiddenRoleDetail: string;
    deletedRole: string;
    cannotDecide: (person: string) => string;
    decisions: string;
    noDecisions: string;
    decided: Record<"approved" | "rejected", (person: string) => string>;
    /** Stands for what a later version of the API knows. */
    decidedOtherwise: (person: string) => string;
    reason: string;
  };
  /** What ended an approval, or used it up. */
  ending: Record<ApprovalInvalidation["reason"], string> & {
    changed: string;
    hiddenFields: (count: number) => string;
    unknown: string;
    used: (moment: string) => string;
  };
  submissions: {
    show: (count: number) => string;
    loading: string;
    title: (number: number) => string;
    submittedBy: (person: string) => string;
    earlier: string;
  };
  /** The editor of the steps. */
  edit: {
    title: string;
    order: string;
    people: string;
    roles: string;
    roleWithPeople: (role: string, people: number) => string;
    noLongerOffered: (name: string) => string;
    unknownPerson: string;
    deletedPerson: string;
    threshold: string;
    thresholdHint: string;
    add: string;
    remove: string;
    removeNamed: (step: string) => string;
    full: (most: number) => string;
    loading: string;
    nobodyOffered: string;
    noReviewers: string;
    personUnavailable: string;
    roleUnavailable: string;
    thresholdInvalid: string;
    thresholdOutOfReach: string;
  };
  /** The approval that a transition requires. */
  policy: {
    title: string;
    /** That somebody who was chosen is gone. */
    lost: string;
    fields: string;
    fieldsDetail: string;
    noFields: string;
    standardFields: string;
    customFields: string;
    loadingCustomFields: string;
    deletedField: (key: string) => string;
    /** What a change of it does to the approvals that are there. */
    ends: string;
    personUnavailable: string;
    roleUnavailable: string;
    thresholdOutOfReach: string;
  };
  create: {
    open: string;
    target: (from: string) => string;
    choose: string;
    chooseTarget: string;
    targetGone: string;
    alreadyOpen: string;
    noTransitions: (status: string) => string;
    loading: string;
    asking: string;
    /** That the transition brings its own steps. */
    dictated: string;
    submit: string;
    submitting: string;
    discard: string;
    cancel: string;
    statusChanged: (status: string) => string;
    forbidden: string;
    /** For somebody who was led here and may not ask. */
    askSomebody: string;
  };
  resubmit: {
    open: string;
    detail: string;
    /** The same when the transition brings its own steps. */
    detailDictated: string;
    submit: string;
    impossible: string;
  };
  withdraw: { submit: string; question: string };
  decide: {
    approve: string;
    reject: string;
    /** The name of a button beside others like it. */
    actionFor: (action: string, request: string) => string;
    reason: string;
    reasonHint: string;
    reasonMissing: string;
    reasonTooLong: (most: number) => string;
    submitRejection: string;
    cancel: string;
    discard: string;
    /** Why a typed reason can no longer be sent. */
    over: string;
  };
  refusals: {
    changed: string;
    alreadyOpen: string;
    stepNotOpen: string;
    alreadyDecided: string;
    statusChanged: string;
    notReviewer: string;
    forbidden: string;
    outOfReach: string;
    alreadyMet: string;
    policyChanged: string;
  };
  inbox: {
    nothingToDecide: string;
  };
}

/** Asking for approvals of a transition, deciding about them, and what was decided. */
export const approvalMessages = defineMessages<ApprovalMessages>({
  en: {
    title: "Approvals",
    detail:
      "Ask others whether this work item may go to another status. An approval does not move the work item.",
    loading: "Loading the approvals",
    none: "Nobody has asked for an approval yet.",
    earlier: "Show earlier requests",
    linkBroken: "The approval request of this link is not available on this work item.",
    transition: (from, to) => `${from} → ${to}`,
    submissionStates: {
      pending: "In review",
      approved: "Approved",
      rejected: "Rejected",
      withdrawn: "Withdrawn",
      invalidated: "No longer valid",
    },
    stepStates: {
      waiting: "Not open yet",
      open: "Open",
      approved: "Approved",
      rejected: "Rejected",
      closed: "Ended without a result",
    },
    unknownState: "Another state",
    yourTurn: "Your turn",
    outcome: {
      requested: "The approval is requested.",
      resubmitted: "The request is submitted again.",
      approved: "Your approval is recorded.",
      rejected: "Your rejection is recorded.",
      withdrawn: "The request is withdrawn.",
    },
    request: {
      requestedBy: (person) => `Requested by ${person}`,
      submission: (number, person) => `Submission ${number}, by ${person}`,
      needs: (step, steps, approvals) =>
        approvals === 1
          ? `Step ${step} of ${steps} still needs 1 approval.`
          : `Step ${step} of ${steps} still needs ${approvals} approvals.`,
      awaited: (reviewers) => `It is the turn of: ${reviewers}`,
      nobodyAwaited: "Nobody who is named there can decide at the moment.",
      notCurrent: (from, to) =>
        `This work item cannot go from ${from} to ${to} at the moment, because it has another status, its workflow changed or it is archived. Nobody can decide until it can again.`,
      rejection: (person) => `${person} rejected it:`,
      required: "The transition requires this approval.",
      notCounting:
        "The transition requires an approval, and this one does not count for it. Its steps were chosen by whoever asked.",
      endsWith: (fields) => `It ends as soon as one of these changes: ${fields}`,
      ready:
        "The work item can take the transition once nothing else is missing. That uses the approval up.",
      notGranted:
        "The approval alone moves nothing: none of your roles lets you make this transition with this work item now.",
      showSteps: "Show steps and decisions",
      hideSteps: "Hide steps and decisions",
    },
    step: {
      title: (number) => `Step ${number}`,
      approvals: (given, needed) => `Approvals: ${given} of ${needed}`,
      reviewers: "Reviewers",
      holdersOf: (role) => `everybody with the role ${role}`,
      hiddenRole: "everybody with a role that you may not see",
      hiddenRoleDetail:
        "The name of a role is left out unless you hold it, may read roles or may request approvals here.",
      deletedRole: "a role that is deleted",
      cannotDecide: (person) => `${person} (cannot decide at the moment)`,
      decisions: "Decisions",
      noDecisions: "Nobody has decided in this step.",
      decided: {
        approved: (person) => `${person} approved`,
        rejected: (person) => `${person} rejected`,
      },
      decidedOtherwise: (person) => `${person} made another decision`,
      reason: "Reason",
    },
    ending: {
      material_change:
        "The work item changed after it was submitted, so the reviewers have to look at it again. The decisions stay readable.",
      policy_change:
        "The approval that the transition requires changed, so this one no longer counts. The decisions stay readable.",
      transition_gone:
        "The transition was deleted, or the work item came into another workflow. The decisions stay readable.",
      changed: "What changed:",
      hiddenFields: (count) =>
        count === 1 ? "1 field that you may not view" : `${count} fields that you may not view`,
      unknown: "It ended for a reason that this version of the application does not know.",
      used: (moment) =>
        `The work item took the transition on ${moment}, which used this approval up. The next time needs another one.`,
    },
    submissions: {
      show: (count) =>
        count === 1 ? "Show 1 earlier submission" : `Show ${count} earlier submissions`,
      loading: "Loading the earlier submissions",
      title: (number) => `Submission ${number}`,
      submittedBy: (person) => `Submitted by ${person}`,
      earlier: "Show earlier submissions",
    },
    edit: {
      title: "Steps",
      order:
        "The steps open one after the other. Within a step, the reviewers decide in any order. One rejection ends the review.",
      people: "People",
      roles: "Roles",
      roleWithPeople: (role, people) =>
        people === 1 ? `${role} (1 person now)` : `${role} (${people} people now)`,
      noLongerOffered: (name) => `${name} (cannot review now)`,
      unknownPerson: "Somebody who cannot review any more",
      deletedPerson: "A deleted account",
      threshold: "Approvals needed",
      thresholdHint: "So many different people have to approve before the next step opens.",
      add: "Add step",
      remove: "Remove",
      removeNamed: (step) => `Remove ${step}`,
      full: (most) => `A request can have up to ${most} steps.`,
      loading: "Loading the people and roles",
      nobodyOffered:
        "Nobody else can view this work item, so there is nobody to ask. Give somebody access first.",
      noReviewers: "Choose at least one person or role.",
      personUnavailable:
        "Somebody chosen here cannot review this work item. Whoever asks cannot decide, and reviewers need access to the work item.",
      roleUnavailable: "Nobody else holds one of these roles here. Choose another one.",
      thresholdInvalid: "Enter a whole number from 1 to 100.",
      thresholdOutOfReach:
        "Fewer people than this could decide in the step now. Lower the number, or choose more reviewers.",
    },
    policy: {
      title: "The required approval",
      lost: "A person or a role that is chosen here is deleted or no longer in the workspace. Take it out and choose somebody else. Until you save that, no requirement of this transition can be saved, and new requests may be impossible.",
      fields: "Fields that need another review",
      fieldsDetail:
        "When one of these changes, a review in progress and an approval that is not used yet end. The reviewers are notified. A comment ends nothing.",
      noFields: "None is chosen, so an approval stays valid whatever changes.",
      standardFields: "Standard fields",
      customFields: "Custom fields",
      loadingCustomFields: "Loading the custom fields",
      deletedField: (key) => `${key} (deleted, take it out)`,
      ends: "Saving this ends every review in progress for this transition and every approval that is not used yet. The reviewers are notified, and each work item needs a new request if an approval is still required.",
      personUnavailable:
        "Somebody chosen here is deleted, disabled or no longer in the workspace. Choose somebody else.",
      roleUnavailable: "One of these roles is deleted. Choose another one.",
      thresholdOutOfReach:
        "Without a role, a step needs at least as many people as approvals. Lower the number, or choose more reviewers.",
    },
    create: {
      open: "Ask for an approval",
      target: (from) => `From ${from} to`,
      choose: "Choose a status",
      chooseTarget: "Choose the status that the work item should go to.",
      targetGone: "The workflow no longer leads to this status. Choose another one.",
      alreadyOpen:
        "An approval of this transition is already in review. Wait for its result, or withdraw it first.",
      noTransitions: (status) =>
        `The workflow leads nowhere from ${status}, so there is nothing to approve.`,
      loading: "Loading the workflow",
      asking: "Whoever asks cannot decide.",
      dictated:
        "This transition requires an approval with these steps. Whoever asks cannot choose others.",
      submit: "Send request",
      submitting: "Sending request",
      discard: "Discard request",
      cancel: "Cancel",
      statusChanged: (status) =>
        `The status of the work item is now ${status}, so nothing was sent. Choose the next status again. Your steps are still here.`,
      forbidden:
        "You can no longer request approvals of this work item, so your request was not sent. Copy what you need, or discard it.",
      askSomebody:
        "The next status needs an approval that nobody has asked for yet, and you may not request approvals here. Ask somebody who may.",
    },
    resubmit: {
      open: "Submit again",
      detail: "This starts a new review with these steps. The former submission stays readable.",
      detailDictated:
        "This starts a new review with the steps that the transition requires now. The former submission stays readable.",
      submit: "Submit again",
      impossible:
        "This request cannot be submitted again at the moment. Look at its current state above. Your steps are not sent.",
    },
    withdraw: {
      submit: "Withdraw",
      question: "Withdraw this request? The review ends without a result. You can submit it again.",
    },
    decide: {
      approve: "Approve",
      reject: "Reject",
      actionFor: (action, request) => `${action}: ${request}`,
      reason: "Why do you reject it?",
      reasonHint: "Everybody who can view the work item can read this.",
      reasonMissing: "Say what has to change, so that the requester can act on it.",
      reasonTooLong: (most) => `Use up to ${most} characters.`,
      submitRejection: "Send rejection",
      cancel: "Cancel",
      discard: "Discard reason",
      over: "It is not your turn any more, so your reason was not sent.",
    },
    refusals: {
      changed:
        "Nothing was recorded, because this request changed in the meantime. You see its current state now.",
      alreadyOpen:
        "Nothing was sent, because an approval of this transition is already in review. You see it in the list now.",
      stepNotOpen:
        "Nothing was recorded, because the steps before this one are not finished yet. You can decide once it opens.",
      alreadyDecided:
        "You have already decided in this step. Each person counts once, also with several roles.",
      statusChanged:
        "Nothing was recorded, because the work item has another status now or its workflow changed. The review goes on when the work item returns.",
      notReviewer: "Nothing was recorded, because you are not a reviewer of this step any more.",
      forbidden: "Nothing was changed, because you may not do this with approvals here any more.",
      outOfReach:
        "Nothing was sent, because in one of the steps fewer people than needed could decide about this work item now. Whoever asks does not count. Somebody has to get access to it, or whoever manages the workflow has to choose other reviewers.",
      alreadyMet:
        "Nothing was sent, because the work item has this approval already. Only something else can still keep it from the next status.",
      policyChanged:
        "Nothing was sent, because the steps that the transition requires changed in the meantime. Look at the current steps, then send it again.",
    },
    inbox: {
      nothingToDecide: "You have nothing to decide here now.",
    },
  },
  id: {
    title: "Persetujuan",
    detail:
      "Tanyakan kepada orang lain apakah item kerja ini boleh pindah ke status lain. Persetujuan tidak memindahkan item kerja.",
    loading: "Memuat persetujuan",
    none: "Belum ada yang meminta persetujuan.",
    earlier: "Tampilkan permintaan sebelumnya",
    linkBroken: "Permintaan persetujuan dari tautan ini tidak tersedia di item kerja ini.",
    transition: (from, to) => `${from} → ${to}`,
    submissionStates: {
      pending: "Sedang ditinjau",
      approved: "Disetujui",
      rejected: "Ditolak",
      withdrawn: "Ditarik",
      invalidated: "Tidak berlaku lagi",
    },
    stepStates: {
      waiting: "Belum dibuka",
      open: "Terbuka",
      approved: "Disetujui",
      rejected: "Ditolak",
      closed: "Berakhir tanpa hasil",
    },
    unknownState: "Keadaan lain",
    yourTurn: "Giliran Anda",
    outcome: {
      requested: "Persetujuan sudah diminta.",
      resubmitted: "Permintaan sudah diajukan lagi.",
      approved: "Persetujuan Anda sudah dicatat.",
      rejected: "Penolakan Anda sudah dicatat.",
      withdrawn: "Permintaan sudah ditarik.",
    },
    request: {
      requestedBy: (person) => `Diminta oleh ${person}`,
      submission: (number, person) => `Pengajuan ${number}, oleh ${person}`,
      needs: (step, steps, approvals) =>
        `Langkah ${step} dari ${steps} masih memerlukan ${approvals} persetujuan.`,
      awaited: (reviewers) => `Sekarang giliran: ${reviewers}`,
      nobodyAwaited: "Saat ini tidak ada orang yang disebut di sana yang dapat memutuskan.",
      notCurrent: (from, to) =>
        `Saat ini item kerja ini tidak dapat pindah dari ${from} ke ${to}, karena statusnya lain, alur kerjanya berubah, atau item ini diarsipkan. Tidak ada yang dapat memutuskan sampai hal itu mungkin lagi.`,
      rejection: (person) => `${person} menolaknya:`,
      required: "Transisi ini mensyaratkan persetujuan ini.",
      notCounting:
        "Transisi ini mensyaratkan persetujuan, dan yang ini tidak dihitung. Langkah-langkahnya dipilih oleh yang meminta.",
      endsWith: (fields) =>
        `Persetujuan ini berakhir begitu salah satu dari ini berubah: ${fields}`,
      ready:
        "Item kerja dapat melewati transisi ini jika tidak ada lagi yang kurang. Setelah itu persetujuan ini habis terpakai.",
      notGranted:
        "Persetujuan saja tidak memindahkan apa pun: saat ini tidak ada peran Anda yang mengizinkan transisi ini untuk item kerja ini.",
      showSteps: "Tampilkan langkah dan keputusan",
      hideSteps: "Sembunyikan langkah dan keputusan",
    },
    step: {
      title: (number) => `Langkah ${number}`,
      approvals: (given, needed) => `Persetujuan: ${given} dari ${needed}`,
      reviewers: "Peninjau",
      holdersOf: (role) => `semua orang dengan peran ${role}`,
      hiddenRole: "semua orang dengan peran yang tidak dapat Anda lihat",
      hiddenRoleDetail:
        "Nama peran tidak ditampilkan kecuali Anda memegangnya, boleh melihat peran, atau boleh meminta persetujuan di sini.",
      deletedRole: "peran yang sudah dihapus",
      cannotDecide: (person) => `${person} (saat ini tidak dapat memutuskan)`,
      decisions: "Keputusan",
      noDecisions: "Belum ada yang memutuskan di langkah ini.",
      decided: {
        approved: (person) => `${person} menyetujui`,
        rejected: (person) => `${person} menolak`,
      },
      decidedOtherwise: (person) => `${person} membuat keputusan lain`,
      reason: "Alasan",
    },
    ending: {
      material_change:
        "Item kerja berubah setelah diajukan, jadi para peninjau harus melihatnya lagi. Keputusannya tetap dapat dibaca.",
      policy_change:
        "Persetujuan yang disyaratkan transisi ini berubah, jadi yang ini tidak dihitung lagi. Keputusannya tetap dapat dibaca.",
      transition_gone:
        "Transisinya dihapus, atau item kerja masuk ke alur kerja lain. Keputusannya tetap dapat dibaca.",
      changed: "Yang berubah:",
      hiddenFields: (count) => `${count} bidang yang tidak boleh Anda lihat`,
      unknown: "Persetujuan ini berakhir karena alasan yang tidak dikenal versi aplikasi ini.",
      used: (moment) =>
        `Item kerja melewati transisi ini pada ${moment}, jadi persetujuan ini sudah habis terpakai. Lain kali diperlukan persetujuan baru.`,
    },
    submissions: {
      show: (count) => `Tampilkan ${count} pengajuan sebelumnya`,
      loading: "Memuat pengajuan sebelumnya",
      title: (number) => `Pengajuan ${number}`,
      submittedBy: (person) => `Diajukan oleh ${person}`,
      earlier: "Tampilkan pengajuan yang lebih lama",
    },
    edit: {
      title: "Langkah",
      order:
        "Langkah dibuka satu per satu. Dalam satu langkah, para peninjau memutuskan tanpa urutan. Satu penolakan mengakhiri peninjauan.",
      people: "Orang",
      roles: "Peran",
      roleWithPeople: (role, people) => `${role} (sekarang ${people} orang)`,
      noLongerOffered: (name) => `${name} (sekarang tidak dapat meninjau)`,
      unknownPerson: "Seseorang yang tidak dapat meninjau lagi",
      deletedPerson: "Akun yang sudah dihapus",
      threshold: "Persetujuan yang diperlukan",
      thresholdHint:
        "Jumlah orang berbeda yang harus menyetujui sebelum langkah berikutnya dibuka.",
      add: "Tambah langkah",
      remove: "Hapus",
      removeNamed: (step) => `Hapus ${step}`,
      full: (most) => `Satu permintaan dapat memiliki paling banyak ${most} langkah.`,
      loading: "Memuat orang dan peran",
      nobodyOffered:
        "Tidak ada orang lain yang dapat melihat item kerja ini, jadi tidak ada yang dapat ditanya. Beri seseorang akses dahulu.",
      noReviewers: "Pilih setidaknya satu orang atau peran.",
      personUnavailable:
        "Ada orang terpilih yang tidak dapat meninjau item kerja ini. Yang meminta tidak dapat memutuskan, dan peninjau memerlukan akses ke item kerja ini.",
      roleUnavailable:
        "Tidak ada orang lain yang memegang salah satu peran ini di sini. Pilih yang lain.",
      thresholdInvalid: "Masukkan bilangan bulat dari 1 sampai 100.",
      thresholdOutOfReach:
        "Orang yang dapat memutuskan di langkah ini sekarang lebih sedikit dari ini. Turunkan angkanya, atau pilih lebih banyak peninjau.",
    },
    policy: {
      title: "Persetujuan yang disyaratkan",
      lost: "Ada orang atau peran terpilih yang sudah dihapus atau tidak lagi berada di ruang kerja. Keluarkan, lalu pilih yang lain. Sebelum itu disimpan, tidak ada persyaratan transisi ini yang dapat disimpan, dan permintaan baru mungkin tidak dapat dibuat.",
      fields: "Bidang yang memerlukan peninjauan ulang",
      fieldsDetail:
        "Jika salah satu dari ini berubah, peninjauan yang sedang berjalan dan persetujuan yang belum terpakai berakhir. Para peninjau diberi tahu. Komentar tidak mengakhiri apa pun.",
      noFields: "Belum ada yang dipilih, jadi persetujuan tetap berlaku apa pun yang berubah.",
      standardFields: "Bidang standar",
      customFields: "Bidang khusus",
      loadingCustomFields: "Memuat bidang khusus",
      deletedField: (key) => `${key} (sudah dihapus, keluarkan)`,
      ends: "Jika disimpan, setiap peninjauan yang sedang berjalan untuk transisi ini dan setiap persetujuan yang belum terpakai berakhir. Para peninjau diberi tahu, dan setiap item kerja memerlukan permintaan baru jika persetujuan masih disyaratkan.",
      personUnavailable:
        "Ada orang terpilih yang akunnya dihapus, dinonaktifkan, atau tidak lagi berada di ruang kerja. Pilih orang lain.",
      roleUnavailable: "Salah satu peran ini sudah dihapus. Pilih yang lain.",
      thresholdOutOfReach:
        "Tanpa peran, jumlah orang dalam satu langkah harus paling sedikit sama dengan jumlah persetujuan. Turunkan angkanya, atau pilih lebih banyak peninjau.",
    },
    create: {
      open: "Minta persetujuan",
      target: (from) => `Dari ${from} ke`,
      choose: "Pilih status",
      chooseTarget: "Pilih status tujuan item kerja ini.",
      targetGone: "Alur kerja tidak lagi menuju status ini. Pilih yang lain.",
      alreadyOpen:
        "Persetujuan untuk transisi ini sedang ditinjau. Tunggu hasilnya, atau tarik dahulu.",
      noTransitions: (status) =>
        `Alur kerja tidak menuju ke mana pun dari ${status}, jadi tidak ada yang perlu disetujui.`,
      loading: "Memuat alur kerja",
      asking: "Yang meminta tidak dapat memutuskan.",
      dictated:
        "Transisi ini mensyaratkan persetujuan dengan langkah-langkah ini. Yang meminta tidak dapat memilih langkah lain.",
      submit: "Kirim permintaan",
      submitting: "Mengirim permintaan",
      discard: "Buang permintaan",
      cancel: "Batal",
      statusChanged: (status) =>
        `Status item kerja sekarang ${status}, jadi belum ada yang dikirim. Pilih lagi status berikutnya. Langkah-langkah Anda masih ada di sini.`,
      forbidden:
        "Anda tidak lagi dapat meminta persetujuan untuk item kerja ini, jadi permintaan Anda tidak dikirim. Salin yang Anda perlukan, atau buang.",
      askSomebody:
        "Status berikutnya memerlukan persetujuan yang belum diminta siapa pun, dan Anda tidak boleh meminta persetujuan di sini. Mintalah kepada orang yang boleh.",
    },
    resubmit: {
      open: "Ajukan lagi",
      detail:
        "Ini memulai peninjauan baru dengan langkah-langkah ini. Pengajuan sebelumnya tetap dapat dibaca.",
      detailDictated:
        "Ini memulai peninjauan baru dengan langkah yang sekarang disyaratkan transisi ini. Pengajuan sebelumnya tetap dapat dibaca.",
      submit: "Ajukan lagi",
      impossible:
        "Saat ini permintaan ini tidak dapat diajukan lagi. Lihat keadaan terbarunya di atas. Langkah-langkah Anda tidak dikirim.",
    },
    withdraw: {
      submit: "Tarik",
      question:
        "Tarik permintaan ini? Peninjauan berakhir tanpa hasil. Anda dapat mengajukannya lagi.",
    },
    decide: {
      approve: "Setujui",
      reject: "Tolak",
      actionFor: (action, request) => `${action}: ${request}`,
      reason: "Mengapa Anda menolaknya?",
      reasonHint: "Semua orang yang dapat melihat item kerja ini dapat membacanya.",
      reasonMissing: "Sebutkan yang harus diubah, agar peminta dapat menindaklanjutinya.",
      reasonTooLong: (most) => `Gunakan paling banyak ${most} karakter.`,
      submitRejection: "Kirim penolakan",
      cancel: "Batal",
      discard: "Buang alasan",
      over: "Sekarang bukan giliran Anda lagi, jadi alasan Anda tidak dikirim.",
    },
    refusals: {
      changed:
        "Tidak ada yang dicatat, karena permintaan ini sudah berubah sementara itu. Sekarang Anda melihat keadaan terbarunya.",
      alreadyOpen:
        "Tidak ada yang dikirim, karena persetujuan untuk transisi ini sedang ditinjau. Sekarang Anda melihatnya di daftar.",
      stepNotOpen:
        "Tidak ada yang dicatat, karena langkah sebelumnya belum selesai. Anda dapat memutuskan setelah langkah ini dibuka.",
      alreadyDecided:
        "Anda sudah memutuskan di langkah ini. Setiap orang dihitung sekali, juga dengan beberapa peran.",
      statusChanged:
        "Tidak ada yang dicatat, karena status item kerja sekarang lain atau alur kerjanya berubah. Peninjauan berlanjut ketika item kerja kembali.",
      notReviewer: "Tidak ada yang dicatat, karena Anda bukan lagi peninjau langkah ini.",
      forbidden:
        "Tidak ada yang diubah, karena Anda tidak lagi boleh melakukan ini pada persetujuan di sini.",
      outOfReach:
        "Tidak ada yang dikirim, karena di salah satu langkah orang yang dapat memutuskan tentang item kerja ini sekarang terlalu sedikit. Yang meminta tidak dihitung. Seseorang harus mendapat akses, atau pengelola alur kerja harus memilih peninjau lain.",
      alreadyMet:
        "Tidak ada yang dikirim, karena item kerja ini sudah memiliki persetujuan itu. Hanya hal lain yang masih dapat menahannya dari status berikutnya.",
      policyChanged:
        "Tidak ada yang dikirim, karena langkah yang disyaratkan transisi ini berubah sementara itu. Lihat langkah terbarunya, lalu kirim lagi.",
    },
    inbox: {
      nothingToDecide: "Saat ini tidak ada yang perlu Anda putuskan di sini.",
    },
  },
});
