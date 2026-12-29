import type { TransitionCheck } from "~/utils/transitionChecks";
import type {
  ApprovalState,
  ChildrenPolicy,
  RequirementKind,
} from "~/utils/transitionRequirements";

const kinds = defineMessages<Record<RequirementKind, string>>({
  en: {
    field: "Standard field",
    custom_field: "Custom field",
    relationship: "Relationship",
    review_link: "Review link",
    children_finished: "Finished sub-items",
    approval: "Approval",
  },
  id: {
    field: "Bidang standar",
    custom_field: "Bidang khusus",
    relationship: "Hubungan",
    review_link: "Tautan tinjauan",
    children_finished: "Subitem yang selesai",
    approval: "Persetujuan",
  },
});

const policies = defineMessages<Record<ChildrenPolicy, string>>({
  en: { allow: "Allow", warn: "Warn", block: "Block" },
  id: { allow: "Izinkan", warn: "Peringatkan", block: "Tolak" },
});

const policyMeanings = defineMessages<Record<ChildrenPolicy, string>>({
  en: {
    allow: "The work item is completed without a question.",
    warn: "Whoever completes the work item has to confirm it first.",
    block: "The work item cannot be completed until every sub-item is finished.",
  },
  id: {
    allow: "Item kerja diselesaikan tanpa pertanyaan.",
    warn: "Orang yang menyelesaikan item kerja harus mengonfirmasinya terlebih dahulu.",
    block: "Item kerja tidak dapat diselesaikan sebelum setiap subitem selesai.",
  },
});

const outcomes = defineMessages<Record<TransitionCheck["outcome"], string>>({
  en: {
    allowed: "Allowed",
    confirmation_required: "Needs your confirmation",
    refused: "Refused",
  },
  id: {
    allowed: "Diizinkan",
    confirmation_required: "Memerlukan konfirmasi Anda",
    refused: "Ditolak",
  },
});

/** How far the approval is that a transition requires. */
const approvalStates = defineMessages<Record<ApprovalState, string>>({
  en: {
    missing:
      "No approval is there: nobody has asked for one since the last move, or the request was withdrawn.",
    pending: "The approval is still in review.",
    rejected: "The reviewers rejected it. Change what they asked for, then submit it again.",
    invalidated:
      "The review no longer counts, because the work item or the required approval changed.",
    met: "The approval is there.",
  },
  id: {
    missing:
      "Belum ada persetujuan: belum ada yang memintanya sejak perpindahan terakhir, atau permintaannya ditarik.",
    pending: "Persetujuannya masih ditinjau.",
    rejected: "Para peninjau menolaknya. Ubah yang mereka minta, lalu ajukan lagi.",
    invalidated:
      "Peninjauannya tidak dihitung lagi, karena item kerja atau persetujuan yang disyaratkan berubah.",
    met: "Persetujuannya sudah ada.",
  },
});

/** The links from there to the approvals of the work item. */
const approvalLeads = defineMessages<Record<ApprovalState, string>>({
  en: {
    missing: "Ask for the approval",
    pending: "Open the request",
    rejected: "Open the request to submit it again",
    invalidated: "See what changed and submit it again",
    met: "Open the approval",
  },
  id: {
    missing: "Minta persetujuannya",
    pending: "Buka permintaannya",
    rejected: "Buka permintaannya untuk mengajukan lagi",
    invalidated: "Lihat yang berubah dan ajukan lagi",
    met: "Buka persetujuannya",
  },
});

/** What unfinished sub-items cause under each policy. */
const unfinishedEffects = defineMessages<Record<ChildrenPolicy, string>>({
  en: {
    allow: "This workflow allows completing a work item with unfinished sub-items.",
    warn: "This workflow asks for a confirmation before a work item with unfinished sub-items is completed.",
    block: "This workflow does not let a work item with unfinished sub-items be completed.",
  },
  id: {
    allow: "Alur kerja ini mengizinkan item kerja diselesaikan dengan subitem yang belum selesai.",
    warn: "Alur kerja ini meminta konfirmasi sebelum item kerja dengan subitem yang belum selesai diselesaikan.",
    block:
      "Alur kerja ini tidak membolehkan item kerja dengan subitem yang belum selesai diselesaikan.",
  },
});

/**
 * What transitions require, how a workflow treats unfinished sub-items, and how a decision about a
 * transition reads. Temporary and real work items share these texts.
 */
export const transitionRequirementMessages = defineMessages({
  en: {
    title: "What a work item needs",
    detail: "The transition is refused while one of these is missing.",
    none: "This transition has no requirements.",
    count: (count: number) => (count === 1 ? "1 requirement" : `${count} requirements`),
    /** For a kind of relationship that is not loaded. */
    unnamedRelationship: "Name not available",
    kinds: kinds.en,
    /** Each says what has to be there. */
    needs: {
      field: (field: string) => `A value in ${field}`,
      customField: (field: string) => `A value in the custom field ${field}`,
      relationship: (relationship: string) => `A relationship of the kind “${relationship}”`,
      unnamedRelationship: "A relationship of a certain kind",
      reviewLink: "A review link that starts with http:// or https://",
      childrenFinished: "Every sub-item is completed or cancelled",
      approval: "A valid approval by the reviewers of this transition",
      hidden: "A field you may not view",
    },
    edit: {
      add: "Add a requirement",
      kind: "Kind",
      field: "Field",
      relationship: "Relationship",
      choose: "Choose one",
      customField: "Custom field",
      loadingCustomFields: "Loading the custom fields",
      noCustomFields: "The workspace has no custom fields yet.",
      loadingRelationships: "Loading the kinds of relationships",
      noRelationships: "The workspace has no kinds of relationships.",
      incomplete: "Choose one first.",
      exists: "This transition requires this already.",
      allUsed: "This transition requires every one of these already.",
      reviewLinkHint: "Only the form of the address counts. Nobody opens it.",
      childrenHint: "This always counts, whatever the workflow does about unfinished sub-items.",
      approvalHint:
        "Reviewers have to approve before a work item takes this transition. Add it, then choose the steps and the fields below. It replaces no permission and no other requirement.",
      submit: "Add requirement",
      added: (requirement: string) => `Added, not saved yet: ${requirement}.`,
      remove: "Remove",
      removed: (requirement: string) => `Removed, not saved yet: ${requirement}.`,
      full: (most: number) => `A transition can have at most ${most} requirements.`,
      save: "Save requirements",
      saving: "Saving requirements",
      saved: "The requirements are saved.",
      unsaved: "The requirements have unsaved changes.",
      discard: "Discard changes",
      invalid:
        "Nothing was saved, because the workspace does not accept one of the requirements. A custom field or a kind of relationship may have been deleted in the meantime. Take it out, then save again.",
    },
    policy: {
      title: "Unfinished sub-items",
      detail:
        "What happens when somebody completes a work item while some of its sub-items are neither completed nor cancelled.",
      name: "When sub-items are unfinished",
      options: policies.en,
      meanings: policyMeanings.en,
      mandatory:
        "A transition that requires finished sub-items is refused in any case, whatever you choose here.",
      storedNow: (policy: string) => `Stored now: ${policy}`,
      submit: "Save choice",
      submitting: "Saving choice",
      saved: "The choice is saved.",
    },
    outcome: {
      titles: outcomes.en,
      confirmed: "You confirmed the unfinished sub-items.",
      noTransition: "The workflow has no transition from the first status to the second.",
      notGranted:
        "None of your roles lets you make this transition with this work item. Somebody who manages the roles can give it to you.",
      requirements: "Requirements",
      met: "Met",
      unmet: "Missing",
      hiddenUnmet: "Ask somebody who may view this field to check it.",
      approvalStates: approvalStates.en,
      approvalLeads: approvalLeads.en,
      approvalLeadFor: (lead: string, item: string) => `${lead}: ${item}`,
      unfinished: "Unfinished sub-items",
      unfinishedEffects: unfinishedEffects.en,
      mandatory:
        "This transition requires finished sub-items, so a confirmation does not help and the choice of the workflow makes no difference.",
    },
  },
  id: {
    title: "Yang diperlukan item kerja",
    detail: "Transisi ditolak selama salah satu dari ini belum ada.",
    none: "Transisi ini tidak memiliki persyaratan.",
    count: (count: number) => `${count} persyaratan`,
    unnamedRelationship: "Nama tidak tersedia",
    kinds: kinds.id,
    needs: {
      field: (field: string) => `Nilai di ${field}`,
      customField: (field: string) => `Nilai di bidang khusus ${field}`,
      relationship: (relationship: string) => `Hubungan berjenis “${relationship}”`,
      unnamedRelationship: "Hubungan berjenis tertentu",
      reviewLink: "Tautan tinjauan yang diawali http:// atau https://",
      childrenFinished: "Setiap subitem selesai atau dibatalkan",
      approval: "Persetujuan yang berlaku dari para peninjau transisi ini",
      hidden: "Bidang yang tidak boleh Anda lihat",
    },
    edit: {
      add: "Tambah persyaratan baru",
      kind: "Jenis",
      field: "Bidang",
      relationship: "Hubungan",
      choose: "Pilih satu",
      customField: "Bidang khusus",
      loadingCustomFields: "Memuat bidang khusus",
      noCustomFields: "Ruang kerja ini belum memiliki bidang khusus.",
      loadingRelationships: "Memuat jenis hubungan",
      noRelationships: "Ruang kerja ini tidak memiliki jenis hubungan.",
      incomplete: "Pilih satu terlebih dahulu.",
      exists: "Transisi ini sudah mensyaratkannya.",
      allUsed: "Transisi ini sudah mensyaratkan semuanya.",
      reviewLinkHint: "Hanya bentuk alamatnya yang diperiksa. Tidak ada yang membukanya.",
      childrenHint:
        "Ini selalu berlaku, apa pun yang dilakukan alur kerja terhadap subitem yang belum selesai.",
      approvalHint:
        "Para peninjau harus menyetujui sebelum item kerja melewati transisi ini. Tambahkan, lalu pilih langkah dan bidangnya di bawah. Ini tidak menggantikan izin atau persyaratan lain.",
      submit: "Tambah persyaratan",
      added: (requirement: string) => `Ditambahkan, belum disimpan: ${requirement}.`,
      remove: "Hapus",
      removed: (requirement: string) => `Dihapus, belum disimpan: ${requirement}.`,
      full: (most: number) => `Transisi dapat memiliki paling banyak ${most} persyaratan.`,
      save: "Simpan persyaratan",
      saving: "Menyimpan persyaratan",
      saved: "Persyaratan sudah disimpan.",
      unsaved: "Ada perubahan persyaratan yang belum disimpan.",
      discard: "Buang perubahan",
      invalid:
        "Tidak ada yang disimpan, karena ruang kerja tidak menerima salah satu persyaratan. Mungkin sebuah bidang khusus atau jenis hubungan sudah dihapus sementara itu. Keluarkan, lalu simpan lagi.",
    },
    policy: {
      title: "Subitem yang belum selesai",
      detail:
        "Yang terjadi ketika seseorang menyelesaikan item kerja sementara sebagian subitemnya belum selesai dan tidak dibatalkan.",
      name: "Ketika ada subitem yang belum selesai",
      options: policies.id,
      meanings: policyMeanings.id,
      mandatory:
        "Transisi yang mensyaratkan subitem selesai tetap ditolak, apa pun yang Anda pilih di sini.",
      storedNow: (policy: string) => `Tersimpan sekarang: ${policy}`,
      submit: "Simpan pilihan",
      submitting: "Menyimpan pilihan",
      saved: "Pilihan sudah disimpan.",
    },
    outcome: {
      titles: outcomes.id,
      confirmed: "Anda sudah mengonfirmasi subitem yang belum selesai.",
      noTransition: "Alur kerja tidak memiliki transisi dari status pertama ke status kedua.",
      notGranted:
        "Tidak ada peran Anda yang mengizinkan transisi ini untuk item kerja ini. Orang yang mengelola peran dapat memberikannya kepada Anda.",
      requirements: "Persyaratan",
      met: "Terpenuhi",
      unmet: "Belum ada",
      hiddenUnmet: "Minta orang yang boleh melihat bidang ini untuk memeriksanya.",
      approvalStates: approvalStates.id,
      approvalLeads: approvalLeads.id,
      approvalLeadFor: (lead: string, item: string) => `${lead}: ${item}`,
      unfinished: "Subitem yang belum selesai",
      unfinishedEffects: unfinishedEffects.id,
      mandatory:
        "Transisi ini mensyaratkan subitem selesai, jadi konfirmasi tidak membantu dan pilihan alur kerja tidak berpengaruh.",
    },
  },
});
