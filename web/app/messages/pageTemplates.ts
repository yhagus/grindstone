import { describeCatalogInEnglish, describeCatalogInIndonesian } from "./catalogs";

const workspaceTemplates = {
  en: describeCatalogInEnglish("page template", "page templates", "workspace"),
  id: describeCatalogInIndonesian("templat halaman", "workspace"),
};
const projectTemplates = {
  en: describeCatalogInEnglish("page template", "page templates", "project"),
  id: describeCatalogInIndonesian("templat halaman", "project"),
};

/** The templates of pages: their settings, the choice of one for a new page and saving a page as one. */
export const pageTemplateMessages = defineMessages({
  en: {
    title: "Page templates",
    workspace: {
      detail:
        "A new page can start with the text of a template. Every project of the workspace offers these. Later changes of a template do not reach the pages from it.",
      texts: {
        ...workspaceTemplates.en,
        list: { ...workspaceTemplates.en.list, order: "All page templates" },
        create: {
          ...workspaceTemplates.en.create,
          hint: "The list shows it in its place by name.",
        },
      },
    },
    project: {
      detail:
        "A new page can start with the text of a template. Only this project offers these, besides those of the workspace. Later changes of a template do not reach the pages from it.",
      texts: {
        ...projectTemplates.en,
        list: { ...projectTemplates.en.list, order: "All page templates" },
        create: { ...projectTemplates.en.create, hint: "The list shows it in its place by name." },
      },
    },
    source: {
      new: "Copy the text of a page (optional)",
      existing: "Replace the text with that of a page (optional)",
      hint: "Whoever can start a page here can then read this text, also when the page itself is private.",
      gone: "You can no longer open this page. Choose another one.",
      clear: "Choose no page",
    },
    choice: {
      name: "Start with",
      loading: "Loading the templates",
      empty: "An empty page",
      ofWorkspace: (name: string) => `${name} (workspace)`,
      gone: "This template cannot be used here any more. Choose another one or an empty page.",
    },
    save: {
      action: "Save as template",
      title: (page: string) => `Save ${page} as a template`,
      detail:
        "The template gets a copy of the text as it is saved now. Whoever can start a page where it is offered can read it.",
      place: "Where it is offered",
      places: { project: "In this project", workspace: "In the whole workspace" },
      notPermitted: "You can no longer manage the templates here.",
      full: "There are as many templates here as there can be. Delete one before you add another.",
      done: (name: string) => `The page template ${name} is created.`,
    },
  },
  id: {
    title: "Templat halaman",
    workspace: {
      detail:
        "Halaman baru dapat dimulai dengan teks sebuah templat. Semua proyek di ruang kerja menawarkan templat ini. Perubahan templat setelah itu tidak memengaruhi halaman yang dibuat darinya.",
      texts: {
        ...workspaceTemplates.id,
        list: { ...workspaceTemplates.id.list, order: "Semua templat halaman" },
        create: {
          ...workspaceTemplates.id.create,
          hint: "Daftar menampilkannya menurut urutan nama.",
        },
      },
    },
    project: {
      detail:
        "Halaman baru dapat dimulai dengan teks sebuah templat. Hanya proyek ini yang menawarkan templat ini, di samping templat ruang kerja. Perubahan templat setelah itu tidak memengaruhi halaman yang dibuat darinya.",
      texts: {
        ...projectTemplates.id,
        list: { ...projectTemplates.id.list, order: "Semua templat halaman" },
        create: {
          ...projectTemplates.id.create,
          hint: "Daftar menampilkannya menurut urutan nama.",
        },
      },
    },
    source: {
      new: "Salin teks sebuah halaman (opsional)",
      existing: "Ganti teksnya dengan teks sebuah halaman (opsional)",
      hint: "Siapa pun yang dapat membuat halaman di sini akan dapat membaca teks ini, meskipun halamannya sendiri pribadi.",
      gone: "Anda tidak dapat lagi membuka halaman ini. Pilih halaman lain.",
      clear: "Jangan pilih halaman",
    },
    choice: {
      name: "Mulai dengan",
      loading: "Memuat templat",
      empty: "Halaman kosong",
      ofWorkspace: (name: string) => `${name} (ruang kerja)`,
      gone: "Templat ini tidak dapat lagi dipakai di sini. Pilih templat lain atau halaman kosong.",
    },
    save: {
      action: "Simpan sebagai templat",
      title: (page: string) => `Simpan ${page} sebagai templat`,
      detail:
        "Templat mendapat salinan teks yang tersimpan sekarang. Siapa pun yang dapat membuat halaman di tempat templat ini ditawarkan dapat membacanya.",
      place: "Tempat templat ditawarkan",
      places: { project: "Di proyek ini", workspace: "Di seluruh ruang kerja" },
      notPermitted: "Anda tidak dapat lagi mengelola templat di sini.",
      full: "Jumlah templat di sini sudah yang terbanyak. Hapus salah satu sebelum menambahkan yang lain.",
      done: (name: string) => `Templat halaman ${name} sudah dibuat.`,
    },
  },
});
