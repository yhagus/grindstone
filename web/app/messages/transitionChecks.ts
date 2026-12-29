/** The page that checks a transition with a work item that nobody stores. */
export const transitionCheckMessages = defineMessages({
  en: {
    page: "Check",
    open: "Check this transition",
    openInList: "Check a status change in this list",
    title: "Check a transition",
    titleOf: (workflow: string) => `Check a transition of ${workflow}`,
    detail: (workflow: string) =>
      `Describe a work item and see whether ${workflow} lets it change its status, and why.`,
    notStored:
      "Nothing you enter here is stored, and no work item changes. The result is no permit either: a real change is judged again at that moment.",
    tooFewStatuses: "A check needs two statuses, and this workflow has fewer.",
    transition: "Transition",
    list: "List",
    listHint: "Your permissions there count.",
    noList: "No list: your permissions in the whole workspace count",
    listGone: "A list that you cannot open",
    listLoading: "Loading the workflow of the list",
    listOther: "This list uses another workflow. Choose another list.",
    item: "The work item",
    itemDetail: "Only what this transition asks for is here.",
    itemUnknown: "Choose both statuses to see what the transition asks for.",
    anyValue: "Any value counts. Leave it empty to see what happens without one.",
    reviewLink: "Review link",
    reviewLinkHint: "The address has to start with http:// or https://. Nobody opens it.",
    relationships: "It has a relationship of this kind",
    hidden: (count: number) =>
      count === 1
        ? "This transition also requires a field you may not view. You cannot enter a value for it here, so it counts as missing. Somebody who may view the field has to check this transition."
        : `This transition also requires ${count} fields you may not view. You cannot enter values for them here, so they count as missing. Somebody who may view the fields has to check this transition.`,
    conditions: "Its relation to you",
    conditionsHint: "Some roles allow a transition only for such work items.",
    isCreatedByMe: "I created it",
    isAssignedToMe: "It is assigned to me",
    approval: {
      title: "Approval",
      detail:
        "Only a stored work item can have an approval. Choose one to count its approval as it is now. Everything else still comes from this page.",
      item: "Work item with the approval",
      none: "This check names no stored work item, so it counts no approval.",
    },
    children: {
      title: "Sub-items",
      none: "No sub-items.",
      name: "Title",
      status: "Status",
      item: (place: number) => `Sub-item ${place}`,
      add: "Add a sub-item",
      remove: "Remove",
      full: (most: number) => `A check takes at most ${most} sub-items.`,
    },
    submit: "Check",
    submitting: "Checking",
    result: "Result",
    announced: (outcome: string, missing: number) =>
      missing === 0
        ? `Result: ${outcome}.`
        : `Result: ${outcome}. Missing requirements: ${missing}.`,
    outdated: "Something changed since this check, so this result is outdated. Check again.",
    outdatedMark: "Outdated",
    confirmDetail:
      "The transition goes on only when you accept the unfinished sub-items. This checks again with your confirmation.",
    confirm: "Accept the unfinished sub-items and check again",
    statusGone:
      "Nothing was checked. A status that you chose no longer exists. Choose another one.",
    invalid: "Nothing was checked, because something you entered is too long.",
    gone: "Nothing was checked. The workflow, the list or the work item no longer exists, or you can no longer open it.",
  },
  id: {
    page: "Periksa",
    open: "Periksa transisi ini",
    openInList: "Periksa perubahan status di daftar ini",
    title: "Periksa transisi",
    titleOf: (workflow: string) => `Periksa transisi ${workflow}`,
    detail: (workflow: string) =>
      `Gambarkan sebuah item kerja dan lihat apakah ${workflow} membolehkan statusnya berubah, beserta alasannya.`,
    notStored:
      "Yang Anda masukkan di sini tidak disimpan, dan tidak ada item kerja yang berubah. Hasilnya juga bukan izin: perubahan yang sebenarnya dinilai lagi pada saat itu.",
    tooFewStatuses:
      "Pemeriksaan memerlukan dua status, dan alur kerja ini memiliki kurang dari itu.",
    transition: "Transisi",
    list: "Daftar",
    listHint: "Izin Anda di sana yang berlaku.",
    noList: "Tanpa daftar: izin Anda di seluruh ruang kerja yang berlaku",
    listGone: "Daftar yang tidak dapat Anda buka",
    listLoading: "Memuat alur kerja daftar",
    listOther: "Daftar ini memakai alur kerja lain. Pilih daftar lain.",
    item: "Item kerja",
    itemDetail: "Hanya yang diminta transisi ini yang ada di sini.",
    itemUnknown: "Pilih kedua status untuk melihat yang diminta transisinya.",
    anyValue: "Nilai apa pun berlaku. Biarkan kosong untuk melihat yang terjadi tanpanya.",
    reviewLink: "Tautan tinjauan",
    reviewLinkHint: "Alamatnya harus diawali http:// atau https://. Tidak ada yang membukanya.",
    relationships: "Item ini memiliki hubungan berjenis ini",
    hidden: (count: number) =>
      count === 1
        ? "Transisi ini juga mensyaratkan bidang yang tidak boleh Anda lihat. Anda tidak dapat memasukkan nilainya di sini, jadi bidang itu dianggap belum ada. Orang yang boleh melihat bidang itu harus memeriksa transisi ini."
        : `Transisi ini juga mensyaratkan ${count} bidang yang tidak boleh Anda lihat. Anda tidak dapat memasukkan nilainya di sini, jadi semuanya dianggap belum ada. Orang yang boleh melihat bidang itu harus memeriksa transisi ini.`,
    conditions: "Kaitannya dengan Anda",
    conditionsHint: "Sebagian peran mengizinkan transisi hanya untuk item kerja seperti itu.",
    isCreatedByMe: "Saya yang membuatnya",
    isAssignedToMe: "Ditugaskan kepada saya",
    approval: {
      title: "Persetujuan",
      detail:
        "Hanya item kerja yang tersimpan yang dapat memiliki persetujuan. Pilih satu agar persetujuannya yang sekarang dihitung. Selebihnya tetap berasal dari halaman ini.",
      item: "Item kerja yang memiliki persetujuan",
      none: "Pemeriksaan ini tidak menyebut item kerja yang tersimpan, jadi tidak ada persetujuan yang dihitung.",
    },
    children: {
      title: "Subitem",
      none: "Tidak ada subitem.",
      name: "Judul",
      status: "Status",
      item: (place: number) => `Subitem ${place}`,
      add: "Tambah subitem",
      remove: "Hapus",
      full: (most: number) => `Pemeriksaan menerima paling banyak ${most} subitem.`,
    },
    submit: "Periksa",
    submitting: "Memeriksa",
    result: "Hasil",
    announced: (outcome: string, missing: number) =>
      missing === 0
        ? `Hasil: ${outcome}.`
        : `Hasil: ${outcome}. Persyaratan yang belum ada: ${missing}.`,
    outdated:
      "Ada yang berubah sejak pemeriksaan ini, jadi hasil ini sudah usang. Periksa sekali lagi.",
    outdatedMark: "Usang",
    confirmDetail:
      "Transisi hanya berlanjut jika Anda menerima subitem yang belum selesai. Ini memeriksa lagi dengan konfirmasi Anda.",
    confirm: "Terima subitem yang belum selesai dan periksa lagi",
    statusGone:
      "Tidak ada yang diperiksa. Status yang Anda pilih sudah tidak ada. Pilih yang lain.",
    invalid: "Tidak ada yang diperiksa, karena sesuatu yang Anda masukkan terlalu panjang.",
    gone: "Tidak ada yang diperiksa. Alur kerja, daftar, atau item kerja itu sudah tidak ada, atau tidak dapat Anda buka lagi.",
  },
});
