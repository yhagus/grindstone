import type {
  AutomationActionKind,
  AutomationEventKind,
  AutomationOutcome,
  AutomationPlace,
} from "~/utils/automations";

type PlaceTexts = Record<AutomationPlace["kind"], string>;

interface AutomationMessages {
  title: string;
  loading: string;
  notPermitted: string;
  /** What the screen of each kind of place is for. */
  detail: PlaceTexts;
  folderPage: { navigation: string; folder: string };
  /** Stands in for the name of a place, within a sentence. */
  closedPlace: PlaceTexts;
  list: {
    create: string;
    own: PlaceTexts;
    inherited: string;
    inheritedDetail: string;
    noOwn: string;
    noInherited: string;
    from: (place: string) => string;
    leavesOut: (places: string) => string;
    hiddenExclusions: (count: number) => string;
    broken: string;
    /** The rest of `marks` says it with one word. */
    marks: { enabled: string; disabled: string; excluded: string; broken: string };
    excludedAbove: string;
    hidden: { title: string; detail: (place: string) => string };
  };
  actions: {
    enable: string;
    disable: string;
    delete: string;
    deleteQuestion: (name: string) => string;
    exclude: string;
    include: string;
    changedMeanwhile: string;
    notEnabled: string;
    stillExcluded: string;
    done: {
      enabled: (name: string) => string;
      disabled: (name: string) => string;
      deleted: (name: string) => string;
      excluded: (name: string) => string;
      included: (name: string) => string;
    };
  };
  rule: {
    missing: string;
    missingDetail: string;
    backToList: string;
    place: (place: string) => string;
    readOnly: string;
    archived: string;
    broken: string;
    /** Said about the whole definition when a part of it is withheld. */
    withheld: string;
  };
  create: {
    title: string;
    detail: (place: string) => string;
    notPermitted: string;
    submit: string;
    submitting: string;
    enable: string;
    enableHint: string;
    missingPlace: string;
  };
  edit: {
    submit: string;
    submitting: string;
    discard: string;
    unsaved: string;
    saved: string;
    changedMeanwhile: string;
    storedNow: (value: string) => string;
    contested: string;
    invalid: string;
    delegation: string;
  };
  fields: {
    name: string;
    nameInvalid: string;
    placeFull: string;
    trigger: {
      title: string;
      detail: string;
      kind: string;
      kinds: Record<AutomationEventKind, string>;
      toStatus: string;
      fromStatus: string;
      anyStatus: string;
      chooseStatus: string;
      field: string;
      chooseField: string;
      loadingStatuses: string;
      unknownStatus: string;
      noStatuses: string;
      incomplete: Record<AutomationEventKind, string>;
      statusGone: string;
      fieldRefused: string;
    };
    filter: { title: string; detail: string };
    actions: {
      title: string;
      detail: string;
      order: string;
      none: string;
      kinds: Record<AutomationActionKind, string>;
      /** Tells an action from others of the same kind. */
      numbered: (position: number, action: string) => string;
      add: string;
      addSubmit: string;
      full: (most: number) => string;
      remove: string;
      removeNamed: (action: string) => string;
      assignees: string;
      recipients: string;
      comment: string;
      days: string;
      daysHint: string;
      loadingPeople: string;
      incomplete: Record<AutomationActionKind, string>;
      personGone: string;
      needsGrants: string;
      countInvalid: (most: number) => string;
    };
    timeZone: {
      name: string;
      hint: string;
      default: { workspace: string; other: string };
      invalid: string;
    };
    grants: {
      title: string;
      detail: string;
      missing: string;
      addMissing: string;
      added: string;
      invalid: string;
      delegation: string;
    };
  };
  exclusions: {
    title: string;
    detail: string;
    none: string;
    choose: string;
    chooseFirst: string;
    add: string;
    include: string;
    nothingBelow: string;
    unsaved: string;
    savedAtOnce: string;
    refused: string;
    /** What became of the rule in a place after a change, read out. */
    done: {
      excluded: (place: string) => string;
      included: (place: string) => string;
      stillExcluded: (place: string) => string;
    };
  };
  matches: {
    title: string;
    detail: string;
    show: string;
    showing: string;
    none: string;
    count: (total: number) => string;
    first: (shown: number, total: number) => string;
    limits: string;
    broken: string;
    withheld: string;
    invalid: string;
    nothingRun: string;
  };
  event: {
    title: string;
    detail: string;
    item: string;
    chooseItem: string;
    event: string;
    presentStatus: string;
    submit: string;
    submitting: string;
    incomplete: string;
    unavailable: string;
    invalid: string;
    noRules: string;
    results: string;
    nothingRun: string;
    presentState: string;
    /** What a rule does, in a few words, and why. */
    outcomes: Record<AutomationOutcome["outcome"], { label: string; detail: string }>;
    /** Stands for what a later version of the API knows. */
    unknownOutcome: { label: string; detail: string };
  };
  summary: {
    trigger: string;
    filter: string;
    actions: string;
    timeZone: string;
    grants: string;
    everyItem: string;
    hiddenPart: string;
    created: string;
    entered: (to: string) => string;
    enteredFrom: (to: string, from: string) => string;
    changed: (field: string) => string;
    assign: (people: string) => string;
    notify: (people: string) => string;
    comment: string;
    dueDate: (days: number) => string;
    /** Stand for what a later version of the API knows. */
    unknownEvent: string;
    unknownAction: string;
    noGrants: string;
  };
}

/** The rules that act on work items by themselves: their screens, their builder and their previews. */
export const automationMessages = defineMessages<AutomationMessages>({
  en: {
    title: "Automation",
    loading: "Loading the automation rules",
    notPermitted:
      "You do not have permission to see the automation rules here. Ask somebody who manages roles for access.",
    detail: {
      workspace:
        "Rules act on work items after an event. Those of the workspace apply to every project that is not private and to every folder that is not restricted.",
      project:
        "Rules act on work items after an event. Those of the project apply to everything in it, except in restricted folders.",
      folder:
        "Rules act on work items after an event. Those of the folder apply to everything in it, except in restricted folders.",
      list: "Rules act on work items after an event. Those of the list apply to this list alone.",
    },
    folderPage: { navigation: "Pages of the folder", folder: "Folder" },
    closedPlace: {
      workspace: "the workspace",
      project: "a project you cannot open",
      folder: "a folder you cannot open",
      list: "a list you cannot open",
    },
    list: {
      create: "New rule",
      own: {
        workspace: "Rules of this workspace",
        project: "Rules of this project",
        folder: "Rules of this folder",
        list: "Rules of this list",
      },
      inherited: "Rules from above",
      inheritedDetail:
        "They apply here too. Exclude one to keep it away from this place and everything in it.",
      noOwn: "There are no rules here yet.",
      noInherited: "No rule from above applies here.",
      from: (place) => `From ${place}`,
      leavesOut: (places) => `Leaves out: ${places}`,
      hiddenExclusions: (count) =>
        count === 1 ? "1 place that you cannot open" : `${count} places that you cannot open`,
      broken:
        "Something in this rule is gone or missing. It does nothing until somebody repairs it.",
      marks: {
        enabled: "Enabled",
        disabled: "Disabled",
        excluded: "Excluded here",
        broken: "Needs a repair",
      },
      excludedAbove:
        "A place above this one leaves the rule out, so it can only be included again there.",
      hidden: {
        title: "A rule that you may not see",
        detail: (place) =>
          `It applies here and comes from ${place}, where you may not see automation rules. So its name and what it does are left out.`,
      },
    },
    actions: {
      enable: "Enable",
      disable: "Disable",
      delete: "Delete",
      deleteQuestion: (name) =>
        `Delete "${name}"? The rule and its permissions are gone for good. Disable it to stop it for a while.`,
      exclude: "Exclude here",
      include: "Include again",
      changedMeanwhile:
        "Nothing is changed yet, because somebody changed this rule in the meantime. The page now shows its current state. Try again if you still want this.",
      notEnabled:
        "The rule stays disabled, because something in it is missing, gone or hidden from you. Open it, repair what is marked and save, then enable it.",
      stillExcluded: "The rule is still left out here, because a place above excludes it too.",
      done: {
        enabled: (name) => `Enabled: ${name}.`,
        disabled: (name) => `Disabled: ${name}.`,
        deleted: (name) => `Deleted: ${name}.`,
        excluded: (name) => `No longer applies here: ${name}.`,
        included: (name) => `Applies here again: ${name}.`,
      },
    },
    rule: {
      missing: "This rule is not available",
      missingDetail:
        "It does not exist any more, or you may not see automation rules where it belongs.",
      backToList: "Go to the automation rules",
      place: (place) => `Automation rule of ${place}`,
      readOnly: "You can see this rule, but you may not change it.",
      archived: "The project of this rule is archived, so nobody can change the rule.",
      broken:
        "This rule does nothing at the moment, because something in it is gone or missing. Repair what is marked below, then save.",
      withheld:
        "The rule names something that you may not view, so you cannot change what it does. You can still change its name and take permissions away.",
    },
    create: {
      title: "New automation rule",
      detail: (place) => `The rule will belong to ${place}. This cannot be changed later.`,
      notPermitted: "You do not have permission to manage the automation rules of this place.",
      submit: "Create rule",
      submitting: "Creating rule",
      enable: "Enable the rule at once",
      enableHint: "Otherwise it is saved disabled, and you can enable it when it is ready.",
      missingPlace:
        "The place for the new rule does not exist, or you cannot open it. Start from the automation page of a project, folder or list.",
    },
    edit: {
      submit: "Save rule",
      submitting: "Saving rule",
      discard: "Discard my changes",
      unsaved: "Your changes are not saved yet.",
      saved: "The rule is saved.",
      changedMeanwhile:
        "Nothing is saved yet, because somebody changed this rule in the meantime. Your changes now stand on top of its current state. Check them, then save again.",
      storedNow: (value) => `Saved now: ${value}`,
      contested:
        "Somebody else changed this part too. Saving replaces their change, and discarding shows it.",
      invalid: "Nothing is saved yet. Check what is marked in the rule.",
      delegation:
        "Nothing is saved, because the rule would act with permissions that you do not have yourself. See the permissions of the rule for what to do.",
    },
    fields: {
      name: "Name",
      nameInvalid: "Enter a name of up to 100 characters.",
      placeFull: "This place has 100 rules already. Delete one of them first.",
      trigger: {
        title: "When",
        detail: "The event that starts the rule.",
        kind: "Event",
        kinds: {
          "work_item.created": "A work item is created",
          "webhook.received": "A webhook arrives",
          "status.entered": "A work item enters a status",
          "field.changed": "A field of a work item changes",
        },
        toStatus: "Entered status",
        fromStatus: "Former status",
        anyStatus: "Any status",
        chooseStatus: "Choose a status",
        field: "Changed field",
        chooseField: "Choose a field",
        loadingStatuses: "Loading the statuses",
        unknownStatus: "Status not available",
        noStatuses: "The lists here have no statuses yet, so nothing can enter one.",
        incomplete: {
          "work_item.created": "Choose the event again.",
          "webhook.received": "Choose the event again.",
          "status.entered": "Choose the status, which has to differ from the former one.",
          "field.changed": "Choose the field.",
        },
        statusGone: "This status is gone, or you may not see it. Choose another one.",
        fieldRefused:
          "The rule cannot wait for this field. Choose another one, or give the rule the permission to view it.",
      },
      filter: {
        title: "If",
        detail:
          "Only work items for which this holds are acted on. Without a condition, that is every one.",
      },
      actions: {
        title: "Then",
        detail: "The actions run from top to bottom.",
        order: "Order of the actions",
        none: "The rule does nothing yet. Add its first action.",
        kinds: {
          assign: "Assign people",
          comment: "Write a comment",
          notify: "Notify people",
          set_due_date: "Set the due date",
        },
        numbered: (position, action) => `${position}. ${action}`,
        add: "New action",
        addSubmit: "Add action",
        full: (most) => `A rule can have ${most} actions.`,
        remove: "Remove",
        removeNamed: (action) => `Remove ${action}`,
        assignees: "People to add to the assignees",
        recipients: "People to notify in their inbox",
        comment: "Comment",
        days: "Days after the event",
        daysHint: "0 is the day of the event, and 1 the day after.",
        loadingPeople: "Loading the people",
        incomplete: {
          assign: "Choose at least one person.",
          comment: "Write the comment.",
          notify: "Choose at least one person.",
          set_due_date: "Enter a whole number from 0 to 3650.",
        },
        personGone: "Somebody here is no longer a member. Take them out.",
        needsGrants: "The rule lacks a permission for this action. Add it under Permissions.",
        countInvalid: (most) => `Add at least one action, and at most ${most}.`,
      },
      timeZone: {
        name: "Time zone",
        hint: "Decides which day it is for relative dates in the conditions and for a due date.",
        default: { workspace: "UTC", other: "The time zone of the project" },
        invalid: "Choose another time zone.",
      },
      grants: {
        title: "Permissions",
        detail:
          "The rule acts under an identity of its own, with these permissions only, whoever caused the event. They count where the rule belongs and below, and end at private projects and restricted folders.",
        missing: "The rule needs these permissions for what it does:",
        addMissing: "Add the missing permissions",
        added: "The missing permissions are added. They count once you save the rule.",
        invalid: "Check these permissions. The rule cannot have one of them, or it lacks one.",
        delegation:
          "The rule would have a permission that you do not have yourself, here or in something below, such as a restricted folder with roles of its own. You can only pass on what your own roles contain. Whoever changes what a rule does needs all of its permissions too. Take away what you lack, or ask somebody who has it to save the rule.",
      },
    },
    exclusions: {
      title: "Left out",
      detail: "The rule does nothing in these places and in everything below them.",
      none: "No place is left out.",
      choose: "Place to leave out",
      chooseFirst: "Choose a place",
      add: "Leave out",
      include: "Include again",
      nothingBelow: "There is nothing more that you could leave out.",
      unsaved: "They are saved together with the new rule.",
      savedAtOnce: "Changes here are saved at once, apart from the rest of the rule.",
      refused: "One of these places is gone or no longer below the place of the rule.",
      done: {
        excluded: (place) => `The rule does nothing any more in: ${place}.`,
        included: (place) => `The rule applies again in: ${place}.`,
        stillExcluded: (place) =>
          `A place above is left out too, so the rule still does nothing in: ${place}.`,
      },
    },
    matches: {
      title: "Matching work items",
      detail:
        "Shows which work items the rule would act on now, whether it is enabled or not. This is only a preview: no action is run and nothing is changed.",
      show: "Show matching work items",
      showing: "Looking for matching work items",
      none: "No work item matches at the moment.",
      count: (total) => (total === 1 ? "1 work item matches." : `${total} work items match.`),
      first: (shown, total) => `${total} work items match. These are the newest ${shown}.`,
      limits: "Only those count that both the rule and you may view.",
      broken: "Nothing can match until the rule is repaired.",
      withheld:
        "The conditions name something that you may not view, so the matching work items are not shown to you.",
      invalid: "The preview needs a change first. Check what is marked in the rule.",
      nothingRun: "No action was run.",
    },
    event: {
      title: "Check a work item",
      detail:
        "Choose a work item and an event to see which rules would run and why the others would not. This is only a preview: no action is run and nothing is changed.",
      item: "Work item",
      chooseItem: "Choose a work item.",
      event: "Event",
      presentStatus: "Its present status",
      submit: "Check the rules",
      submitting: "Checking the rules",
      incomplete: "Choose a work item and complete the event.",
      unavailable:
        "The work item is gone, or you may not see it or the automation rules of its list. Choose another one.",
      invalid: "The event cannot be checked like this. Choose another status or field.",
      noRules: "No rule applies where this work item is.",
      results: "What the rules would do",
      nothingRun: "This was only a preview. No action was run.",
      presentState: "The conditions are compared with the work item as it is now.",
      outcomes: {
        matched: { label: "Would run", detail: "The event and all conditions fit." },
        disabled: { label: "Disabled", detail: "The rule is disabled." },
        excluded: {
          label: "Excluded",
          detail: "The rule leaves out the place of this work item.",
        },
        broken: {
          label: "Needs a repair",
          detail: "Something in the rule is gone or missing, so it does nothing.",
        },
        other_event: { label: "Other event", detail: "The rule waits for another event." },
        conditions_not_met: {
          label: "Conditions not met",
          detail: "The event fits, but not the conditions.",
        },
        withheld: {
          label: "Not shown",
          detail: "The answer would tell you something that you may not view.",
        },
      },
      unknownOutcome: {
        label: "Another answer",
        detail: "This version of the page does not know the answer. Load the page again.",
      },
    },
    summary: {
      trigger: "When",
      filter: "If",
      actions: "Then",
      timeZone: "Time zone",
      grants: "Permissions",
      everyItem: "Every work item",
      hiddenPart: "Not shown, because it names something that you may not view.",
      created: "A work item is created",
      entered: (to) => `A work item enters the status ${to}`,
      enteredFrom: (to, from) => `A work item goes from the status ${from} to ${to}`,
      changed: (field) => `The field ${field} of a work item changes`,
      assign: (people) => `Assign ${people}`,
      notify: (people) => `Notify ${people}`,
      comment: "Write a comment",
      dueDate: (days) => {
        if (days === 0) return "Set the due date to the day of the event";
        return `Set the due date to ${days} ${days === 1 ? "day" : "days"} after the event`;
      },
      unknownEvent: "An event that this version of the page does not know",
      unknownAction: "An action that this version of the page does not know",
      noGrants: "The rule has no permissions.",
    },
  },
  id: {
    title: "Otomatisasi",
    loading: "Memuat aturan otomatisasi",
    notPermitted:
      "Anda tidak memiliki izin untuk melihat aturan otomatisasi di sini. Minta akses kepada orang yang mengelola peran.",
    detail: {
      workspace:
        "Aturan bertindak pada item kerja setelah suatu kejadian. Aturan ruang kerja berlaku untuk setiap proyek yang tidak privat dan setiap folder yang tidak terbatas.",
      project:
        "Aturan bertindak pada item kerja setelah suatu kejadian. Aturan proyek berlaku untuk semua isinya, kecuali di folder terbatas.",
      folder:
        "Aturan bertindak pada item kerja setelah suatu kejadian. Aturan folder berlaku untuk semua isinya, kecuali di folder terbatas.",
      list: "Aturan bertindak pada item kerja setelah suatu kejadian. Aturan daftar hanya berlaku untuk daftar ini.",
    },
    folderPage: { navigation: "Halaman folder ini", folder: "Folder" },
    closedPlace: {
      workspace: "ruang kerja",
      project: "proyek yang tidak dapat Anda buka",
      folder: "folder yang tidak dapat Anda buka",
      list: "daftar yang tidak dapat Anda buka",
    },
    list: {
      create: "Aturan baru",
      own: {
        workspace: "Aturan ruang kerja ini",
        project: "Aturan proyek ini",
        folder: "Aturan folder ini",
        list: "Aturan daftar ini",
      },
      inherited: "Aturan dari atas",
      inheritedDetail:
        "Aturan ini juga berlaku di sini. Kecualikan sebuah aturan agar tidak berlaku di tempat ini dan semua isinya.",
      noOwn: "Belum ada aturan di sini.",
      noInherited: "Tidak ada aturan dari atas yang berlaku di sini.",
      from: (place) => `Dari ${place}`,
      leavesOut: (places) => `Mengecualikan: ${places}`,
      hiddenExclusions: (count) => `${count} tempat yang tidak dapat Anda buka`,
      broken:
        "Ada sesuatu dalam aturan ini yang hilang atau kurang. Aturan ini tidak melakukan apa pun sampai seseorang memperbaikinya.",
      marks: {
        enabled: "Aktif",
        disabled: "Nonaktif",
        excluded: "Dikecualikan di sini",
        broken: "Perlu diperbaiki",
      },
      excludedAbove:
        "Tempat di atas tempat ini mengecualikan aturan ini, jadi aturan hanya dapat disertakan lagi di sana.",
      hidden: {
        title: "Aturan yang tidak dapat Anda lihat",
        detail: (place) =>
          `Aturan ini berlaku di sini dan berasal dari ${place}. Di sana Anda tidak dapat melihat aturan otomatisasi, jadi nama dan tindakannya tidak ditampilkan.`,
      },
    },
    actions: {
      enable: "Aktifkan",
      disable: "Nonaktifkan",
      delete: "Hapus",
      deleteQuestion: (name) =>
        `Hapus "${name}"? Aturan dan izinnya hilang untuk selamanya. Nonaktifkan saja untuk menghentikannya sementara.`,
      exclude: "Kecualikan di sini",
      include: "Sertakan lagi",
      changedMeanwhile:
        "Belum ada yang diubah, karena seseorang sudah mengubah aturan ini sementara itu. Halaman sekarang menampilkan keadaan terbarunya. Coba lagi jika Anda masih menginginkannya.",
      notEnabled:
        "Aturan tetap nonaktif, karena ada sesuatu di dalamnya yang kurang, hilang, atau tersembunyi dari Anda. Buka aturan, perbaiki yang ditandai, simpan, lalu aktifkan.",
      stillExcluded:
        "Aturan ini masih dikecualikan di sini, karena tempat di atasnya juga mengecualikannya.",
      done: {
        enabled: (name) => `Diaktifkan: ${name}.`,
        disabled: (name) => `Dinonaktifkan: ${name}.`,
        deleted: (name) => `Dihapus: ${name}.`,
        excluded: (name) => `Tidak lagi berlaku di sini: ${name}.`,
        included: (name) => `Berlaku lagi di sini: ${name}.`,
      },
    },
    rule: {
      missing: "Aturan ini tidak tersedia",
      missingDetail:
        "Aturan ini sudah tidak ada, atau Anda tidak dapat melihat aturan otomatisasi di tempat asalnya.",
      backToList: "Ke aturan otomatisasi",
      place: (place) => `Aturan otomatisasi ${place}`,
      readOnly: "Anda dapat melihat aturan ini, tetapi tidak dapat mengubahnya.",
      archived: "Proyek aturan ini diarsipkan, jadi tidak ada yang dapat mengubah aturannya.",
      broken:
        "Aturan ini sekarang tidak melakukan apa pun, karena ada sesuatu di dalamnya yang hilang atau kurang. Perbaiki yang ditandai di bawah, lalu simpan.",
      withheld:
        "Aturan ini menyebut sesuatu yang tidak dapat Anda lihat, jadi Anda tidak dapat mengubah tindakannya. Anda tetap dapat mengubah namanya dan mencabut izinnya.",
    },
    create: {
      title: "Aturan otomatisasi baru",
      detail: (place) => `Aturan ini akan menjadi milik ${place}. Ini tidak dapat diubah nanti.`,
      notPermitted: "Anda tidak memiliki izin untuk mengelola aturan otomatisasi di tempat ini.",
      submit: "Buat aturan",
      submitting: "Membuat aturan",
      enable: "Langsung aktifkan aturan",
      enableHint:
        "Jika tidak, aturan disimpan dalam keadaan nonaktif, dan Anda dapat mengaktifkannya setelah siap.",
      missingPlace:
        "Tempat untuk aturan baru ini tidak ada, atau tidak dapat Anda buka. Mulailah dari halaman otomatisasi sebuah proyek, folder, atau daftar.",
    },
    edit: {
      submit: "Simpan aturan",
      submitting: "Menyimpan aturan",
      discard: "Buang perubahan saya",
      unsaved: "Perubahan Anda belum disimpan.",
      saved: "Aturan sudah disimpan.",
      changedMeanwhile:
        "Belum ada yang disimpan, karena seseorang sudah mengubah aturan ini sementara itu. Perubahan Anda sekarang berada di atas keadaan terbarunya. Periksa dahulu, lalu simpan lagi.",
      storedNow: (value) => `Yang tersimpan sekarang: ${value}`,
      contested:
        "Orang lain juga mengubah bagian ini. Menyimpan akan menggantikan perubahannya, dan membuang perubahan Anda akan menampilkannya.",
      invalid: "Belum ada yang disimpan. Periksa yang ditandai dalam aturan.",
      delegation:
        "Tidak ada yang disimpan, karena aturan ini akan bertindak dengan izin yang tidak Anda miliki sendiri. Lihat bagian izin aturan untuk mengetahui yang perlu dilakukan.",
    },
    fields: {
      name: "Nama",
      nameInvalid: "Masukkan nama dengan paling banyak 100 karakter.",
      placeFull: "Tempat ini sudah memiliki 100 aturan. Hapus salah satunya dahulu.",
      trigger: {
        title: "Ketika",
        detail: "Kejadian yang memulai aturan.",
        kind: "Kejadian",
        kinds: {
          "work_item.created": "Item kerja dibuat",
          "webhook.received": "Webhook masuk diterima",
          "status.entered": "Item kerja masuk ke sebuah status",
          "field.changed": "Bidang item kerja berubah",
        },
        toStatus: "Status yang dimasuki",
        fromStatus: "Status sebelumnya",
        anyStatus: "Status apa pun",
        chooseStatus: "Pilih status",
        field: "Bidang yang berubah",
        chooseField: "Pilih bidang",
        loadingStatuses: "Memuat status",
        unknownStatus: "Status tidak tersedia",
        noStatuses:
          "Daftar di sini belum memiliki status, jadi tidak ada status yang dapat dimasuki.",
        incomplete: {
          "work_item.created": "Pilih lagi kejadiannya.",
          "webhook.received": "Pilih lagi kejadiannya.",
          "status.entered": "Pilih status, yang harus berbeda dari status sebelumnya.",
          "field.changed": "Pilih bidang.",
        },
        statusGone: "Status ini sudah tidak ada, atau tidak dapat Anda lihat. Pilih yang lain.",
        fieldRefused:
          "Aturan tidak dapat menunggu bidang ini. Pilih bidang lain, atau beri aturan izin untuk melihatnya.",
      },
      filter: {
        title: "Jika",
        detail:
          "Hanya item kerja yang memenuhi syarat ini yang ditindak. Tanpa syarat, semuanya ditindak.",
      },
      actions: {
        title: "Maka",
        detail: "Tindakan dijalankan dari atas ke bawah.",
        order: "Urutan tindakan",
        none: "Aturan ini belum melakukan apa pun. Tambahkan tindakan pertamanya.",
        kinds: {
          assign: "Tugaskan orang",
          comment: "Tulis komentar",
          notify: "Beri tahu orang",
          set_due_date: "Atur tenggat",
        },
        numbered: (position, action) => `${position}. ${action}`,
        add: "Tindakan baru",
        addSubmit: "Tambah tindakan",
        full: (most) => `Sebuah aturan dapat memiliki ${most} tindakan.`,
        remove: "Hapus",
        removeNamed: (action) => `Hapus ${action}`,
        assignees: "Orang yang ditambahkan ke penerima tugas",
        recipients: "Orang yang diberi tahu di kotak masuknya",
        comment: "Komentar",
        days: "Hari setelah kejadian",
        daysHint: "0 adalah hari kejadian, dan 1 hari berikutnya.",
        loadingPeople: "Memuat orang",
        incomplete: {
          assign: "Pilih paling sedikit satu orang.",
          comment: "Tulis komentarnya.",
          notify: "Pilih paling sedikit satu orang.",
          set_due_date: "Masukkan bilangan bulat dari 0 sampai 3650.",
        },
        personGone: "Ada orang di sini yang bukan anggota lagi. Hapus pilihannya.",
        needsGrants: "Aturan ini tidak memiliki izin untuk tindakan ini. Tambahkan di bagian Izin.",
        countInvalid: (most) =>
          `Tambahkan paling sedikit satu tindakan, dan paling banyak ${most}.`,
      },
      timeZone: {
        name: "Zona waktu",
        hint: "Menentukan hari untuk tanggal relatif dalam syarat dan untuk tenggat.",
        default: { workspace: "UTC", other: "Zona waktu proyek" },
        invalid: "Pilih zona waktu lain.",
      },
      grants: {
        title: "Izin",
        detail:
          "Aturan bertindak dengan identitasnya sendiri dan hanya dengan izin ini, siapa pun yang menyebabkan kejadiannya. Izin berlaku di tempat asal aturan dan di bawahnya, dan berakhir di proyek privat dan folder terbatas.",
        missing: "Aturan memerlukan izin ini untuk tindakannya:",
        addMissing: "Tambahkan izin yang kurang",
        added: "Izin yang kurang sudah ditambahkan. Izin berlaku setelah Anda menyimpan aturan.",
        invalid:
          "Periksa izin ini. Salah satunya tidak dapat dimiliki aturan, atau ada yang kurang.",
        delegation:
          "Aturan akan memiliki izin yang tidak Anda miliki sendiri, di sini atau di sesuatu di bawahnya, misalnya folder terbatas dengan perannya sendiri. Anda hanya dapat meneruskan izin yang ada dalam peran Anda. Orang yang mengubah tindakan aturan juga memerlukan semua izinnya. Cabut izin yang tidak Anda miliki, atau minta orang yang memilikinya untuk menyimpan aturan.",
      },
    },
    exclusions: {
      title: "Dikecualikan",
      detail: "Aturan tidak melakukan apa pun di tempat ini dan semua isinya.",
      none: "Tidak ada tempat yang dikecualikan.",
      choose: "Tempat yang dikecualikan",
      chooseFirst: "Pilih tempat",
      add: "Kecualikan",
      include: "Sertakan lagi",
      nothingBelow: "Tidak ada lagi yang dapat Anda kecualikan.",
      unsaved: "Pengecualian disimpan bersama aturan baru.",
      savedAtOnce: "Perubahan di sini langsung disimpan, terpisah dari bagian aturan lainnya.",
      refused:
        "Salah satu tempat ini sudah tidak ada atau tidak lagi berada di bawah tempat aturan.",
      done: {
        excluded: (place) => `Aturan tidak lagi melakukan apa pun di: ${place}.`,
        included: (place) => `Aturan berlaku lagi di: ${place}.`,
        stillExcluded: (place) =>
          `Tempat di atasnya juga dikecualikan, jadi aturan tetap tidak melakukan apa pun di: ${place}.`,
      },
    },
    matches: {
      title: "Item kerja yang cocok",
      detail:
        "Menampilkan item kerja yang sekarang akan ditindak oleh aturan, baik aktif maupun tidak. Ini hanya pratinjau: tidak ada tindakan yang dijalankan dan tidak ada yang diubah.",
      show: "Tampilkan item kerja yang cocok",
      showing: "Mencari item kerja yang cocok",
      none: "Saat ini tidak ada item kerja yang cocok.",
      count: (total) => `${total} item kerja cocok.`,
      first: (shown, total) => `${total} item kerja cocok. Ini ${shown} yang terbaru.`,
      limits: "Yang dihitung hanya item yang dapat dilihat oleh aturan dan oleh Anda.",
      broken: "Tidak ada yang dapat cocok sampai aturan diperbaiki.",
      withheld:
        "Syaratnya menyebut sesuatu yang tidak dapat Anda lihat, jadi item kerja yang cocok tidak ditampilkan kepada Anda.",
      invalid: "Pratinjau memerlukan perubahan dahulu. Periksa yang ditandai dalam aturan.",
      nothingRun: "Tidak ada tindakan yang dijalankan.",
    },
    event: {
      title: "Periksa item kerja",
      detail:
        "Pilih item kerja dan kejadian untuk melihat aturan mana yang akan berjalan dan mengapa yang lain tidak. Ini hanya pratinjau: tidak ada tindakan yang dijalankan dan tidak ada yang diubah.",
      item: "Item kerja",
      chooseItem: "Pilih item kerja.",
      event: "Kejadian",
      presentStatus: "Statusnya sekarang",
      submit: "Periksa aturan",
      submitting: "Memeriksa aturan",
      incomplete: "Pilih item kerja dan lengkapi kejadiannya.",
      unavailable:
        "Item kerja ini sudah tidak ada, atau Anda tidak dapat melihatnya atau aturan otomatisasi daftarnya. Pilih yang lain.",
      invalid: "Kejadian ini tidak dapat diperiksa. Pilih status atau bidang lain.",
      noRules: "Tidak ada aturan yang berlaku di tempat item kerja ini.",
      results: "Yang akan dilakukan aturan",
      nothingRun: "Ini hanya pratinjau. Tidak ada tindakan yang dijalankan.",
      presentState: "Syarat dibandingkan dengan item kerja seperti keadaannya sekarang.",
      outcomes: {
        matched: { label: "Akan berjalan", detail: "Kejadian dan semua syaratnya cocok." },
        disabled: { label: "Nonaktif", detail: "Aturan ini nonaktif." },
        excluded: {
          label: "Dikecualikan",
          detail: "Aturan ini mengecualikan tempat item kerja ini.",
        },
        broken: {
          label: "Perlu diperbaiki",
          detail:
            "Ada sesuatu dalam aturan yang hilang atau kurang, jadi aturan tidak melakukan apa pun.",
        },
        other_event: { label: "Kejadian lain", detail: "Aturan ini menunggu kejadian lain." },
        conditions_not_met: {
          label: "Syarat tidak terpenuhi",
          detail: "Kejadiannya cocok, tetapi syaratnya tidak.",
        },
        withheld: {
          label: "Tidak ditampilkan",
          detail: "Jawabannya akan memberi tahu sesuatu yang tidak dapat Anda lihat.",
        },
      },
      unknownOutcome: {
        label: "Jawaban lain",
        detail: "Versi halaman ini belum mengenal jawabannya. Muat ulang halaman.",
      },
    },
    summary: {
      trigger: "Ketika",
      filter: "Jika",
      actions: "Maka",
      timeZone: "Zona waktu",
      grants: "Izin",
      everyItem: "Setiap item kerja",
      hiddenPart: "Tidak ditampilkan, karena menyebut sesuatu yang tidak dapat Anda lihat.",
      created: "Item kerja dibuat",
      entered: (to) => `Item kerja masuk ke status ${to}`,
      enteredFrom: (to, from) => `Item kerja berpindah dari status ${from} ke ${to}`,
      changed: (field) => `Bidang ${field} pada item kerja berubah`,
      assign: (people) => `Tugaskan ${people}`,
      notify: (people) => `Beri tahu ${people}`,
      comment: "Tulis komentar",
      dueDate: (days) =>
        days === 0
          ? "Atur tenggat ke hari kejadian"
          : `Atur tenggat ke ${days} hari setelah kejadian`,
      unknownEvent: "Kejadian yang belum dikenal versi halaman ini",
      unknownAction: "Tindakan yang belum dikenal versi halaman ini",
      noGrants: "Aturan ini tidak memiliki izin.",
    },
  },
});
