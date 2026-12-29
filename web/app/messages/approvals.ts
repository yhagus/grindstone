import type { ApprovalOutcome, ApprovalStep, ApprovalSubmission } from "~/utils/approvals";

interface ApprovalMessages {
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
    reason: string;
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
    submit: string;
    submitting: string;
    discard: string;
    cancel: string;
    statusChanged: (status: string) => string;
    forbidden: string;
  };
  resubmit: {
    open: string;
    detail: string;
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
      reason: "Reason",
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
      submit: "Send request",
      submitting: "Sending request",
      discard: "Discard request",
      cancel: "Cancel",
      statusChanged: (status) =>
        `The status of the work item is now ${status}, so nothing was sent. Choose the next status again. Your steps are still here.`,
      forbidden:
        "You can no longer request approvals of this work item, so your request was not sent. Copy what you need, or discard it.",
    },
    resubmit: {
      open: "Submit again",
      detail: "This starts a new review with these steps. The former submission stays readable.",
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
      reason: "Alasan",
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
      threshold: "Persetujuan yang diperlukan",
      thresholdHint:
        "Sebanyak ini orang yang berbeda harus menyetujui sebelum langkah berikutnya dibuka.",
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
    create: {
      open: "Minta persetujuan",
      target: (from) => `Dari ${from} ke`,
      choose: "Pilih status",
      chooseTarget: "Pilih status tujuan item kerja ini.",
      targetGone: "Alur kerja tidak lagi menuju status ini. Pilih yang lain.",
      alreadyOpen:
        "Persetujuan untuk perpindahan ini sedang ditinjau. Tunggu hasilnya, atau tarik dahulu.",
      noTransitions: (status) =>
        `Alur kerja tidak menuju ke mana pun dari ${status}, jadi tidak ada yang perlu disetujui.`,
      loading: "Memuat alur kerja",
      asking: "Yang meminta tidak dapat memutuskan.",
      submit: "Kirim permintaan",
      submitting: "Mengirim permintaan",
      discard: "Buang permintaan",
      cancel: "Batal",
      statusChanged: (status) =>
        `Status item kerja sekarang ${status}, jadi belum ada yang dikirim. Pilih lagi status berikutnya. Langkah-langkah Anda masih ada di sini.`,
      forbidden:
        "Anda tidak lagi dapat meminta persetujuan untuk item kerja ini, jadi permintaan Anda tidak dikirim. Salin yang Anda perlukan, atau buang.",
    },
    resubmit: {
      open: "Ajukan lagi",
      detail:
        "Ini memulai peninjauan baru dengan langkah-langkah ini. Pengajuan sebelumnya tetap dapat dibaca.",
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
        "Tidak ada yang dikirim, karena persetujuan untuk perpindahan ini sedang ditinjau. Sekarang Anda melihatnya di daftar.",
      stepNotOpen:
        "Tidak ada yang dicatat, karena langkah sebelumnya belum selesai. Anda dapat memutuskan setelah langkah ini dibuka.",
      alreadyDecided:
        "Anda sudah memutuskan di langkah ini. Setiap orang dihitung sekali, juga dengan beberapa peran.",
      statusChanged:
        "Tidak ada yang dicatat, karena status item kerja sekarang lain atau alur kerjanya berubah. Peninjauan berlanjut ketika item kerja kembali.",
      notReviewer: "Tidak ada yang dicatat, karena Anda bukan lagi peninjau langkah ini.",
      forbidden:
        "Tidak ada yang diubah, karena Anda tidak lagi boleh melakukan ini pada persetujuan di sini.",
    },
    inbox: {
      nothingToDecide: "Saat ini tidak ada yang perlu Anda putuskan di sini.",
    },
  },
});
