/** Closing a cycle and transferring its unfinished work. */
export const cycleClosureMessages = defineMessages({
  en: {
    hidden: "Unfinished work items that you may not view are transferred too.",
    loading: "Loading the later cycles",
    destination: "Transfer unfinished work to",
    choose: "Choose",
    none: "No cycle, leave it as it is",
    option: (name: string, period: string, state: string) => `${name} (${period}, ${state})`,
    missing: "Choose what happens to the unfinished work.",
    noOther: "This project has no later cycle that could take the unfinished work.",
    plan: "Plan a cycle first",
    close: {
      open: "Close cycle",
      unfinished: (count: number) => {
        if (count === 0) return "None of the work items that you may view is unfinished.";
        return count === 1
          ? "1 work item that you may view is unfinished."
          : `${count} work items that you may view are unfinished.`;
      },
      title: (name: string) => `Close ${name}?`,
      detail:
        "You cannot undo this. The results are recorded as they are now, and later changes to the work items do not change them.",
      later: "You can also transfer the unfinished work later, but only once.",
      submit: "Close cycle",
      submitting: "Closing the cycle",
    },
    transfer: {
      open: "Transfer unfinished work",
      unfinished: (count: number) => {
        if (count === 0) {
          return "None of the work items that you may view was unfinished at the closure.";
        }
        return count === 1
          ? "1 work item that you may view was unfinished at the closure."
          : `${count} work items that you may view were unfinished at the closure.`;
      },
      title: (name: string) => `Transfer the unfinished work of ${name}`,
      detail:
        "What was unfinished at the closure and still is goes to one later cycle. You can do this only once, and the results of this cycle stay as they are.",
      submit: "Transfer",
      submitting: "Transferring",
    },
    outcome: {
      closed: (name: string) => `${name} is closed.`,
      transferred: (count: number, cycle: string) => {
        if (count === 0) return `No work item moved to ${cycle}.`;
        return count === 1
          ? `1 work item moved to ${cycle}.`
          : `${count} work items moved to ${cycle}.`;
      },
      otherCycle: "another cycle",
      hidden: (count: number) => `You may not view ${count} of them.`,
      skipped: (count: number) =>
        count === 1
          ? "1 work item stayed behind, because it is finished by now, archived, in the Trash, in another project or in another active cycle."
          : `${count} work items stayed behind, because they are finished by now, archived, in the Trash, in another project or in another active cycle.`,
      notTransferred: "The unfinished work was not transferred. You can still do that.",
    },
  },
  id: {
    hidden: "Item kerja belum selesai yang tidak dapat Anda lihat juga ikut dipindahkan.",
    loading: "Memuat siklus berikutnya",
    destination: "Pindahkan pekerjaan yang belum selesai ke",
    choose: "Pilih",
    none: "Tidak ke siklus mana pun, biarkan apa adanya",
    option: (name: string, period: string, state: string) => `${name} (${period}, ${state})`,
    missing: "Pilih apa yang terjadi dengan pekerjaan yang belum selesai.",
    noOther:
      "Proyek ini tidak memiliki siklus berikutnya yang dapat menerima pekerjaan yang belum selesai.",
    plan: "Rencanakan siklus dahulu",
    close: {
      open: "Tutup siklus",
      unfinished: (count: number) =>
        count === 0
          ? "Semua item kerja yang dapat Anda lihat sudah selesai atau dibatalkan."
          : `${count} item kerja yang dapat Anda lihat belum selesai.`,
      title: (name: string) => `Tutup ${name}?`,
      detail:
        "Ini tidak dapat Anda urungkan. Hasilnya dicatat seperti keadaannya sekarang, dan perubahan item kerja sesudahnya tidak mengubahnya.",
      later:
        "Anda juga dapat memindahkan pekerjaan yang belum selesai nanti, tetapi hanya satu kali.",
      submit: "Tutup siklus",
      submitting: "Menutup siklus",
    },
    transfer: {
      open: "Pindahkan pekerjaan yang belum selesai",
      unfinished: (count: number) =>
        count === 0
          ? "Semua item kerja yang dapat Anda lihat sudah selesai atau dibatalkan saat penutupan."
          : `${count} item kerja yang dapat Anda lihat belum selesai saat penutupan.`,
      title: (name: string) => `Pindahkan pekerjaan ${name} yang belum selesai`,
      detail:
        "Pekerjaan yang belum selesai saat penutupan dan sampai sekarang dipindahkan ke satu siklus berikutnya. Ini hanya dapat dilakukan satu kali, dan hasil siklus ini tetap apa adanya.",
      submit: "Pindahkan",
      submitting: "Memindahkan",
    },
    outcome: {
      closed: (name: string) => `${name} sudah ditutup.`,
      transferred: (count: number, cycle: string) =>
        count === 0
          ? `Tidak ada item kerja yang dipindahkan ke ${cycle}.`
          : `${count} item kerja dipindahkan ke ${cycle}.`,
      otherCycle: "siklus lain",
      hidden: (count: number) => `${count} di antaranya tidak dapat Anda lihat.`,
      skipped: (count: number) =>
        `${count} item kerja tidak ikut dipindahkan, karena sudah selesai, diarsipkan, ada di Sampah, di proyek lain, atau di siklus aktif lain.`,
      notTransferred:
        "Pekerjaan yang belum selesai tidak dipindahkan. Anda masih dapat melakukannya.",
    },
  },
});
