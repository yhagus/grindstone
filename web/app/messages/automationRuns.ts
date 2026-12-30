import type { AutomationRunReason, AutomationRunState } from "~/utils/automationRuns";
import type { AutomationRunAction, AutomationRunAttempt } from "~/utils/automations";

interface OutcomeText {
  label: string;
  detail: string;
}

interface AutomationRunMessages {
  history: {
    title: string;
    ofRule: string;
    ofDeletedRule: string;
    ofItem: string;
    loading: string;
    noneOfRule: string;
    noneOfItem: string;
    earlier: string;
    startedBy: (person: string) => string;
  };
  hiddenRule: string;
  /** The same within a sentence. */
  hiddenRuleInSentence: string;
  hiddenRuleDetail: string;
  /** Who did something, when the rule that did it is hidden. */
  hiddenActor: string;
  incoming: string;
  deletedPerson: string;
  states: Record<AutomationRunState, OutcomeText>;
  unknownState: OutcomeText;
  /** Each `label` follows the one of the state, as in "Skipped: rule disabled". */
  reasons: Record<AutomationRunReason, OutcomeText>;
  unknownReason: OutcomeText;
  run: {
    title: (rule: string) => string;
    detail: (time: string) => string;
    loading: string;
    missing: string;
    missingDetail: string;
    forbidden: string;
    forbiddenDetail: string;
    toWorkItems: string;
    item: string;
    event: string;
    eventHidden: string;
    happenedAt: string;
    initiator: string;
    initiatorHint: string;
    identity: string;
    identityHint: string;
    identityId: string;
    finishedAt: string;
    notFinished: string;
  };
  chain: {
    title: string;
    detail: string;
    byPerson: (person: string) => string;
    changed: (person: string) => string;
    ran: (rule: string) => string;
    hidden: string;
    thisRun: (rule: string) => string;
    repeated: string;
  };
  actions: {
    title: string;
    unnamed: (position: number) => string;
    states: Record<NonNullable<AutomationRunAction["state"]>, string>;
    hidden: string;
    hiddenDetail: string;
    inAttempt: (attempt: number, time: string) => string;
    refusal: string;
    refusals: Record<string, string>;
  };
  attempts: {
    title: string;
    detail: string;
    numbered: (attempt: number) => string;
    outcomes: Record<AutomationRunAttempt["outcome"], OutcomeText>;
    unknownOutcome: OutcomeText;
    stoppedAt: (position: number) => string;
    started: (time: string) => string;
    lasted: (start: string, end: string) => string;
    noneYet: string;
    none: string;
    hidden: string;
  };
  definition: {
    title: string;
    detail: string;
    deleted: string;
    openRule: string;
    openDeleted: string;
    place: (place: string) => string;
  };
  source: {
    startedBy: (person: string) => string;
    open: string;
    /** Tells the link from others, after `open`. */
    ofRule: (rule: string) => string;
  };
}

/** What automation rules did: the histories, one run in full, and the marks of what a rule made. */
export const automationRunMessages = defineMessages<AutomationRunMessages>({
  en: {
    history: {
      title: "Automation runs",
      ofRule:
        "Each time that an event started this rule, with what came of it. The newest is first.",
      ofDeletedRule: "The rule is deleted, but what it did stays here. The newest run is first.",
      ofItem: "What automation rules did about this work item, and why others did nothing.",
      loading: "Loading the automation runs",
      noneOfRule: "No event has started this rule yet.",
      noneOfItem: "No event of this work item has started an automation rule yet.",
      earlier: "Show earlier runs",
      startedBy: (person) => `Started by ${person}`,
    },
    hiddenRule: "A rule that you may not see",
    hiddenRuleInSentence: "a rule that you may not see",
    hiddenRuleDetail:
      "The rule comes from a place where you may not see automation rules, or from one that is gone. So its name, what it does and the outcome are left out.",
    hiddenActor: "An automation",
    incoming: "Incoming webhook",
    deletedPerson: "a deleted user",
    states: {
      pending: {
        label: "In progress",
        detail:
          "The actions are being carried out, or wait for their turn. This page updates by itself.",
      },
      done: { label: "Done", detail: "Every action was carried out." },
      failed: { label: "Failed", detail: "At least one action could not be carried out." },
      skipped: { label: "Skipped", detail: "The rule did not carry out all of its actions." },
      withheld: {
        label: "Not shown",
        detail:
          "The outcome would tell you something about a field that you may not view on this work item.",
      },
    },
    unknownState: {
      label: "Another outcome",
      detail: "This version of the page does not know the outcome. Load the page again.",
    },
    reasons: {
      rule_disabled: {
        label: "rule disabled",
        detail: "The rule was disabled, at the event or before its next action.",
      },
      excluded: {
        label: "place excluded",
        detail: "The rule leaves out the place of this work item.",
      },
      conditions_not_met: {
        label: "conditions not met",
        detail:
          "The work item did not fit the conditions of the rule, or no longer did before the next action.",
      },
      loop: {
        label: "loop stopped",
        detail:
          "This rule had already run in the same chain of events, so it did not run once more. Otherwise, the rules could start each other without end.",
      },
      chain_limit: {
        label: "chain too long",
        detail:
          "One change had already started too many rules, one after the other, so this one was stopped.",
      },
      rule_deleted: {
        label: "rule deleted",
        detail: "Somebody deleted the rule before its next action.",
      },
      rule_changed: {
        label: "rule changed",
        detail:
          "Somebody changed what the rule does after the event, so the rest of the former version was not carried out.",
      },
      rule_broken: {
        label: "rule needs a repair",
        detail: "Something that the rule names was gone, so it could not go on.",
      },
      missing_grant: {
        label: "permission missing",
        detail: "The rule lacked a permission that it needs for what it does.",
      },
      out_of_place: {
        label: "work item moved away",
        detail: "The work item had left the place where the rule applies.",
      },
      work_item_unavailable: {
        label: "work item archived or in the Trash",
        detail: "The work item or its project was archived or in the Trash.",
      },
      attempts_exhausted: {
        label: "gave up",
        detail:
          "An error lasted through every attempt. What was done before that stays, and the rest was not carried out.",
      },
    },
    unknownReason: {
      label: "another reason",
      detail: "This version of the page does not know the reason. Load the page again.",
    },
    run: {
      title: (rule) => `Run of ${rule}`,
      detail: (time) => `Started by an event on ${time}`,
      loading: "Loading the automation run",
      missing: "This automation run is not available",
      missingDetail:
        "It is gone with its work item, or you may not view everything that it is about.",
      forbidden: "You may not see this automation run",
      forbiddenDetail:
        "You need the permission to see automation rules where the work item is. Its history and comments still say which rule acted there and who started it.",
      toWorkItems: "Go to the work items",
      item: "Work item",
      event: "Event",
      eventHidden: "Not shown, because it names something that you may not view.",
      happenedAt: "Time of the event",
      initiator: "Started by",
      initiatorHint:
        "Made the change that began it. The rule does not use the permissions of this person.",
      identity: "Carried out by",
      identityHint:
        "The rule acts under an automation identity of its own, with its own permissions.",
      identityId: "Automation identity",
      finishedAt: "Finished",
      notFinished: "Not yet",
    },
    chain: {
      title: "What caused it",
      detail: "One rule can start another. The first cause is at the top.",
      byPerson: (person) => `No other rule led to this run. The change came from ${person}.`,
      changed: (person) => `The change by ${person}`,
      ran: (rule) => `Run of ${rule}`,
      hidden: "A run that you may not see",
      thisRun: (rule) => `This run of ${rule}`,
      repeated: "The same rule ran here already, so this run was stopped.",
    },
    actions: {
      title: "What became of the actions",
      unnamed: (position) => `Action ${position}`,
      states: {
        pending: "Not carried out yet",
        done: "Done",
        failed: "Failed",
        skipped: "Skipped",
      },
      hidden: "Not shown",
      hiddenDetail:
        "The result would tell you something about a field that you may not view on this work item.",
      inAttempt: (attempt, time) => `In attempt ${attempt}, ${time}`,
      refusal: "The work item could not take this change as it was then.",
      refusals: {
        VALIDATION_FAILED:
          "The work item did not take the value, such as a due date before its start date, or a person who cannot be assigned there.",
        AUTH_FORBIDDEN: "The rule was not permitted to do this on the work item.",
        NOT_FOUND: "Something that the action needs was gone.",
        PROJECT_ARCHIVED: "The project was archived.",
        WORK_ITEM_ARCHIVED: "The work item was archived.",
        attempts_exhausted: "An error lasted through every attempt.",
      },
    },
    attempts: {
      title: "Attempts",
      detail:
        "After an error, the next attempt goes on with the first action that has no result yet. Nothing is done twice, and earlier results stay.",
      numbered: (attempt) => `Attempt ${attempt}`,
      outcomes: {
        running: { label: "Running", detail: "It is at work now." },
        finished: { label: "Finished", detail: "It brought the run to its end." },
        error: { label: "Error", detail: "An error on the server ended it." },
        interrupted: {
          label: "Interrupted",
          detail: "The server was stopped in the regular way, such as for an update.",
        },
        lost: { label: "Broke off", detail: "The server ended without any notice." },
      },
      unknownOutcome: {
        label: "Another outcome",
        detail: "This version of the page does not know the outcome.",
      },
      stoppedAt: (position) => `It did not get past action ${position}.`,
      started: (time) => `Began ${time}`,
      lasted: (start, end) => `Began ${start}, ended ${end}`,
      noneYet: "None yet. The run waits for its turn.",
      none: "None, because it was clear at the event already that the rule would not act.",
      hidden: "Not shown, because the outcome is not shown either.",
    },
    definition: {
      title: "The rule as it was",
      detail: "This is what the rule did at the time of the event. It can be different now.",
      deleted: "The rule is deleted by now.",
      openRule: "Open the rule as it is now",
      openDeleted: "Show the other runs of the rule",
      place: (place) => `It belongs to ${place}.`,
    },
    source: {
      startedBy: (person) => `By an automation rule, started by ${person}`,
      open: "Open the run",
      ofRule: (rule) => `of ${rule}`,
    },
  },
  id: {
    history: {
      title: "Eksekusi otomatisasi",
      ofRule:
        "Setiap kali suatu kejadian memulai aturan ini, beserta hasilnya. Yang terbaru ada di atas.",
      ofDeletedRule:
        "Aturan ini sudah dihapus, tetapi catatan eksekusinya tetap ada di sini. Yang terbaru ada di atas.",
      ofItem:
        "Yang dilakukan aturan otomatisasi pada item kerja ini, dan mengapa aturan lain tidak melakukan apa pun.",
      loading: "Memuat eksekusi otomatisasi",
      noneOfRule: "Belum ada kejadian yang memulai aturan ini.",
      noneOfItem: "Belum ada kejadian pada item kerja ini yang memulai aturan otomatisasi.",
      earlier: "Tampilkan eksekusi sebelumnya",
      startedBy: (person) => `Dimulai oleh ${person}`,
    },
    hiddenRule: "Aturan yang tidak dapat Anda lihat",
    hiddenRuleInSentence: "aturan yang tidak dapat Anda lihat",
    hiddenRuleDetail:
      "Aturan ini berasal dari tempat yang aturan otomatisasinya tidak dapat Anda lihat, atau dari tempat yang sudah tidak ada. Karena itu nama, tindakan, dan hasilnya tidak ditampilkan.",
    hiddenActor: "Sebuah otomatisasi",
    incoming: "Webhook masuk",
    deletedPerson: "pengguna yang sudah dihapus",
    states: {
      pending: {
        label: "Sedang berjalan",
        detail:
          "Tindakannya sedang dilakukan atau menunggu giliran. Halaman ini diperbarui dengan sendirinya.",
      },
      done: { label: "Selesai", detail: "Semua tindakan sudah dilakukan." },
      failed: { label: "Gagal", detail: "Paling sedikit satu tindakan tidak dapat dilakukan." },
      skipped: { label: "Dilewati", detail: "Aturan tidak melakukan semua tindakannya." },
      withheld: {
        label: "Tidak ditampilkan",
        detail:
          "Hasilnya akan memberi tahu Anda tentang bidang yang tidak dapat Anda lihat pada item kerja ini.",
      },
    },
    unknownState: {
      label: "Hasil lain",
      detail: "Versi halaman ini belum mengenal hasilnya. Muat ulang halaman.",
    },
    reasons: {
      rule_disabled: {
        label: "aturan nonaktif",
        detail: "Aturan ini nonaktif saat kejadian atau sebelum tindakan berikutnya.",
      },
      excluded: {
        label: "tempat dikecualikan",
        detail: "Aturan ini mengecualikan tempat item kerja ini.",
      },
      conditions_not_met: {
        label: "syarat tidak terpenuhi",
        detail:
          "Item kerja tidak memenuhi syarat aturan, atau tidak lagi memenuhinya sebelum tindakan berikutnya.",
      },
      loop: {
        label: "perulangan dihentikan",
        detail:
          "Aturan ini sudah berjalan dalam rangkaian kejadian yang sama, jadi tidak berjalan sekali lagi. Jika tidak, aturan-aturan dapat saling memulai tanpa akhir.",
      },
      chain_limit: {
        label: "rangkaian terlalu panjang",
        detail:
          "Satu perubahan sudah memulai terlalu banyak aturan secara berturut-turut, jadi aturan ini dihentikan.",
      },
      rule_deleted: {
        label: "aturan dihapus",
        detail: "Seseorang menghapus aturan ini sebelum tindakan berikutnya.",
      },
      rule_changed: {
        label: "aturan diubah",
        detail:
          "Seseorang mengubah tindakan aturan setelah kejadian, jadi sisa dari versi sebelumnya tidak dilakukan.",
      },
      rule_broken: {
        label: "aturan perlu diperbaiki",
        detail:
          "Sesuatu yang disebut aturan ini sudah tidak ada, jadi aturan tidak dapat berlanjut.",
      },
      missing_grant: {
        label: "izin kurang",
        detail: "Aturan ini tidak memiliki izin yang diperlukan untuk tindakannya.",
      },
      out_of_place: {
        label: "item kerja dipindahkan",
        detail: "Item kerja sudah meninggalkan tempat aturan ini berlaku.",
      },
      work_item_unavailable: {
        label: "item kerja diarsipkan atau di Sampah",
        detail: "Item kerja atau proyeknya diarsipkan atau berada di Sampah.",
      },
      attempts_exhausted: {
        label: "batas percobaan habis",
        detail:
          "Suatu kesalahan bertahan di semua percobaan. Yang sudah dilakukan sebelumnya tetap ada, dan sisanya tidak dilakukan.",
      },
    },
    unknownReason: {
      label: "alasan lain",
      detail: "Versi halaman ini belum mengenal alasannya. Muat ulang halaman.",
    },
    run: {
      title: (rule) => `Eksekusi ${rule}`,
      detail: (time) => `Dimulai oleh kejadian pada ${time}`,
      loading: "Memuat eksekusi otomatisasi",
      missing: "Eksekusi otomatisasi ini tidak tersedia",
      missingDetail:
        "Eksekusi ini sudah hilang bersama item kerjanya, atau Anda tidak dapat melihat semua yang terkait dengannya.",
      forbidden: "Anda tidak dapat melihat eksekusi otomatisasi ini",
      forbiddenDetail:
        "Anda memerlukan izin untuk melihat aturan otomatisasi di tempat item kerjanya. Riwayat dan komentar item itu tetap menyebutkan aturan mana yang bertindak dan siapa yang memulainya.",
      toWorkItems: "Buka item kerja",
      item: "Item kerja",
      event: "Kejadian",
      eventHidden: "Tidak ditampilkan, karena menyebut sesuatu yang tidak dapat Anda lihat.",
      happenedAt: "Waktu kejadian",
      initiator: "Dimulai oleh",
      initiatorHint: "Membuat perubahan yang mengawalinya. Aturan tidak memakai izin orang ini.",
      identity: "Dilakukan oleh",
      identityHint: "Aturan bertindak dengan identitas otomatisasi dan izinnya sendiri.",
      identityId: "Identitas otomatisasi",
      finishedAt: "Berakhir",
      notFinished: "Belum",
    },
    chain: {
      title: "Penyebabnya",
      detail: "Satu aturan dapat memulai aturan lain. Penyebab pertama ada di atas.",
      byPerson: (person) =>
        `Tidak ada aturan lain yang menyebabkan eksekusi ini. Perubahannya dibuat oleh ${person}.`,
      changed: (person) => `Perubahan oleh ${person}`,
      ran: (rule) => `Eksekusi ${rule}`,
      hidden: "Eksekusi yang tidak dapat Anda lihat",
      thisRun: (rule) => `Eksekusi ${rule} yang ini`,
      repeated: "Aturan yang sama sudah berjalan di sini, jadi eksekusi ini dihentikan.",
    },
    actions: {
      title: "Hasil setiap tindakan",
      unnamed: (position) => `Tindakan ${position}`,
      states: {
        pending: "Belum dilakukan",
        done: "Selesai",
        failed: "Gagal",
        skipped: "Dilewati",
      },
      hidden: "Tidak ditampilkan",
      hiddenDetail:
        "Hasilnya akan memberi tahu Anda tentang bidang yang tidak dapat Anda lihat pada item kerja ini.",
      inAttempt: (attempt, time) => `Pada percobaan ${attempt}, ${time}`,
      refusal: "Item kerja tidak dapat menerima perubahan ini dalam keadaannya saat itu.",
      refusals: {
        VALIDATION_FAILED:
          "Item kerja tidak menerima nilainya, misalnya tenggat sebelum tanggal mulai, atau orang yang tidak dapat ditugaskan di sana.",
        AUTH_FORBIDDEN: "Aturan tidak diizinkan melakukan ini pada item kerja.",
        NOT_FOUND: "Sesuatu yang diperlukan tindakan ini sudah tidak ada.",
        PROJECT_ARCHIVED: "Proyeknya diarsipkan.",
        WORK_ITEM_ARCHIVED: "Item kerjanya diarsipkan.",
        attempts_exhausted: "Suatu kesalahan bertahan di semua percobaan.",
      },
    },
    attempts: {
      title: "Percobaan",
      detail:
        "Setelah kesalahan, percobaan berikutnya melanjutkan dari tindakan pertama yang belum punya hasil. Tidak ada yang dilakukan dua kali, dan hasil sebelumnya tetap ada.",
      numbered: (attempt) => `Percobaan ${attempt}`,
      outcomes: {
        running: { label: "Berjalan", detail: "Sedang bekerja sekarang." },
        finished: { label: "Tuntas", detail: "Percobaan ini mengakhiri eksekusinya." },
        error: { label: "Kesalahan", detail: "Kesalahan pada server mengakhirinya." },
        interrupted: {
          label: "Terhenti",
          detail: "Server dihentikan secara wajar, misalnya untuk pembaruan.",
        },
        lost: { label: "Terputus", detail: "Server berakhir tanpa pemberitahuan." },
      },
      unknownOutcome: {
        label: "Hasil lain",
        detail: "Versi halaman ini belum mengenal hasilnya.",
      },
      stoppedAt: (position) => `Percobaan ini tidak melewati tindakan ${position}.`,
      started: (time) => `Mulai ${time}`,
      lasted: (start, end) => `Mulai ${start}, berakhir ${end}`,
      noneYet: "Belum ada. Eksekusi ini menunggu giliran.",
      none: "Tidak ada, karena saat kejadian sudah jelas bahwa aturan tidak akan bertindak.",
      hidden: "Tidak ditampilkan, karena hasilnya juga tidak ditampilkan.",
    },
    definition: {
      title: "Aturan saat itu",
      detail: "Ini isi aturan pada saat kejadian. Sekarang isinya mungkin berbeda.",
      deleted: "Aturan ini sekarang sudah dihapus.",
      openRule: "Buka aturan yang sekarang",
      openDeleted: "Tampilkan eksekusi lain dari aturan ini",
      place: (place) => `Aturan ini milik ${place}.`,
    },
    source: {
      startedBy: (person) => `Oleh aturan otomatisasi, dimulai oleh ${person}`,
      open: "Buka eksekusi",
      ofRule: (rule) => `dari ${rule}`,
    },
  },
});
