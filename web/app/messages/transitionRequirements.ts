import type { TransitionCheck } from "~/utils/transitionChecks";
import type {
  ChildrenPolicy,
  RelationshipKind,
  RequirementKind,
  StandardField,
} from "~/utils/transitionRequirements";

const fields = defineMessages<Record<StandardField, string>>({
  en: {
    description: "Description",
    type: "Type",
    priority: "Priority",
    labels: "Labels",
    assignees: "Assignees",
    primary_assignee: "Primary assignee",
    start_date: "Start date",
    due_date: "Due date",
  },
  id: {
    description: "Deskripsi",
    type: "Tipe",
    priority: "Prioritas",
    labels: "Label",
    assignees: "Penerima tugas",
    primary_assignee: "Penerima tugas utama",
    start_date: "Tanggal mulai",
    due_date: "Tenggat",
  },
});

const relationships = defineMessages<Record<RelationshipKind, string>>({
  en: {
    blocks: "Blocks",
    blocked_by: "Blocked by",
    relates_to: "Relates to",
    duplicates: "Duplicates",
    duplicated_by: "Duplicated by",
    depends_on: "Depends on",
    required_by: "Required by",
  },
  id: {
    blocks: "Memblokir",
    blocked_by: "Diblokir oleh",
    relates_to: "Berkaitan dengan",
    duplicates: "Menduplikasi",
    duplicated_by: "Diduplikasi oleh",
    depends_on: "Bergantung pada",
    required_by: "Diperlukan oleh",
  },
});

const kinds = defineMessages<Record<RequirementKind, string>>({
  en: {
    field: "Standard field",
    custom_field: "Custom field",
    relationship: "Relationship",
    review_link: "Review link",
    children_finished: "Finished sub-items",
  },
  id: {
    field: "Bidang standar",
    custom_field: "Bidang khusus",
    relationship: "Hubungan",
    review_link: "Tautan tinjauan",
    children_finished: "Subitem yang selesai",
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
    fields: fields.en,
    relationships: relationships.en,
    kinds: kinds.en,
    /** Each says what has to be there. */
    needs: {
      field: (field: string) => `A value in ${field}`,
      customField: (field: string) => `A value in the custom field ${field}`,
      relationship: (relationship: string) => `A relationship of the kind “${relationship}”`,
      reviewLink: "A review link that starts with http:// or https://",
      childrenFinished: "Every sub-item is completed or cancelled",
      hidden: "A field you may not view",
    },
    edit: {
      add: "Add a requirement",
      kind: "Kind",
      field: "Field",
      relationship: "Relationship",
      choose: "Choose one",
      key: "Field key",
      keyHint:
        "The key that permissions for this field use. Up to 64 letters, digits, dashes and underscores.",
      keyInvalid: "Use up to 64 letters, digits, dashes and underscores.",
      name: "Field name",
      nameInvalid: "Enter a name of up to 100 characters.",
      incomplete: "Choose one first.",
      exists: "This transition requires this already.",
      allUsed: "This transition requires every one of these already.",
      reviewLinkHint: "Only the form of the address counts. Nobody opens it.",
      childrenHint: "This always counts, whatever the workflow does about unfinished sub-items.",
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
        "Nothing was saved, because the workspace does not accept one of the requirements. Check the keys and names of the custom fields.",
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
    fields: fields.id,
    relationships: relationships.id,
    kinds: kinds.id,
    needs: {
      field: (field: string) => `Nilai di ${field}`,
      customField: (field: string) => `Nilai di bidang khusus ${field}`,
      relationship: (relationship: string) => `Hubungan berjenis “${relationship}”`,
      reviewLink: "Tautan tinjauan yang diawali http:// atau https://",
      childrenFinished: "Setiap subitem selesai atau dibatalkan",
      hidden: "Bidang yang tidak boleh Anda lihat",
    },
    edit: {
      add: "Tambah persyaratan baru",
      kind: "Jenis",
      field: "Bidang",
      relationship: "Hubungan",
      choose: "Pilih satu",
      key: "Kunci bidang",
      keyHint:
        "Kunci yang dipakai izin untuk bidang ini. Paling banyak 64 huruf, angka, tanda hubung, dan garis bawah.",
      keyInvalid: "Gunakan paling banyak 64 huruf, angka, tanda hubung, dan garis bawah.",
      name: "Nama bidang",
      nameInvalid: "Masukkan nama sepanjang paling banyak 100 karakter.",
      incomplete: "Pilih satu terlebih dahulu.",
      exists: "Transisi ini sudah mensyaratkannya.",
      allUsed: "Transisi ini sudah mensyaratkan semuanya.",
      reviewLinkHint: "Hanya bentuk alamatnya yang diperiksa. Tidak ada yang membukanya.",
      childrenHint:
        "Ini selalu berlaku, apa pun yang dilakukan alur kerja terhadap subitem yang belum selesai.",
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
        "Tidak ada yang disimpan, karena ruang kerja tidak menerima salah satu persyaratan. Periksa kunci dan nama bidang khusus.",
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
      unfinished: "Subitem yang belum selesai",
      unfinishedEffects: unfinishedEffects.id,
      mandatory:
        "Transisi ini mensyaratkan subitem selesai, jadi konfirmasi tidak membantu dan pilihan alur kerja tidak berpengaruh.",
    },
  },
});
