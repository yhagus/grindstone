import { CircleCheck, CircleDashed, CircleDot, CircleX } from "@lucide/vue";
import type { Component } from "vue";

import type { CategoryEffect } from "./statusCategories";

/** What shows beside the name of a status or of how it counts, so that color is never alone. */
export const EFFECT_ICONS: Record<CategoryEffect, Component> = {
  not_started: CircleDashed,
  in_progress: CircleDot,
  completed: CircleCheck,
  cancelled: CircleX,
};
