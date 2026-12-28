function countInEnglish(count: number, one: string, many: string): string {
  return `${count} ${count === 1 ? one : many}`;
}

/** Moves of work items to another list, and the choice of several work items for that. */
export const workItemMoveMessages = defineMessages({
  en: {
    open: "Move",
    title: {
      one: (key: string) => `Move ${key}`,
      many: (count: number) => `Move ${countInEnglish(count, "work item", "work items")}`,
    },
    detail: "Choose the list. You see what the move changes before anything happens.",
    chosenItems: (count: number) => countInEnglish(count, "chosen work item", "chosen work items"),
    destination: "To list",
    chooseDestination: "Choose a list",
    destinationHint: "These are the lists in which you may create work items.",
    destinationHintMany:
      "These are the lists in which you may create work items. Lists that already hold one of the chosen work items are left out.",
    noDestination: "There is no other list in which you may create work items.",
    destinationLost: "You can no longer move work items to the chosen list. Choose another one.",
    destinationMissing: "Choose the list to move to.",
    loading: "Checking what the move changes",
    items: (count: number) => countInEnglish(count, "work item", "work items"),
    effects: {
      title: "What happens",
      sameProject:
        "The keys stay as they are. So do parents and sub-items, and sub-items stay in their lists.",
      newKey: (key: string, project: string) =>
        `${key} gets a new key in ${project}. Its present key keeps leading to it.`,
      newKeys: (count: number, project: string) =>
        `${countInEnglish(count, "work item gets a new key", "work items get new keys")} in ${project}. The present keys keep leading to them.`,
      subItems: "All sub-items, at any depth, go along to the same list and get new keys too.",
      leavesParent: (parent: string) => `It leaves its parent, ${parent}.`,
      leavesHiddenParent: "It leaves its parent, which you may not view.",
      leaveParents: "Each one leaves its parent, unless the parent moves too.",
    },
    mappings: {
      statuses: "Status in the new list",
      statusesDetail:
        "The new list does not have these statuses. The history keeps their former names.",
      types: "Type in the new project",
      typesDetail: "The new project does not offer these types. The history keeps their names.",
      replaces: (name: string, items: string) => `Instead of ${name} (${items})`,
      chooseStatus: "Choose a status",
      chooseType: "Choose a type",
      noType: "The new project offers no type. Ask somebody who manages the project to add one.",
    },
    values: {
      title: "Required fields",
      detail: "The new list needs a value here. Every work item without one gets what you enter.",
      lacking: (items: string) => `Missing in: ${items}`,
    },
    losses: {
      title: "What is lost",
      detail: "The new list cannot keep this. The history still shows it.",
      label: "Label",
      estimate: "Estimate",
      cycle: "Cycle",
      module: "Module",
      assignee: "Assignee",
      field: "Field",
      hidden: (count: number) =>
        `Something in ${countInEnglish(count, "more field", "more fields")} that you may not view`,
      accept: "I accept that this is lost.",
      missing: "Accept this first, or choose another list.",
    },
    counted: "The numbers include the sub-items that go along.",
    noDecision: "Nothing needs a decision. Confirm to move.",
    submit: "Move",
    submitting: "Moving",
    startOver: "Discard my choices",
    tryAgain: "Check again",
    unsaved:
      "This work item has input that is not saved. Close this, then save or discard the input before you move the work item.",
    unsavedOpen: (key: string) =>
      `${key}, which is open, has input that is not saved. Close this, then save or discard the input before you move the chosen work items.`,
    immovable: (keys: string) =>
      `You cannot move ${keys} now. Either it is archived, or you may not take it out of its list.`,
    leaveOut: "Leave these out",
    nothingChosen: "None of the chosen work items is available any more.",
    lostInput: "You may no longer move this work item, so what you entered for the move is lost.",
    discardInput: "Discard my input",
    unsavedChoices: "What you chose and entered to move work items is not saved.",
    refused: {
      impactChanged:
        "Nothing is moved yet, because what the move changes is different by now. You see the current state, and your choices stay where they are still possible. Check them, then confirm again.",
      itemChanged:
        "Nothing is moved yet, because somebody changed a work item in the meantime. You see the current state, and your choices stay where they are still possible. Check them, then confirm again.",
      undecided:
        "Nothing is moved yet, because something still needs a decision. Your other choices are still there.",
      hiddenField:
        "Nothing is moved. The list needs a value in a field that you may not view. Ask somebody who manages the list to add a default, or choose another list.",
      hiddenSubItems:
        "This cannot move to another project, because sub-items that you may not view would have to go along. Ask somebody who can view them to move it, or choose a list in the same project.",
      effectMismatch:
        "Nothing is moved yet, because a replacement has to count in reports as the former status does. Only somebody who manages the workflows of this workspace may choose another one. Choose one of the statuses on offer, or ask them to make this move.",
      replacementGone:
        "Nothing is moved yet, because a chosen status or type is no longer available. Your other choices are still there. Check them, then confirm again.",
      destinationForbidden:
        "Nothing is moved, because you may not create work items in the chosen list any more. Choose another one, or ask somebody who manages its project.",
      originForbidden:
        "Nothing is moved, because you may not move every work item out of its present list. Ask somebody who manages the project.",
      partForbidden:
        "Nothing is moved, because you may not move one of the sub-items that go along, or may not fill in a field that the list requires. Ask somebody who manages the project.",
      gone: "Nothing is moved, because a work item or the list is no longer available to you. You see the current state. Check it, then confirm again.",
      archived:
        "Nothing is moved, because the present or the new project is archived. It has to be unarchived first.",
      itemArchived:
        "Nothing is moved, because a work item or its parent is archived. An archived parent keeps its sub-items in the project. Bring it back from the archive first, or choose a list in the same project.",
      withoutWorkflow:
        "The list has no workflow, so it cannot hold work items. Choose another list, or choose a workflow for it first.",
      sameList: "The list already holds one of the work items. Choose another one.",
    },
    done: {
      one: (key: string, list: string) => `${key} is now in ${list}.`,
      renamed: (formerKey: string, key: string, list: string) =>
        `${formerKey} is now ${key} in ${list}. The former key keeps leading to it.`,
      hidden: (formerKey: string) => `${formerKey} is moved. You may not view it there.`,
      many: (count: number, list: string) =>
        `${countInEnglish(count, "work item is", "work items are")} now in ${list}.`,
      subItems: (count: number) => `${countInEnglish(count, "sub-item", "sub-items")} went along.`,
      unnamedList: "the chosen list",
    },
    selection: {
      title: "Chosen work items",
      choose: (item: string) => `Choose ${item}`,
      choosePage: "Choose all that are loaded",
      count: (count: number) =>
        count === 0
          ? "No work items chosen"
          : countInEnglish(count, "work item chosen", "work items chosen"),
      full: (most: number) => `You can choose up to ${most} at once.`,
      clear: "Clear the choice",
      gone: (keys: string) => `No longer available, so no longer chosen: ${keys}.`,
    },
  },
  id: {
    open: "Pindahkan",
    title: {
      one: (key: string) => `Pindahkan ${key}`,
      many: (count: number) => `Pindahkan ${count} item kerja`,
    },
    detail: "Pilih daftarnya. Anda melihat apa yang berubah sebelum ada yang dipindahkan.",
    chosenItems: (count: number) => `${count} item kerja yang dipilih`,
    destination: "Ke daftar",
    chooseDestination: "Pilih daftar",
    destinationHint: "Ini daftar tempat Anda dapat membuat item kerja.",
    destinationHintMany:
      "Ini daftar tempat Anda dapat membuat item kerja. Daftar yang sudah berisi salah satu item kerja yang dipilih tidak ditampilkan.",
    noDestination: "Tidak ada daftar lain tempat Anda dapat membuat item kerja.",
    destinationLost:
      "Anda tidak dapat lagi memindahkan item kerja ke daftar yang dipilih. Pilih yang lain.",
    destinationMissing: "Pilih daftar tujuan.",
    loading: "Memeriksa apa yang berubah",
    items: (count: number) => `${count} item kerja`,
    effects: {
      title: "Yang terjadi",
      sameProject:
        "Kuncinya tetap sama. Induk dan subitem juga tetap, dan subitem tetap di daftarnya.",
      newKey: (key: string, project: string) =>
        `${key} mendapat kunci baru di ${project}. Kunci yang sekarang tetap mengarah ke item kerja ini.`,
      newKeys: (count: number, project: string) =>
        `${count} item kerja mendapat kunci baru di ${project}. Kunci yang sekarang tetap mengarah ke item kerja tersebut.`,
      subItems:
        "Semua subitem, di tingkat mana pun, ikut ke daftar yang sama dan juga mendapat kunci baru.",
      leavesParent: (parent: string) => `Item kerja ini lepas dari induknya, ${parent}.`,
      leavesHiddenParent: "Item kerja ini lepas dari induknya, yang tidak dapat Anda lihat.",
      leaveParents: "Setiap item kerja lepas dari induknya, kecuali induknya ikut pindah.",
    },
    mappings: {
      statuses: "Status di daftar baru",
      statusesDetail:
        "Daftar baru tidak memiliki status ini. Riwayat tetap menyimpan nama sebelumnya.",
      types: "Jenis di proyek baru",
      typesDetail: "Proyek baru tidak menawarkan jenis ini. Riwayat tetap menyimpan namanya.",
      replaces: (name: string, items: string) => `Pengganti ${name} (${items})`,
      chooseStatus: "Pilih status",
      chooseType: "Pilih jenis",
      noType:
        "Proyek baru tidak menawarkan jenis apa pun. Minta orang yang mengelola proyek itu untuk menambahkannya.",
    },
    values: {
      title: "Bidang wajib",
      detail:
        "Daftar baru memerlukan nilai di sini. Setiap item kerja yang belum memilikinya mendapat isian Anda.",
      lacking: (items: string) => `Belum ada di: ${items}`,
    },
    losses: {
      title: "Yang hilang",
      detail: "Daftar baru tidak dapat menyimpan ini. Riwayat tetap menampilkannya.",
      label: "Label",
      estimate: "Estimasi",
      cycle: "Siklus",
      module: "Modul",
      assignee: "Penerima tugas",
      field: "Bidang",
      hidden: (count: number) => `Sesuatu di ${count} bidang lain yang tidak dapat Anda lihat`,
      accept: "Saya menerima bahwa ini hilang.",
      missing: "Terima ini dahulu, atau pilih daftar lain.",
    },
    counted: "Jumlahnya mencakup subitem yang ikut pindah.",
    noDecision: "Tidak ada yang perlu diputuskan. Konfirmasi untuk memindahkan.",
    submit: "Pindahkan",
    submitting: "Memindahkan",
    startOver: "Buang pilihan saya",
    tryAgain: "Periksa lagi",
    unsaved:
      "Item kerja ini memiliki isian yang belum disimpan. Tutup dialog ini, lalu simpan atau buang isian itu sebelum memindahkan item kerja.",
    unsavedOpen: (key: string) =>
      `${key}, yang sedang terbuka, memiliki isian yang belum disimpan. Tutup dialog ini, lalu simpan atau buang isian itu sebelum memindahkan item kerja yang dipilih.`,
    immovable: (keys: string) =>
      `Anda tidak dapat memindahkan ${keys} sekarang. Item itu diarsipkan, atau Anda tidak dapat mengeluarkannya dari daftarnya.`,
    leaveOut: "Keluarkan dari pilihan",
    nothingChosen: "Tidak ada lagi item kerja yang dipilih yang masih tersedia.",
    lostInput:
      "Anda tidak dapat lagi memindahkan item kerja ini, jadi isian Anda untuk pemindahan tidak dipakai.",
    discardInput: "Buang isian saya",
    unsavedChoices: "Pilihan dan isian Anda untuk memindahkan item kerja belum disimpan.",
    refused: {
      impactChanged:
        "Belum ada yang dipindahkan, karena hal yang berubah akibat pemindahan ini sekarang berbeda. Anda melihat keadaan terbaru, dan pilihan Anda tetap ada selama masih memungkinkan. Periksa dahulu, lalu konfirmasi lagi.",
      itemChanged:
        "Belum ada yang dipindahkan, karena seseorang mengubah sebuah item kerja sementara itu. Anda melihat keadaan terbaru, dan pilihan Anda tetap ada selama masih memungkinkan. Periksa dahulu, lalu konfirmasi lagi.",
      undecided:
        "Belum ada yang dipindahkan, karena masih ada yang perlu diputuskan. Pilihan Anda yang lain tetap ada.",
      hiddenField:
        "Tidak ada yang dipindahkan. Daftar itu memerlukan nilai di bidang yang tidak dapat Anda lihat. Minta orang yang mengelola daftar itu untuk menambahkan nilai bawaan, atau pilih daftar lain.",
      hiddenSubItems:
        "Ini tidak dapat dipindahkan ke proyek lain, karena subitem yang tidak dapat Anda lihat harus ikut. Minta orang yang dapat melihatnya untuk memindahkan, atau pilih daftar di proyek yang sama.",
      effectMismatch:
        "Belum ada yang dipindahkan, karena status pengganti harus dihitung dalam laporan seperti status sebelumnya. Hanya orang yang mengelola alur kerja di ruang kerja ini yang dapat memilih yang lain. Pilih salah satu status yang ditawarkan, atau minta mereka melakukan pemindahan ini.",
      replacementGone:
        "Belum ada yang dipindahkan, karena status atau jenis yang dipilih sudah tidak tersedia. Pilihan Anda yang lain tetap ada. Periksa dahulu, lalu konfirmasi lagi.",
      destinationForbidden:
        "Tidak ada yang dipindahkan, karena Anda tidak dapat lagi membuat item kerja di daftar yang dipilih. Pilih yang lain, atau minta bantuan orang yang mengelola proyeknya.",
      originForbidden:
        "Tidak ada yang dipindahkan, karena Anda tidak dapat memindahkan setiap item kerja dari daftarnya sekarang. Minta bantuan orang yang mengelola proyeknya.",
      partForbidden:
        "Tidak ada yang dipindahkan, karena Anda tidak dapat memindahkan salah satu subitem yang ikut, atau tidak dapat mengisi bidang yang diwajibkan daftar itu. Minta bantuan orang yang mengelola proyeknya.",
      gone: "Tidak ada yang dipindahkan, karena sebuah item kerja atau daftar itu tidak lagi tersedia bagi Anda. Anda melihat keadaan terbaru. Periksa dahulu, lalu konfirmasi lagi.",
      archived:
        "Tidak ada yang dipindahkan, karena proyek yang sekarang atau yang baru diarsipkan. Pengarsipannya harus dibatalkan dahulu.",
      itemArchived:
        "Tidak ada yang dipindahkan, karena sebuah item kerja atau induknya diarsipkan. Induk yang diarsipkan menahan subitemnya di dalam proyek. Kembalikan dahulu dari arsip, atau pilih daftar di proyek yang sama.",
      withoutWorkflow:
        "Daftar itu tidak memiliki alur kerja, jadi tidak dapat berisi item kerja. Pilih daftar lain, atau pilih dahulu alur kerja untuknya.",
      sameList: "Daftar itu sudah berisi salah satu item kerja. Pilih yang lain.",
    },
    done: {
      one: (key: string, list: string) => `${key} sekarang ada di ${list}.`,
      renamed: (formerKey: string, key: string, list: string) =>
        `${formerKey} sekarang menjadi ${key} di ${list}. Kunci sebelumnya tetap mengarah ke item kerja ini.`,
      hidden: (formerKey: string) =>
        `${formerKey} sudah dipindahkan. Anda tidak dapat melihatnya di sana.`,
      many: (count: number, list: string) => `${count} item kerja sekarang ada di ${list}.`,
      subItems: (count: number) => `${count} subitem ikut pindah.`,
      unnamedList: "daftar yang dipilih",
    },
    selection: {
      title: "Item kerja yang dipilih",
      choose: (item: string) => `Pilih ${item}`,
      choosePage: "Pilih semua yang sudah dimuat",
      count: (count: number) =>
        count === 0 ? "Belum ada item kerja yang dipilih" : `${count} item kerja dipilih`,
      full: (most: number) => `Anda dapat memilih paling banyak ${most} sekaligus.`,
      clear: "Kosongkan pilihan",
      gone: (keys: string) => `Tidak lagi tersedia, jadi tidak lagi dipilih: ${keys}.`,
    },
  },
});
