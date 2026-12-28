function countInEnglish(count: number): string {
  return count === 1 ? "1 work item" : `${count} work items`;
}

/** Archiving work items, bringing them back and moving them to the Trash. */
export const workItemTaskMessages = defineMessages({
  en: {
    tasks: {
      archive: {
        open: "Archive",
        one: (key: string) => `Archive ${key}`,
        many: (count: number) => `Archive ${countInEnglish(count)}`,
        effect:
          "The sub-items at any depth go along. What is archived can still be read and found by its key, but it cannot change until somebody brings it back.",
        submitting: "Archiving",
        excluded: (keys: string) =>
          `Not included: ${keys}. Either you may not archive it, or it is archived already.`,
        doneOne: (item: string) =>
          `${item} is archived, with its sub-items. The lists show it under "Archived".`,
        doneMany: (count: number) =>
          `${countInEnglish(count)} archived, with the sub-items. The lists show them under "Archived".`,
      },
      unarchive: {
        open: "Bring back",
        one: (key: string) => `Bring ${key} back from the archive`,
        many: (count: number) => `Bring ${countInEnglish(count)} back from the archive`,
        effect:
          "The sub-items that were archived together with it come back too. What was archived separately stays in the archive.",
        submitting: "Bringing back",
        excluded: (keys: string) =>
          `Not included: ${keys}. Either you may not bring it back, or it is not archived.`,
        doneOne: (item: string) => `${item} is back from the archive.`,
        doneMany: (count: number) => `${countInEnglish(count)} back from the archive.`,
      },
      trash: {
        open: "Move to Trash",
        one: (key: string) => `Move ${key} to the Trash`,
        many: (count: number) => `Move ${countInEnglish(count)} to the Trash`,
        effect:
          "All sub-items at any depth go along, archived ones too. Nobody can open them until somebody restores them from the Trash.",
        submitting: "Moving to the Trash",
        excluded: (keys: string) => `Not included: ${keys}. You may not delete it.`,
        doneOne: (item: string) => `${item} is in the Trash, with its sub-items.`,
        doneMany: (count: number) => `${countInEnglish(count)} in the Trash, with the sub-items.`,
      },
    },
    nothingPossible: "You can do this with none of the chosen work items any more.",
    unsaved:
      "This work item has input that is not saved. Close this, then save or discard the input first.",
    unsavedOpen: (key: string) =>
      `${key}, which is open, has input that is not saved. Close this, then save or discard the input first.`,
    progress: (handled: number, all: number) => `${handled} of ${all} done`,
    failed: (count: number) => `This did not work for ${countInEnglish(count)}:`,
    stillChosen: "They are still chosen, so that you can try again.",
    changedMeanwhile:
      "Somebody changed it in the meantime. You see the current state. Check it, then try again.",
    forbidden: "You no longer have the permission for this.",
    goneBefore: (keys: string) =>
      `No longer there when it was their turn: ${keys}. They went along as sub-items, or somebody else deleted them or closed them to you.`,
    trash: {
      until: (date: string) =>
        `Until ${date}, everything that went along can be restored from the Trash together, by the current setting of this workspace. After that it is deleted for good.`,
      untilLoading: "Checking how long this can be restored",
      untilUnknown:
        "This can be restored from the Trash for a limited time. How long could not be loaded just now.",
      open: "Open the Trash",
    },
    archived: {
      title: (date: string) => `This work item was archived on ${date}`,
      detail:
        "It can be read, but not changed, until somebody brings it back. It is not on the way to deletion.",
    },
  },
  id: {
    tasks: {
      archive: {
        open: "Arsipkan",
        one: (key: string) => `Arsipkan ${key}`,
        many: (count: number) => `Arsipkan ${count} item kerja`,
        effect:
          "Subitem di semua tingkat ikut diarsipkan. Yang diarsipkan tetap dapat dibaca dan ditemukan dengan kuncinya, tetapi tidak dapat diubah sampai seseorang mengembalikannya.",
        submitting: "Mengarsipkan",
        excluded: (keys: string) =>
          `Tidak disertakan: ${keys}. Anda tidak dapat mengarsipkannya, atau item itu sudah diarsipkan.`,
        doneOne: (item: string) =>
          `${item} sudah diarsipkan bersama subitemnya. Daftar menampilkannya di bawah "Diarsipkan".`,
        doneMany: (count: number) =>
          `${count} item kerja sudah diarsipkan bersama subitemnya. Daftar menampilkannya di bawah "Diarsipkan".`,
      },
      unarchive: {
        open: "Kembalikan",
        one: (key: string) => `Kembalikan ${key} dari arsip`,
        many: (count: number) => `Kembalikan ${count} item kerja dari arsip`,
        effect:
          "Subitem yang diarsipkan bersamanya ikut kembali. Yang diarsipkan secara terpisah tetap di arsip.",
        submitting: "Mengembalikan",
        excluded: (keys: string) =>
          `Tidak disertakan: ${keys}. Anda tidak dapat mengembalikannya, atau item itu tidak diarsipkan.`,
        doneOne: (item: string) => `${item} sudah kembali dari arsip.`,
        doneMany: (count: number) => `${count} item kerja sudah kembali dari arsip.`,
      },
      trash: {
        open: "Pindahkan ke Sampah",
        one: (key: string) => `Pindahkan ${key} ke Sampah`,
        many: (count: number) => `Pindahkan ${count} item kerja ke Sampah`,
        effect:
          "Semua subitem di semua tingkat ikut dipindahkan, juga yang diarsipkan. Tidak ada yang dapat membukanya sampai seseorang memulihkannya dari Sampah.",
        submitting: "Memindahkan ke Sampah",
        excluded: (keys: string) => `Tidak disertakan: ${keys}. Anda tidak dapat menghapusnya.`,
        doneOne: (item: string) => `${item} ada di Sampah bersama subitemnya.`,
        doneMany: (count: number) => `${count} item kerja ada di Sampah bersama subitemnya.`,
      },
    },
    nothingPossible: "Anda tidak dapat lagi melakukan ini dengan item kerja mana pun yang dipilih.",
    unsaved:
      "Item kerja ini memiliki isian yang belum disimpan. Tutup ini, lalu simpan atau buang isian itu dahulu.",
    unsavedOpen: (key: string) =>
      `${key} yang sedang terbuka memiliki isian yang belum disimpan. Tutup ini, lalu simpan atau buang isian itu dahulu.`,
    progress: (handled: number, all: number) => `${handled} dari ${all} selesai`,
    failed: (count: number) => `Ini tidak berhasil untuk ${count} item kerja:`,
    stillChosen: "Semuanya masih dipilih, sehingga Anda dapat mencoba lagi.",
    changedMeanwhile:
      "Seseorang sudah mengubahnya sementara itu. Anda melihat keadaan terbarunya. Periksa dahulu, lalu coba lagi.",
    forbidden: "Anda tidak lagi memiliki izin untuk ini.",
    goneBefore: (keys: string) =>
      `Sudah tidak ada saat gilirannya: ${keys}. Item itu ikut sebagai subitem, atau orang lain menghapusnya atau menutupnya bagi Anda.`,
    trash: {
      until: (date: string) =>
        `Sampai ${date}, semua yang ikut dapat dipulihkan bersama dari Sampah, menurut pengaturan ruang kerja saat ini. Setelah itu semuanya dihapus secara permanen.`,
      untilLoading: "Memeriksa berapa lama ini dapat dipulihkan",
      untilUnknown:
        "Ini dapat dipulihkan dari Sampah selama waktu terbatas. Lamanya tidak dapat dimuat saat ini.",
      open: "Buka Sampah",
    },
    archived: {
      title: (date: string) => `Item kerja ini diarsipkan pada ${date}`,
      detail:
        "Item ini dapat dibaca, tetapi tidak dapat diubah, sampai seseorang mengembalikannya. Item ini tidak sedang menuju penghapusan.",
    },
  },
});
