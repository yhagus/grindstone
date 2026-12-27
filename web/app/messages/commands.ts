/** The list of commands and the help for the keyboard. */
export const commandMessages = defineMessages({
  en: {
    title: "Commands",
    open: "Open commands",
    search: "Search commands",
    groups: { goTo: "Go to", actions: "Actions", workspaces: "Workspaces" },
    current: "Current",
    found: (count: number) => (count === 1 ? "1 command" : `${count} commands`),
    nothing: (query: string) => `No command matches “${query}”.`,
    loadingWorkspaces: "Loading your workspaces",
    workspacesFailed: "Your workspaces could not be loaded.",
    checking: "Checking your access",
    refused: (name: string) =>
      `“${name}” is no longer available to you, because your access has changed.`,
    toggleSidebar: "Show or hide the sidebar",
    switchTo: (workspace: string) => `Switch to ${workspace}`,
    shortcuts: {
      title: "Keyboard shortcuts",
      detail: "A single key does nothing while you type.",
      off: "Single-key shortcuts are off. You can turn them on in the preferences.",
    },
  },
  id: {
    title: "Perintah",
    open: "Buka perintah",
    search: "Cari perintah",
    groups: { goTo: "Buka", actions: "Tindakan", workspaces: "Ruang Kerja" },
    current: "Saat ini",
    found: (count: number) => `${count} perintah`,
    nothing: (query: string) => `Tidak ada perintah yang cocok dengan “${query}”.`,
    loadingWorkspaces: "Memuat ruang kerja Anda",
    workspacesFailed: "Ruang kerja Anda tidak dapat dimuat.",
    checking: "Memeriksa akses Anda",
    refused: (name: string) =>
      `“${name}” tidak tersedia lagi untuk Anda, karena akses Anda sudah berubah.`,
    toggleSidebar: "Tampilkan atau sembunyikan bilah sisi",
    switchTo: (workspace: string) => `Beralih ke ${workspace}`,
    shortcuts: {
      title: "Pintasan papan tombol",
      detail: "Pintasan satu tombol tidak berjalan saat Anda mengetik.",
      off: "Pintasan satu tombol sedang nonaktif. Anda dapat mengaktifkannya di preferensi.",
    },
  },
});
