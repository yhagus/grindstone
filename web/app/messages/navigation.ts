/** The frame around the pages of both dashboards. The names of the screens are in their registries. */
export const navigationMessages = defineMessages({
  en: {
    sections: { staff: "Staff navigation", administrator: "Administration" },
    frequent: "Frequent destinations",
    breadcrumbs: "Breadcrumbs",
    menu: "Menu",
    create: "Create",
    /** Read out before the name of the user. */
    account: "Account:",
    sidebar: "Sidebar",
    width: "Sidebar width",
    narrower: "Narrower sidebar",
    wider: "Wider sidebar",
    search: {
      label: "Search navigation",
      results: "Search results",
      found: (count: number) => (count === 1 ? "1 result" : `${count} results`),
      nothing: (query: string) => `Nothing matches “${query}”.`,
    },
    favorites: {
      title: "Favorites",
      add: (name: string) => `Add ${name} to favorites`,
      remove: (name: string) => `Remove ${name} from favorites`,
      pin: "Add to favorites",
      unpin: "Remove from favorites",
      empty:
        "No favorites yet. Press the star beside a screen in the sidebar to add it, or use the menu beside a project, folder or list.",
    },
    customize: {
      title: "Customize sidebar",
      detail:
        "This changes only your sidebar of this workspace. The search still finds hidden sections.",
      hiddenCount: (count: number) => `${count} hidden`,
      sections: "Sections",
      hide: "Hide",
      hideSection: (name: string) => `Hide ${name}`,
      show: "Show",
      showSection: (name: string) => `Show ${name}`,
      remove: "Remove",
      moveUp: (name: string) => `Move ${name} up`,
      moveDown: (name: string) => `Move ${name} down`,
      moved: (name: string, place: number, count: number) => `${name} is now ${place} of ${count}.`,
    },
  },
  id: {
    sections: { staff: "Navigasi Staf", administrator: "Administrasi" },
    frequent: "Tujuan yang sering dibuka",
    breadcrumbs: "Jejak halaman",
    menu: "Menu",
    create: "Buat",
    account: "Akun:",
    sidebar: "Bilah sisi",
    width: "Lebar bilah sisi",
    narrower: "Persempit bilah sisi",
    wider: "Perlebar bilah sisi",
    search: {
      label: "Cari navigasi",
      results: "Hasil pencarian",
      found: (count: number) => `${count} hasil`,
      nothing: (query: string) => `Tidak ada yang cocok dengan “${query}”.`,
    },
    favorites: {
      title: "Favorit",
      add: (name: string) => `Tambahkan ${name} ke favorit`,
      remove: (name: string) => `Hapus ${name} dari favorit`,
      pin: "Tambahkan ke favorit",
      unpin: "Hapus dari favorit",
      empty:
        "Belum ada favorit. Tekan bintang di samping sebuah layar di bilah sisi untuk menambahkannya, atau gunakan menu di samping proyek, folder, atau daftar.",
    },
    customize: {
      title: "Atur bilah sisi",
      detail:
        "Ini hanya mengubah bilah sisi Anda di ruang kerja ini. Pencarian tetap menemukan bagian yang disembunyikan.",
      hiddenCount: (count: number) => `${count} disembunyikan`,
      sections: "Bagian",
      hide: "Sembunyikan",
      hideSection: (name: string) => `Sembunyikan ${name}`,
      show: "Tampilkan",
      showSection: (name: string) => `Tampilkan ${name}`,
      remove: "Hapus",
      moveUp: (name: string) => `Naikkan ${name}`,
      moveDown: (name: string) => `Turunkan ${name}`,
      moved: (name: string, place: number, count: number) =>
        `${name} sekarang ke-${place} dari ${count}.`,
    },
  },
});
