/** The Trash of a workspace: what was deleted, how it comes back and how long it is kept. */
export const trashMessages = defineMessages({
  en: {
    title: "Trash",
    detail: (workspace: string) =>
      `What was deleted in ${workspace}, as far as you may restore it or delete it for good.`,
    listTitle: "Deleted items",
    empty: "There is nothing in the Trash that you may restore or delete for good.",
    in: (project: string) => `From ${project}`,
    inClosedProject: "From a project you cannot open",
    deleted: (date: string, person: string) => `Deleted on ${date} by ${person}`,
    deletedByNobody: (date: string) => `Deleted on ${date} by somebody who has no account any more`,
    purgedOn: (date: string) => `Is deleted for good on ${date}`,
    purgedSoon: "Is deleted for good at the next cleanup",
    notRestorable:
      "You cannot restore this at the moment. Either you lack permission for it, or its project is in the Trash too and has to be restored first.",
    notRestorableWorkItem:
      "You cannot restore this at the moment. You lack a permission for it, or for a sub-item that went with it.",
    outcomes: {
      restored: (name: string) => `${name} is restored.`,
      purged: (name: string) => `${name} is deleted for good.`,
      gone: (name: string) =>
        `${name} is no longer in the Trash. Somebody restored it or deleted it for good, or its time was over.`,
      open: (name: string) => `Open ${name}`,
    },
    restore: {
      submit: "Restore",
      title: (name: string) => `Restore ${name} to another place`,
      parentUnavailable:
        "It was not restored, because what it was in is in the Trash too or gone. Choose another place in the project.",
      parentClosed:
        "It was not restored, because what it was in is closed to you now or gone. Choose another place in the project.",
      parentForbidden:
        "It was not restored, because you may not put it back where it was. Choose another place in the project.",
      sharingNeeded:
        "When other people could open the page there than before, only somebody who may share it can restore it there.",
      place: "Restore to",
      placeUnavailable: "This place is gone or closed to you now. Choose another one.",
      placeForbidden: "You may not restore it to this place. Choose another one.",
      listUnavailable:
        "It was not restored. A work item returns only to its own list, and that list, or the list of a sub-item that went with it, is in the Trash too. Restore the list first, or the folder or project that it went with.",
      workItemForbidden:
        "It was not restored. You need the permission to delete and to create work items in its list.",
      noPlace:
        "There is no place in the project that you may restore it to now. If the project is in the Trash too, restore it first. If it is archived, it has to be unarchived first.",
      submitHere: "Restore here",
      submitting: "Restoring",
    },
    purge: {
      submit: "Delete for good",
      question: {
        project: (name: string) =>
          `Delete the project ${name} for good? All its folders, lists and pages go with it, also those that were deleted earlier and those that you cannot see. Nothing can bring them back.`,
        folder: (name: string) =>
          `Delete the folder ${name} for good? Everything in it goes with it, also what was deleted there earlier and what you cannot see. Nothing can bring it back.`,
        list: (name: string) =>
          `Delete the list ${name} for good? Everything in it goes with it. Nothing can bring it back.`,
        work_item: (name: string) =>
          `Delete ${name} for good? The sub-items that went to the Trash with it go too, with their values and history. Nothing can bring them back. Sub-items that were deleted separately stay in the Trash.`,
        page: (name: string) =>
          `Delete the page ${name} for good? All pages below it go with it, also those that you cannot see. Nothing can bring them back.`,
      },
    },
    retention: {
      title: "How long deleted items are kept",
      loading: "Loading how long deleted items are kept",
      current: (days: number) =>
        days === 1
          ? "This workspace keeps deleted items for 1 day. After that they are deleted for good."
          : `This workspace keeps deleted items for ${days} days. After that they are deleted for good.`,
      notPermitted:
        "Only those who may delete permanently from the Trash in the whole workspace can change this.",
      days: "Days",
      invalid: (least: number, most: number) => `Enter a whole number from ${least} to ${most}.`,
      warning:
        "A change also counts for what is in the Trash now. With a shorter period, whatever has been there for longer is deleted for good at the next cleanup.",
      submit: "Save",
      submitting: "Saving",
      saved: "The period is saved.",
    },
  },
  id: {
    title: "Sampah",
    detail: (workspace: string) =>
      `Yang sudah dihapus di ${workspace}, sejauh Anda boleh memulihkannya atau menghapusnya secara permanen.`,
    listTitle: "Yang sudah dihapus",
    empty: "Tidak ada apa pun di Sampah yang boleh Anda pulihkan atau hapus secara permanen.",
    in: (project: string) => `Dari ${project}`,
    inClosedProject: "Dari proyek yang tidak dapat Anda buka",
    deleted: (date: string, person: string) => `Dihapus pada ${date} oleh ${person}`,
    deletedByNobody: (date: string) =>
      `Dihapus pada ${date} oleh seseorang yang sudah tidak memiliki akun`,
    purgedOn: (date: string) => `Dihapus secara permanen pada ${date}`,
    purgedSoon: "Dihapus secara permanen pada pembersihan berikutnya",
    notRestorable:
      "Anda tidak dapat memulihkan ini saat ini. Mungkin Anda tidak memiliki izin, atau proyeknya juga ada di Sampah dan harus dipulihkan dahulu.",
    notRestorableWorkItem:
      "Anda tidak dapat memulihkan ini saat ini. Anda tidak memiliki izin untuk item ini atau untuk subitem yang ikut dihapus bersamanya.",
    outcomes: {
      restored: (name: string) => `${name} sudah dipulihkan.`,
      purged: (name: string) => `${name} sudah dihapus secara permanen.`,
      gone: (name: string) =>
        `${name} sudah tidak ada di Sampah. Seseorang memulihkannya atau menghapusnya secara permanen, atau waktunya sudah habis.`,
      open: (name: string) => `Buka ${name}`,
    },
    restore: {
      submit: "Pulihkan",
      title: (name: string) => `Pulihkan ${name} ke tempat lain`,
      parentUnavailable:
        "Ini belum dipulihkan, karena tempat asalnya juga ada di Sampah atau sudah tidak ada. Pilih tempat lain di proyeknya.",
      parentClosed:
        "Ini belum dipulihkan, karena tempat asalnya sekarang tertutup bagi Anda atau sudah tidak ada. Pilih tempat lain di proyeknya.",
      parentForbidden:
        "Ini belum dipulihkan, karena Anda tidak boleh mengembalikannya ke tempat semula. Pilih tempat lain di proyeknya.",
      sharingNeeded:
        "Jika orang yang dapat membuka halaman itu di sana berbeda dari sebelumnya, hanya orang yang boleh membagikannya yang dapat memulihkannya ke sana.",
      place: "Pulihkan ke",
      placeUnavailable:
        "Tempat ini sekarang sudah tidak ada atau tertutup bagi Anda. Pilih tempat lain.",
      placeForbidden: "Anda tidak boleh memulihkannya ke tempat ini. Pilih tempat lain.",
      listUnavailable:
        "Ini belum dipulihkan. Item kerja hanya dapat kembali ke daftarnya sendiri, dan daftar itu, atau daftar subitem yang ikut dihapus bersamanya, juga ada di Sampah. Pulihkan dahulu daftar itu, atau folder atau proyek yang dihapus bersamanya.",
      workItemForbidden:
        "Ini belum dipulihkan. Anda memerlukan izin untuk menghapus dan membuat item kerja di daftarnya.",
      noPlace:
        "Saat ini tidak ada tempat di proyeknya yang boleh Anda pilih. Jika proyeknya juga ada di Sampah, pulihkan proyek itu dahulu. Jika proyeknya diarsipkan, pengarsipannya harus dibatalkan dahulu.",
      submitHere: "Pulihkan di sini",
      submitting: "Memulihkan",
    },
    purge: {
      submit: "Hapus permanen",
      question: {
        project: (name: string) =>
          `Hapus proyek ${name} secara permanen? Semua folder, daftar, dan halamannya ikut terhapus, juga yang sudah dihapus sebelumnya dan yang tidak dapat Anda lihat. Tidak ada cara untuk mengembalikannya.`,
        folder: (name: string) =>
          `Hapus folder ${name} secara permanen? Semua isinya ikut terhapus, juga yang sudah dihapus sebelumnya dan yang tidak dapat Anda lihat. Tidak ada cara untuk mengembalikannya.`,
        list: (name: string) =>
          `Hapus daftar ${name} secara permanen? Semua isinya ikut terhapus. Tidak ada cara untuk mengembalikannya.`,
        work_item: (name: string) =>
          `Hapus ${name} secara permanen? Subitem yang masuk ke Sampah bersamanya ikut terhapus, beserta nilai dan riwayatnya. Tidak ada cara untuk mengembalikannya. Subitem yang dihapus secara terpisah tetap ada di Sampah.`,
        page: (name: string) =>
          `Hapus halaman ${name} secara permanen? Semua halaman di bawahnya ikut terhapus, juga yang tidak dapat Anda lihat. Tidak ada cara untuk mengembalikannya.`,
      },
    },
    retention: {
      title: "Berapa lama yang dihapus disimpan",
      loading: "Memuat berapa lama yang dihapus disimpan",
      current: (days: number) =>
        `Ruang kerja ini menyimpan yang dihapus selama ${days} hari. Setelah itu semuanya dihapus secara permanen.`,
      notPermitted:
        "Hanya orang yang boleh menghapus permanen dari Sampah di seluruh ruang kerja yang dapat mengubahnya.",
      days: "Hari",
      invalid: (least: number, most: number) =>
        `Masukkan bilangan bulat dari ${least} sampai ${most}.`,
      warning:
        "Perubahan juga berlaku untuk yang ada di Sampah sekarang. Dengan waktu yang lebih singkat, apa pun yang sudah lebih lama di sana dihapus secara permanen pada pembersihan berikutnya.",
      submit: "Simpan",
      submitting: "Menyimpan",
      saved: "Waktunya sudah disimpan.",
    },
  },
});
