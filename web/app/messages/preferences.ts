/** The dialog with the preferences of the user. */
export const preferenceMessages = defineMessages({
  en: {
    title: "Preferences",
    accountDetail: "Your choices apply at once, on every device where you sign in.",
    deviceDetail: "Your choices apply at once and stay in this browser.",
    appearance: "Appearance",
    theme: { name: "Theme", options: { light: "Light", dark: "Dark", system: "System" } },
    accent: {
      name: "Accent color",
      options: {
        black: "Black",
        indigo: "Indigo",
        violet: "Violet",
        blue: "Blue",
        teal: "Teal",
        green: "Green",
        orange: "Orange",
        rose: "Rose",
      },
    },
    density: {
      name: "Density",
      options: { compact: "Compact", standard: "Standard", comfortable: "Comfortable" },
    },
    fontSize: { name: "Font size", options: { small: "Small", medium: "Medium", large: "Large" } },
    motion: { name: "Motion", options: { system: "Same as system", reduced: "Reduced" } },
    sidebarAppearance: {
      name: "Sidebar color",
      options: { neutral: "Neutral", accent: "Accent color" },
    },
    datesAndTimes: "Dates and times",
    timeZone: { name: "Time zone", device: (zone: string) => `Same as this device (${zone})` },
    dateFormat: {
      name: "Date format",
      options: { medium: "31 Dec 2026", dmy: "31/12/2026", mdy: "12/31/2026", iso: "2026-12-31" },
    },
    timeFormat: { name: "Time format", options: { "24h": "18:05", "12h": "6:05 pm" } },
    firstWeekday: {
      name: "First day of the week",
      options: { monday: "Monday", saturday: "Saturday", sunday: "Sunday" },
    },
    keyboard: "Keyboard",
    singleKeyShortcuts: {
      name: "Single-key shortcuts",
      hint: "Commands that run when you press one key, without Ctrl or Cmd. Turn them off if you press keys by accident.",
      options: { on: "On", off: "Off" },
    },
    unsaved: "Your latest choices are not saved yet. They still apply here.",
    changedElsewhere:
      "Your account has a different setting by now. Try again to keep your choice, or go back to the saved setting.",
    useSaved: "Use the saved setting",
  },
  id: {
    title: "Preferensi",
    accountDetail: "Pilihan Anda langsung berlaku, di setiap perangkat tempat Anda masuk.",
    deviceDetail: "Pilihan Anda langsung berlaku dan tersimpan di peramban ini.",
    appearance: "Tampilan",
    theme: { name: "Tema", options: { light: "Terang", dark: "Gelap", system: "Sistem" } },
    accent: {
      name: "Warna aksen",
      options: {
        black: "Hitam",
        indigo: "Nila",
        violet: "Ungu",
        blue: "Biru",
        teal: "Toska",
        green: "Hijau",
        orange: "Oranye",
        rose: "Mawar",
      },
    },
    density: {
      name: "Kerapatan",
      options: { compact: "Rapat", standard: "Standar", comfortable: "Longgar" },
    },
    fontSize: {
      name: "Ukuran huruf",
      options: { small: "Kecil", medium: "Sedang", large: "Besar" },
    },
    motion: { name: "Gerakan", options: { system: "Sama dengan sistem", reduced: "Dikurangi" } },
    sidebarAppearance: {
      name: "Warna bilah sisi",
      options: { neutral: "Netral", accent: "Warna aksen" },
    },
    datesAndTimes: "Tanggal dan waktu",
    timeZone: {
      name: "Zona waktu",
      device: (zone: string) => `Sama dengan perangkat ini (${zone})`,
    },
    dateFormat: {
      name: "Format tanggal",
      options: { medium: "31 Des 2026", dmy: "31/12/2026", mdy: "12/31/2026", iso: "2026-12-31" },
    },
    timeFormat: { name: "Format waktu", options: { "24h": "18.05", "12h": "6.05 PM" } },
    firstWeekday: {
      name: "Hari pertama dalam minggu",
      options: { monday: "Senin", saturday: "Sabtu", sunday: "Minggu" },
    },
    keyboard: "Papan tombol",
    singleKeyShortcuts: {
      name: "Pintasan satu tombol",
      hint: "Perintah yang berjalan saat Anda menekan satu tombol, tanpa Ctrl atau Cmd. Matikan jika Anda sering menekan tombol tanpa sengaja.",
      options: { on: "Aktif", off: "Nonaktif" },
    },
    unsaved: "Pilihan terbaru Anda belum tersimpan. Pilihan itu tetap berlaku di sini.",
    changedElsewhere:
      "Akun Anda kini memiliki pengaturan lain. Coba lagi untuk mempertahankan pilihan Anda, atau kembali ke pengaturan yang tersimpan.",
    useSaved: "Pakai yang tersimpan",
  },
});
