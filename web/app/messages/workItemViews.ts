import type { ViewLayout } from "~/utils/savedViews";

const layouts = defineMessages<Record<ViewLayout, string>>({
  en: {
    list: "List",
    board: "Board",
    calendar: "Calendar",
    spreadsheet: "Spreadsheet",
    gantt: "Gantt",
    timeline: "Timeline",
  },
  id: {
    list: "Daftar",
    board: "Papan",
    calendar: "Kalender",
    spreadsheet: "Lembar kerja",
    gantt: "Gantt",
    timeline: "Linimasa",
  },
});

/** The saved views of work items: their tabs, and how they group and show the work items. */
export const workItemViewMessages = defineMessages({
  en: {
    tabs: "Views",
    all: "All",
    shared: "shared",
    changed: "not saved",
    loading: "Loading the views",
    layout: "Layout",
    layouts: layouts.en,
    actions: {
      /** Opens the menu of a view. */
      more: (name: string) => `Actions for the view ${name}`,
      create: "Save as view",
      arrange: "Arrange views",
      rename: "Rename",
      duplicate: "Duplicate",
      share: "Share",
      unshare: "Stop sharing",
      delete: "Delete",
    },
    name: "Name",
    visibility: { label: "Who finds the view", personal: "Only me", shared: "Everybody here" },
    sharedHint:
      "Everybody who can open this place finds a shared view. Each of them sees only the work items that they may view.",
    create: {
      title: "Save as a view",
      detail: "The view keeps the layout, filter, order, groups and properties that you see now.",
      submit: "Save view",
      submitting: "Saving view",
    },
    rename: { title: "Rename the view", submit: "Rename", submitting: "Renaming" },
    duplicate: {
      title: "Duplicate the view",
      detail: "The copy is yours alone. Changes of one do not affect the other.",
      submit: "Duplicate",
      submitting: "Duplicating",
      copyOf: (name: string) => `Copy of ${name}`,
    },
    unshare: {
      title: (name: string) => `Stop sharing ${name}?`,
      own: "Only you find the view after that.",
      others: (owner: string) => `Only ${owner} finds the view after that. You do not.`,
      published: "Its public link stops working for good.",
      submit: "Stop sharing",
      submitting: "Ending the sharing",
    },
    delete: {
      title: (name: string) => `Delete ${name}?`,
      personal: "The work items stay as they are. This cannot be undone.",
      shared:
        "Nobody finds the view after that. The work items stay as they are. This cannot be undone.",
      published: "Its public link stops working for good.",
      submit: "Delete view",
      submitting: "Deleting view",
    },
    arrange: {
      title: "Arrange views",
      detail: "The order is yours alone. You can also drag the tabs.",
      list: "Order of the views",
      failed: "The new order is not saved.",
    },
    unsaved: {
      noticePersonal: "You changed this view. The changes are not saved yet.",
      notice: "You changed this view for yourself. Nobody else sees that until you save it.",
      noticeReader: "You changed this view for yourself. You can save that as a view of your own.",
      outdated:
        "Somebody changed this view in the meantime, so your changes are not saved. You see the present view with your changes on top. Save them, or discard them to see the view as it is now.",
      save: "Save changes",
      saving: "Saving changes",
      saveAs: "Save as new view",
      discard: "Discard changes",
      saved: "The view is saved.",
      closesLink:
        "People without an account can read this view through its public link. You may not publish it, so its link closes when you save these changes. It opens again once the view is as it was. Somebody who may publish the view can make a new link.",
      linkClosed: "The view is saved, and its public link is closed now.",
      showAccess: "Show public access",
    },
    missing: {
      title: "This view is not available",
      detail:
        "It was deleted, or it is not shared with you. You see every work item here that you can open.",
      showAll: "Show all work items",
    },
    gone: (name: string) =>
      `${name} is no longer available to you. What it showed is still here. Save it as a view of your own to keep it.`,
    broken: {
      title: "Parts of this view no longer work for you",
      detail: (parts: string) =>
        `Something that the view uses was removed, or you may not view it: ${parts}. Change or remove what is marked. Everything else stays as it is.`,
      reader: "You may not change this view, but you can repair a copy of your own.",
      copy: "Repair a copy",
      parts: {
        filter: "filter",
        sorts: "order",
        groupBy: "groups",
        properties: "properties",
        links: "dependencies",
      },
    },
    refusals: {
      name: "Enter a name of up to 100 characters.",
      full: "This place already has 100 views. Delete one that nobody needs.",
      definition: "The view is not saved. Fix or remove what is marked first.",
      changed:
        "Somebody changed this view in the meantime, so nothing was saved. Your input is still here. Check the present view, then try again.",
      storedName: (name: string) => `Its name is now ${name}.`,
      ownerless:
        "The view stays shared, because its owner left the workspace. Duplicate it for a view of your own.",
      forbidden: "You may no longer change this view. You can duplicate it.",
    },
    groupBy: {
      title: "Group",
      summary: (field: string) => `Group: ${field}`,
      field: "Group by",
      none: "No groups",
      unavailable: "The work items cannot be grouped by this field. Choose another one.",
      hint: "A work item with several values is in each of their groups.",
      noValue: "No value",
      unnamed: "Name not available",
      count: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
      loading: "Loading the group",
      more: (name: string) => `Show more of ${name}`,
      refused:
        "The work items are not shown, because they cannot be grouped like this. What is marked above has to be changed.",
    },
    properties: {
      title: "Properties",
      summary: (count: number) => (count === 1 ? "Properties: 1" : `Properties: ${count}`),
      list: "Visible properties",
      standard: "The layout chooses the properties until you do.",
      empty: "Only the key and the title are visible.",
      add: "Add property",
      remove: (name: string) => `Hide ${name}`,
      reset: "Use the standard properties",
      unavailable: "This field is no longer available to you. Hide it.",
      value: (field: string, value: string) => `${field}: ${value}`,
    },
    rows: {
      item: "Work item",
      choice: "Choice",
      loading: "Loading more work items",
      more: "Show more work items",
      close: "Close",
      unsaved: "Your input is not saved yet. Save it, or discard it to close this.",
      gone: "This work item is no longer available to you.",
    },
    grid: {
      column: (name: string) => `Column ${name}`,
      moveLeft: "Move left",
      moveRight: "Move right",
      editTitle: (key: string) => `Edit the title of ${key}`,
      keys: "The arrow keys, Home, End, Page Up and Page Down move between the cells. Enter opens or edits, and F2 edits, also the title. Shift with the left or right arrow moves the column of a heading.",
    },
  },
  id: {
    tabs: "Tampilan",
    all: "Semua",
    shared: "dibagikan",
    changed: "belum disimpan",
    loading: "Memuat tampilan",
    layout: "Tata letak",
    layouts: layouts.id,
    actions: {
      more: (name: string) => `Tindakan untuk tampilan ${name}`,
      create: "Simpan sebagai tampilan",
      arrange: "Atur tampilan",
      rename: "Ubah nama",
      duplicate: "Duplikat",
      share: "Bagikan",
      unshare: "Berhenti membagikan",
      delete: "Hapus",
    },
    name: "Nama",
    visibility: {
      label: "Siapa yang menemukan tampilan ini",
      personal: "Hanya saya",
      shared: "Semua orang di sini",
    },
    sharedHint:
      "Semua orang yang dapat membuka tempat ini menemukan tampilan yang dibagikan. Masing-masing hanya melihat item kerja yang boleh mereka lihat.",
    create: {
      title: "Simpan sebagai tampilan",
      detail:
        "Tampilan ini menyimpan tata letak, filter, urutan, grup, dan properti yang Anda lihat sekarang.",
      submit: "Simpan tampilan",
      submitting: "Menyimpan tampilan",
    },
    rename: { title: "Ubah nama tampilan", submit: "Ubah nama", submitting: "Mengubah nama" },
    duplicate: {
      title: "Duplikat tampilan",
      detail: "Salinannya hanya milik Anda. Perubahan pada yang satu tidak memengaruhi yang lain.",
      submit: "Duplikat",
      submitting: "Menduplikat",
      copyOf: (name: string) => `Salinan ${name}`,
    },
    unshare: {
      title: (name: string) => `Berhenti membagikan ${name}?`,
      own: "Setelah itu hanya Anda yang menemukan tampilan ini.",
      others: (owner: string) =>
        `Setelah itu hanya ${owner} yang menemukan tampilan ini. Anda tidak.`,
      published: "Tautan publiknya berhenti berfungsi untuk seterusnya.",
      submit: "Berhenti membagikan",
      submitting: "Mengakhiri pembagian",
    },
    delete: {
      title: (name: string) => `Hapus ${name}?`,
      personal: "Item kerjanya tetap seperti semula. Tindakan ini tidak dapat dibatalkan.",
      shared:
        "Setelah itu tidak ada yang menemukan tampilan ini. Item kerjanya tetap seperti semula. Tindakan ini tidak dapat dibatalkan.",
      published: "Tautan publiknya berhenti berfungsi untuk seterusnya.",
      submit: "Hapus tampilan",
      submitting: "Menghapus tampilan",
    },
    arrange: {
      title: "Atur tampilan",
      detail: "Urutan ini hanya milik Anda. Anda juga dapat menyeret tab.",
      list: "Urutan tampilan",
      failed: "Urutan baru tidak disimpan.",
    },
    unsaved: {
      noticePersonal: "Anda mengubah tampilan ini. Perubahannya belum disimpan.",
      notice:
        "Anda mengubah tampilan ini untuk diri sendiri. Orang lain tidak melihatnya sebelum Anda menyimpannya.",
      noticeReader:
        "Anda mengubah tampilan ini untuk diri sendiri. Anda dapat menyimpannya sebagai tampilan milik Anda.",
      outdated:
        "Seseorang mengubah tampilan ini sementara itu, jadi perubahan Anda belum disimpan. Anda melihat tampilan terbaru dengan perubahan Anda di atasnya. Simpan perubahan itu, atau buang untuk melihat tampilan yang sekarang.",
      save: "Simpan perubahan",
      saving: "Menyimpan perubahan",
      saveAs: "Simpan sebagai tampilan baru",
      discard: "Buang perubahan",
      saved: "Tampilan sudah disimpan.",
      closesLink:
        "Orang tanpa akun dapat membaca tampilan ini melalui tautan publiknya. Anda tidak boleh menerbitkannya, jadi tautannya tertutup saat Anda menyimpan perubahan ini. Tautan terbuka lagi setelah tampilan kembali seperti semula. Orang yang boleh menerbitkan tampilan ini dapat membuat tautan baru.",
      linkClosed: "Tampilan sudah disimpan, dan tautan publiknya sekarang tertutup.",
      showAccess: "Tampilkan akses publik",
    },
    missing: {
      title: "Tampilan ini tidak tersedia",
      detail:
        "Tampilan ini sudah dihapus atau tidak dibagikan kepada Anda. Anda melihat semua item kerja di sini yang dapat Anda buka.",
      showAll: "Tampilkan semua item kerja",
    },
    gone: (name: string) =>
      `${name} tidak lagi tersedia untuk Anda. Isi yang ditampilkannya masih ada di sini. Simpan sebagai tampilan milik Anda untuk mempertahankannya.`,
    broken: {
      title: "Sebagian dari tampilan ini tidak lagi berfungsi untuk Anda",
      detail: (parts: string) =>
        `Sesuatu yang dipakai tampilan ini sudah dihapus, atau Anda tidak boleh melihatnya: ${parts}. Ubah atau hapus yang ditandai. Yang lain tetap seperti semula.`,
      reader:
        "Anda tidak boleh mengubah tampilan ini, tetapi Anda dapat memperbaiki salinan milik Anda.",
      copy: "Perbaiki salinan",
      parts: {
        filter: "filter",
        sorts: "urutan",
        groupBy: "grup",
        properties: "properti",
        links: "ketergantungan",
      },
    },
    refusals: {
      name: "Masukkan nama sepanjang paling banyak 100 karakter.",
      full: "Tempat ini sudah memiliki 100 tampilan. Hapus salah satu yang tidak diperlukan.",
      definition: "Tampilan ini tidak disimpan. Perbaiki atau hapus dahulu yang ditandai.",
      changed:
        "Seseorang mengubah tampilan ini sementara itu, jadi belum ada yang disimpan. Masukan Anda masih ada di sini. Periksa tampilan yang sekarang, lalu coba lagi.",
      storedName: (name: string) => `Namanya sekarang ${name}.`,
      ownerless:
        "Tampilan ini tetap dibagikan, karena pemiliknya sudah keluar dari ruang kerja. Duplikat tampilan ini untuk mendapatkan milik Anda sendiri.",
      forbidden: "Anda tidak lagi boleh mengubah tampilan ini. Anda dapat menduplikatnya.",
    },
    groupBy: {
      title: "Grup",
      summary: (field: string) => `Grup: ${field}`,
      field: "Kelompokkan menurut",
      none: "Tanpa grup",
      unavailable: "Item kerja tidak dapat dikelompokkan menurut bidang ini. Pilih bidang lain.",
      hint: "Item kerja dengan beberapa nilai ada di setiap grup nilainya.",
      noValue: "Tanpa nilai",
      unnamed: "Nama tidak tersedia",
      count: (count: number) => `${count} item kerja`,
      loading: "Memuat grup",
      more: (name: string) => `Tampilkan lebih banyak dari ${name}`,
      refused:
        "Item kerja tidak ditampilkan, karena tidak dapat dikelompokkan seperti ini. Ubah yang ditandai di atas.",
    },
    properties: {
      title: "Properti",
      summary: (count: number) => `Properti: ${count}`,
      list: "Properti yang terlihat",
      standard: "Tata letak memilih propertinya sampai Anda memilih sendiri.",
      empty: "Hanya kunci dan judul yang terlihat.",
      add: "Tambah properti",
      remove: (name: string) => `Sembunyikan ${name}`,
      reset: "Gunakan properti standar",
      unavailable: "Bidang ini tidak lagi tersedia untuk Anda. Sembunyikan bidang ini.",
      value: (field: string, value: string) => `${field}: ${value}`,
    },
    rows: {
      item: "Item kerja",
      choice: "Pilihan",
      loading: "Memuat item kerja lainnya",
      more: "Tampilkan item kerja lainnya",
      close: "Tutup",
      unsaved: "Isian Anda belum disimpan. Simpan atau buang dahulu untuk menutup ini.",
      gone: "Item kerja ini tidak lagi tersedia untuk Anda.",
    },
    grid: {
      column: (name: string) => `Kolom ${name}`,
      moveLeft: "Pindahkan ke kiri",
      moveRight: "Pindahkan ke kanan",
      editTitle: (key: string) => `Ubah judul ${key}`,
      keys: "Tombol panah, Home, End, Page Up, dan Page Down berpindah antarsel. Enter membuka atau mengubah, dan F2 mengubah, juga judul. Shift dengan panah kiri atau kanan memindahkan kolom dari judul kolomnya.",
    },
  },
});
