import {
  Archive,
  BookOpen,
  Briefcase,
  Bug,
  Calendar,
  ChartColumn,
  Code,
  Database,
  FileText,
  Flag,
  Folder,
  FolderKanban,
  Globe,
  GraduationCap,
  Headset,
  Heart,
  Layers,
  Lightbulb,
  List,
  ListChecks,
  Megaphone,
  Package,
  Palette,
  Rocket,
  Server,
  Shield,
  Smartphone,
  Star,
  Target,
  UsersRound,
  Wallet,
  Wrench,
  Zap,
} from "@lucide/vue";
import type { Component } from "vue";

import type { TreeEntryKind } from "./workspaceTree";

interface TreeIconEntry {
  label: Record<Locale, string>;
  icon: Component;
}

const DEFAULT_ICONS: Record<TreeEntryKind, Component> = {
  project: FolderKanban,
  folder: Folder,
  list: List,
};

/**
 * The icons that users can give to a project, folder or list. The API stores the names, so keep each for
 * good. A name is made of small letters, digits and hyphens.
 */
export const TREE_ICONS: Record<string, TreeIconEntry> = {
  rocket: { label: defineMessages({ en: "Rocket", id: "Roket" }), icon: Rocket },
  target: { label: defineMessages({ en: "Target", id: "Sasaran" }), icon: Target },
  flag: { label: defineMessages({ en: "Flag", id: "Bendera" }), icon: Flag },
  star: { label: defineMessages({ en: "Star", id: "Bintang" }), icon: Star },
  heart: { label: defineMessages({ en: "Heart", id: "Hati" }), icon: Heart },
  zap: { label: defineMessages({ en: "Lightning", id: "Petir" }), icon: Zap },
  lightbulb: { label: defineMessages({ en: "Light bulb", id: "Bola lampu" }), icon: Lightbulb },
  "book-open": { label: defineMessages({ en: "Book", id: "Buku" }), icon: BookOpen },
  "file-text": { label: defineMessages({ en: "Document", id: "Dokumen" }), icon: FileText },
  "list-checks": {
    label: defineMessages({ en: "Checklist", id: "Daftar periksa" }),
    icon: ListChecks,
  },
  calendar: { label: defineMessages({ en: "Calendar", id: "Kalender" }), icon: Calendar },
  "chart-column": { label: defineMessages({ en: "Chart", id: "Grafik" }), icon: ChartColumn },
  code: { label: defineMessages({ en: "Code", id: "Kode" }), icon: Code },
  bug: { label: defineMessages({ en: "Bug", id: "Kutu" }), icon: Bug },
  server: { label: defineMessages({ en: "Server", id: "Server" }), icon: Server },
  database: { label: defineMessages({ en: "Database", id: "Basis data" }), icon: Database },
  globe: { label: defineMessages({ en: "Globe", id: "Bola dunia" }), icon: Globe },
  smartphone: { label: defineMessages({ en: "Phone", id: "Ponsel" }), icon: Smartphone },
  palette: { label: defineMessages({ en: "Palette", id: "Palet" }), icon: Palette },
  megaphone: { label: defineMessages({ en: "Megaphone", id: "Megafon" }), icon: Megaphone },
  briefcase: { label: defineMessages({ en: "Briefcase", id: "Tas kerja" }), icon: Briefcase },
  wallet: { label: defineMessages({ en: "Wallet", id: "Dompet" }), icon: Wallet },
  "users-round": { label: defineMessages({ en: "People", id: "Orang" }), icon: UsersRound },
  headset: { label: defineMessages({ en: "Headset", id: "Headset" }), icon: Headset },
  "graduation-cap": {
    label: defineMessages({ en: "Graduation cap", id: "Topi wisuda" }),
    icon: GraduationCap,
  },
  wrench: { label: defineMessages({ en: "Wrench", id: "Kunci pas" }), icon: Wrench },
  shield: { label: defineMessages({ en: "Shield", id: "Perisai" }), icon: Shield },
  package: { label: defineMessages({ en: "Package", id: "Paket" }), icon: Package },
  layers: { label: defineMessages({ en: "Layers", id: "Lapisan" }), icon: Layers },
  archive: { label: defineMessages({ en: "Archive box", id: "Kotak arsip" }), icon: Archive },
};

export function isTreeIcon(name: string): boolean {
  return Object.hasOwn(TREE_ICONS, name);
}

/** The icon called `name`, or the default one of `kind` when the application knows no such name. */
export function findTreeIcon(kind: TreeEntryKind, name = ""): Component {
  const chosen = isTreeIcon(name) ? TREE_ICONS[name] : undefined;
  return chosen?.icon ?? DEFAULT_ICONS[kind];
}
