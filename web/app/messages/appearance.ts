/** The dialog that changes how the interface looks. */
export const appearanceMessages = defineMessages({
  en: {
    title: "Appearance",
    detail: "Your choices apply at once and stay in this browser.",
    theme: { name: "Theme", options: { light: "Light", dark: "Dark", system: "System" } },
    density: {
      name: "Density",
      options: { compact: "Compact", standard: "Standard", comfortable: "Comfortable" },
    },
    fontSize: { name: "Font size", options: { small: "Small", medium: "Medium", large: "Large" } },
    motion: { name: "Motion", options: { system: "Same as system", reduced: "Reduced" } },
  },
  id: {
    title: "Tampilan",
    detail: "Pilihan Anda langsung berlaku dan tersimpan di peramban ini.",
    theme: { name: "Tema", options: { light: "Terang", dark: "Gelap", system: "Sistem" } },
    density: {
      name: "Kerapatan",
      options: { compact: "Rapat", standard: "Standar", comfortable: "Longgar" },
    },
    fontSize: {
      name: "Ukuran huruf",
      options: { small: "Kecil", medium: "Sedang", large: "Besar" },
    },
    motion: { name: "Gerakan", options: { system: "Sama dengan sistem", reduced: "Dikurangi" } },
  },
});
