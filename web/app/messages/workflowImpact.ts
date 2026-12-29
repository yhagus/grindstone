function countInEnglish(count: number, one: string, many: string): string {
  return `${count} ${count === 1 ? one : many}`;
}

/** What a change of a workflow, or of the choice of one, touches, and the replacements for its statuses. */
export const workflowImpactMessages = defineMessages({
  en: {
    impact: {
      title: "What this changes",
      loading: "Checking what this changes",
      projects: (count: number) => countInEnglish(count, "project affected", "projects affected"),
      lists: (count: number) => countInEnglish(count, "list affected", "lists affected"),
      noLists: "No list uses this workflow.",
      /** `count` things of the kind that the title of the group names. */
      hidden: (count: number) => `${count} that you cannot open or that are in the Trash`,
      statuses: (count: number) => countInEnglish(count, "status goes", "statuses go"),
      items: (count: number) =>
        count === 0 ? "No work items" : countInEnglish(count, "work item", "work items"),
      itemsEverywhere:
        "The numbers include work items that you cannot open and those in the Trash.",
      transitions: (count: number) => countInEnglish(count, "transition ends", "transitions end"),
      noTransitions: "No transition ends.",
      losingRoles: (roles: string) => `Roles that lose it: ${roles}`,
      noRole: "No role has it.",
      rolesHidden: "You do not have permission to see which roles lose these transitions.",
      automationRules: (count: number) =>
        countInEnglish(
          count,
          "automation rule names these statuses",
          "automation rules name these statuses",
        ),
      hiddenAutomationRules: (count: number) => `${count} that you may not see`,
      automationRulesStop:
        "These rules do nothing any more until somebody repairs them. They never move on to another status by themselves.",
      automationRulesMiss:
        "These rules wait for or look at statuses that the affected lists no longer have, so they no longer work as intended there.",
    },
    replacements: {
      title: "Replacements",
      detail:
        "Work items are in statuses that go. Choose where they move. The replacement gets neither the transitions of the former status nor the permissions for them. The history of the work items keeps the former names.",
      unneeded: "No work items are in statuses that go, so no replacement is needed.",
      all: "The same replacement for all",
      status: (status: string, items: string) => `Replacement for ${status} (${items})`,
      choose: "Choose a status",
      withheld: (statuses: string) =>
        `Not offered, because reports count them differently: ${statuses}. Only somebody who manages workflows may choose one of these.`,
      nonePermitted:
        "You may not choose any of the statuses, because reports count all of them differently. Ask somebody who manages the workflows of this workspace to make this change.",
      missing: (count: number) =>
        count === 1
          ? "1 status still needs a replacement."
          : `${count} statuses still need a replacement.`,
      complete: "Every status with work items has a replacement.",
    },
    choice: {
      gone: "The chosen workflow no longer exists. Choose another one.",
      withoutWorkflow:
        "This cannot be saved. Work items here need a status, so their lists cannot end without a workflow. Choose a workflow instead.",
      withoutStatuses:
        "This cannot be saved. Work items here need a status, and the chosen workflow has none. Add statuses to it first, or choose another workflow.",
      unknownDefault:
        "This cannot be saved here. Work items need a replacement for their status, but you may not see the default workflow of the project. Ask somebody who can open the project.",
    },
    refusals: {
      impactChanged:
        "Nothing is saved yet, because what this touches has changed in the meantime. The impact is now up to date, and your choices stay where they are still possible. Check them, then confirm again.",
      replacementRequired:
        "Nothing is saved yet, because work items are in a status without a replacement. The impact is now up to date. Choose the missing replacements, then confirm again.",
      effectMismatch:
        "Nothing is saved yet, because a replacement has to count in reports as the former status does. Only somebody who manages workflows may choose another one. The impact is now up to date, and your other choices are still there. Check them, then confirm again.",
      replacementGone:
        "Nothing is saved yet, because a chosen status is no longer available. The impact is now up to date, and your other choices are still there. Check them, then confirm again.",
    },
    retirement: {
      title: "Remove statuses",
      detail:
        "You see what a removal touches before anything is saved, and choose where the work items go.",
      start: "Choose statuses to remove",
      remove: "Remove",
      choose: "Statuses to remove",
      showImpact: "Show what this changes",
      confirmTitle: (statuses: string) => `Remove ${statuses}`,
      unsavedEdits:
        "Unsaved changes to these statuses and to the requirements of their transitions go too. All others stay.",
      noneStays:
        "Work items are in these statuses, so at least one other status has to stay. Choose fewer statuses.",
      submit: (count: number) => (count === 1 ? "Remove the status" : `Remove ${count} statuses`),
      submitting: "Removing",
      changeChoice: "Choose other statuses",
      done: (statuses: string) => `Removed: ${statuses}.`,
      refreshed:
        "This workflow has changed, so the impact is loaded again. Your choices stay where they are still possible. Check them before you confirm.",
      changedMeanwhile:
        "Nothing is removed yet, because somebody changed this workflow in the meantime. The page now shows the current workflow and impact. Your choices stay where they are still possible. Check them, then confirm again.",
    },
  },
  id: {
    impact: {
      title: "Yang berubah",
      loading: "Memeriksa apa yang berubah",
      projects: (count: number) => `${count} proyek terdampak`,
      lists: (count: number) => `${count} daftar terdampak`,
      noLists: "Tidak ada daftar yang memakai alur kerja ini.",
      hidden: (count: number) => `${count} yang tidak dapat Anda buka atau yang ada di Sampah`,
      statuses: (count: number) => `${count} status hilang`,
      items: (count: number) => (count === 0 ? "Tidak ada item kerja" : `${count} item kerja`),
      itemsEverywhere:
        "Jumlahnya mencakup item kerja yang tidak dapat Anda buka dan yang ada di Sampah.",
      transitions: (count: number) => `${count} transisi berakhir`,
      noTransitions: "Tidak ada transisi yang berakhir.",
      losingRoles: (roles: string) => `Peran yang kehilangannya: ${roles}`,
      noRole: "Tidak ada peran yang memilikinya.",
      rolesHidden:
        "Anda tidak memiliki izin untuk melihat peran mana yang kehilangan transisi ini.",
      automationRules: (count: number) => `${count} aturan otomatisasi menyebut status ini`,
      hiddenAutomationRules: (count: number) => `${count} yang tidak dapat Anda lihat`,
      automationRulesStop:
        "Aturan ini tidak melakukan apa pun lagi sampai seseorang memperbaikinya. Aturan tidak pernah beralih sendiri ke status lain.",
      automationRulesMiss:
        "Aturan ini menunggu atau memeriksa status yang tidak lagi dimiliki daftar yang terdampak, sehingga di sana tidak lagi bekerja seperti yang dimaksudkan.",
    },
    replacements: {
      title: "Pengganti",
      detail:
        "Ada item kerja dalam status yang hilang. Pilih ke mana item itu pindah. Status pengganti tidak mendapat transisi status sebelumnya maupun izinnya. Riwayat item kerja tetap menyimpan nama sebelumnya.",
      unneeded: "Tidak ada item kerja dalam status yang hilang, jadi pengganti tidak diperlukan.",
      all: "Pengganti yang sama untuk semua",
      status: (status: string, items: string) => `Pengganti ${status} (${items})`,
      choose: "Pilih status",
      withheld: (statuses: string) =>
        `Tidak ditawarkan, karena laporan menghitungnya secara berbeda: ${statuses}. Hanya orang yang mengelola alur kerja yang dapat memilihnya.`,
      nonePermitted:
        "Anda tidak dapat memilih satu pun status, karena laporan menghitung semuanya secara berbeda. Minta orang yang mengelola alur kerja di ruang kerja ini untuk melakukan perubahan ini.",
      missing: (count: number) => `${count} status masih memerlukan pengganti.`,
      complete: "Setiap status yang berisi item kerja sudah memiliki pengganti.",
    },
    choice: {
      gone: "Alur kerja yang dipilih sudah tidak ada. Pilih yang lain.",
      withoutWorkflow:
        "Ini tidak dapat disimpan. Item kerja di sini memerlukan status, jadi daftarnya tidak boleh berakhir tanpa alur kerja. Pilih sebuah alur kerja.",
      withoutStatuses:
        "Ini tidak dapat disimpan. Item kerja di sini memerlukan status, sedangkan alur kerja yang dipilih tidak memilikinya. Tambahkan status di sana terlebih dahulu, atau pilih alur kerja lain.",
      unknownDefault:
        "Ini tidak dapat disimpan di sini. Status item kerja memerlukan pengganti, tetapi Anda tidak dapat melihat alur kerja bawaan proyek. Minta bantuan orang yang dapat membuka proyek itu.",
    },
    refusals: {
      impactChanged:
        "Belum ada yang disimpan, karena hal yang terdampak sudah berubah sementara itu. Dampaknya sekarang sudah diperbarui, dan pilihan Anda tetap ada selama masih memungkinkan. Periksa dahulu, lalu konfirmasi lagi.",
      replacementRequired:
        "Belum ada yang disimpan, karena ada item kerja dalam status tanpa pengganti. Dampaknya sekarang sudah diperbarui. Pilih pengganti yang belum ada, lalu konfirmasi lagi.",
      effectMismatch:
        "Belum ada yang disimpan, karena status pengganti harus dihitung dalam laporan seperti status sebelumnya. Hanya orang yang mengelola alur kerja yang dapat memilih yang lain. Dampaknya sekarang sudah diperbarui, dan pilihan Anda yang lain tetap ada. Periksa dahulu, lalu konfirmasi lagi.",
      replacementGone:
        "Belum ada yang disimpan, karena sebuah status yang dipilih sudah tidak tersedia. Dampaknya sekarang sudah diperbarui, dan pilihan Anda yang lain tetap ada. Periksa dahulu, lalu konfirmasi lagi.",
    },
    retirement: {
      title: "Hapus status",
      detail:
        "Anda melihat dampak penghapusan sebelum ada yang disimpan, dan memilih ke mana item kerjanya pindah.",
      start: "Pilih status yang akan dihapus",
      remove: "Hapus",
      choose: "Status yang akan dihapus",
      showImpact: "Tampilkan apa yang berubah",
      confirmTitle: (statuses: string) => `Hapus ${statuses}`,
      unsavedEdits:
        "Perubahan yang belum disimpan pada status ini dan pada syarat transisinya ikut hilang. Yang lain tetap ada.",
      noneStays:
        "Ada item kerja dalam status ini, jadi setidaknya satu status lain harus tetap ada. Pilih lebih sedikit status.",
      submit: (count: number) => (count === 1 ? "Hapus status ini" : `Hapus ${count} status`),
      submitting: "Menghapus",
      changeChoice: "Pilih status lain",
      done: (statuses: string) => `Sudah dihapus: ${statuses}.`,
      refreshed:
        "Alur kerja ini sudah berubah, jadi dampaknya dimuat lagi. Pilihan Anda tetap ada selama masih memungkinkan. Periksa dahulu sebelum mengonfirmasi.",
      changedMeanwhile:
        "Belum ada yang dihapus, karena seseorang sudah mengubah alur kerja ini sementara itu. Halaman sekarang menampilkan alur kerja dan dampak terbaru. Pilihan Anda tetap ada selama masih memungkinkan. Periksa dahulu, lalu konfirmasi lagi.",
    },
  },
});
