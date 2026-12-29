import { useIntervalFn, useNow } from "@vueuse/core";

import type { DaySpan } from "~/utils/civilDays";

export type TimesheetFilter = "project" | "person";

interface TimesheetPeriod {
  /** A preset, or `custom` for the days that the address names. */
  choice: ComputedRef<TimesheetPeriodChoice>;
  /** The days that are chosen. An address can name some that make no period, for which `query` is absent. */
  span: ComputedRef<DaySpan>;
  /** What the timesheet is about. `undefined` while the days make no period. */
  query: ComputedRef<TimesheetQuery | undefined>;
  /** The ID that a filter has. Empty for everything. */
  filters: ComputedRef<Record<TimesheetFilter, string>>;
  /** With `custom`, the days stay and can then be changed. */
  choose(choice: TimesheetPeriodChoice): Promise<void>;
  showDays(span: DaySpan): Promise<void>;
  /** Shows the period before or after this one. */
  step(step: -1 | 1): Promise<void>;
  filter(name: TimesheetFilter, id: string): Promise<void>;
  /** What the table has columns for when the period is long. It stays for when the next one is. */
  detail: ComputedRef<TimesheetDetail>;
  showDetail(detail: TimesheetDetail): Promise<void>;
}

const MINUTE_MS = 60_000;

/**
 * Which time a timesheet is about. All of it is in the address: `?period=` names a preset, which moves on with the
 * days, `?from=` and `?to=` name the days of a free period, `?project=` and `?person=` are filters, and
 * `?show=days` gives a long period its days. Days and weeks are those of the preferences of the user, as the API counts them.
 */
export function useTimesheetPeriod(): TimesheetPeriod {
  const route = useRoute();
  const router = useRouter();
  const { preferences } = usePreferences();

  const now = useNow({ scheduler: (update) => useIntervalFn(update, MINUTE_MS) });
  const today = computed(() => readToday(now.value, preferences.value.timeZone));

  function readText(name: string): string {
    const text = route.query[name];
    return typeof text === "string" ? text : "";
  }

  const choice = computed<TimesheetPeriodChoice>(() => {
    if (readText("from") || readText("to")) return "custom";
    const named = readText("period");
    return TIMESHEET_PRESETS.find((preset) => preset === named) ?? DEFAULT_TIMESHEET_PRESET;
  });
  const span = computed<DaySpan>(() =>
    choice.value === "custom"
      ? { first: readText("from"), last: readText("to") }
      : findPresetSpan(choice.value, today.value, preferences.value.firstWeekday),
  );
  const filters = computed(() => ({ project: readText("project"), person: readText("person") }));

  const detail = computed<TimesheetDetail>(() => {
    const named = readText("show");
    return TIMESHEET_DETAILS.find((each) => each === named) ?? DEFAULT_TIMESHEET_DETAIL;
  });

  async function change(texts: Record<string, string | undefined>): Promise<void> {
    await router.replace({ query: { ...route.query, ...texts } });
  }

  async function showDays({ first, last }: DaySpan): Promise<void> {
    await change({ period: undefined, from: first, to: last });
  }

  async function choose(chosen: TimesheetPeriodChoice): Promise<void> {
    if (chosen === "custom") return showDays(span.value);
    await change({ period: chosen, from: undefined, to: undefined });
  }

  return {
    choice,
    span,
    query: computed(() => {
      if (!isReportable(span.value)) return undefined;
      return {
        from: span.value.first,
        to: span.value.last,
        projectId: filters.value.project || undefined,
        personId: filters.value.person || undefined,
      };
    }),
    filters,
    choose,
    showDays,
    async step(step) {
      const next = stepSpan(span.value, step);
      const preset = findPresetOf(next, today.value, preferences.value.firstWeekday);
      await (preset ? choose(preset) : showDays(next));
    },
    filter: (name, id) => change({ [name]: id || undefined }),
    detail,
    showDetail: (shown) => change({ show: shown === DEFAULT_TIMESHEET_DETAIL ? undefined : shown }),
  };
}
