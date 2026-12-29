import { reminderMessages } from "~/messages/reminders";

/** What the user can enter. */
export interface ReminderInput {
  note: string;
  /** As the clocks in the time zone of the session show it, such as "2099-01-05T09:00". */
  localTime: string;
}

/** The form that is open. */
export interface ReminderSession {
  /** Absent for a new one. */
  reminder?: Reminder;
  source?: ReminderSource;
  /** Where the time counts. It stays while the form is open. */
  timeZone: string;
  presets: ReturnType<typeof listReminderPresets>;
  /** What the form began with. */
  start: ReminderInput;
}

/** What is wrong with the input, by its field. `general` is about the whole form. */
export interface ReminderProblems {
  localTime?: string;
  note?: string;
  general?: string;
}

interface ReminderSessionControl {
  session: Readonly<ShallowRef<ReminderSession | undefined>>;
  input: Ref<ReminderInput>;
  hasInput: ComputedRef<boolean>;
  isSending: Ref<boolean>;
  problems: ComputedRef<ReminderProblems>;
  begin(request: ReminderRequest): void;
  submit(event: Event): Promise<void>;
  end(): void;
}

/** Holds the input of `<ReminderDialog>`, also while another dialog is open in its place, and sends it. */
export function useReminderSession(workspaceId: string): ReminderSessionControl {
  const { $api } = useNuxtApp();
  const messages = useMessages(reminderMessages);
  const { describeApiError } = useApiErrorMessages();
  const { preferences } = usePreferences();
  const saved = useSavedReminder();

  const session = shallowRef<ReminderSession>();
  const input = ref<ReminderInput>({ note: "", localTime: "" });
  /** Fields that lack what the API would not miss, or not say. */
  const missing = ref<readonly (keyof ReminderInput)[]>([]);
  /** The IDs stay here when the source is no longer available, so that the API refuses it. */
  let target: { itemId?: string; pageId?: string; commentId?: string } | undefined;

  const hasInput = computed(() => {
    const { note, localTime } = session.value?.start ?? input.value;
    return input.value.note !== note || input.value.localTime !== localTime;
  });

  function begin({ source, reminder }: ReminderRequest): void {
    if (hasInput.value || isSending.value) return;
    const timeZone = preferences.value.timeZone || readDeviceTimeZone();
    const start = {
      note: reminder?.note ?? "",
      localTime: reminder ? toLocalDateTime(reminder.remindAt, timeZone) : "",
    };
    target = source && {
      itemId: source.item?.id,
      pageId: source.page?.id,
      commentId: source.comment?.id,
    };
    saved.value = undefined;
    error.value = undefined;
    missing.value = [];
    input.value = { ...start };
    session.value = {
      reminder,
      source: reminder ? reminder.source : source,
      timeZone,
      presets: listReminderPresets(new Date(), timeZone),
      start,
    };
  }

  function send({ reminder, timeZone, start }: ReminderSession): Promise<Reminder> {
    const { note, localTime } = input.value;
    if (!reminder) {
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/reminders", {
          params: { path: { workspaceId } },
          body: { note, localTime, timeZone, source: target },
        }),
      );
    }
    return unwrap(
      $api.PATCH("/api/v1/workspaces/{workspaceId}/reminders/{reminderId}", {
        params: { path: { workspaceId, reminderId: reminder.id } },
        // The moment moves only when the user enters another one.
        body: { note, ...(localTime === start.localTime ? {} : { localTime, timeZone }) },
      }),
    );
  }

  const {
    isSubmitting: isSending,
    error,
    submit: submitForm,
  } = useFormSubmission(async () => {
    const { value: open } = session;
    if (!open) return;
    const { note, localTime } = input.value;
    missing.value = [
      ...(localTime ? [] : (["localTime"] as const)),
      ...(note.trim() || open.source ? [] : (["note"] as const)),
    ];
    if (missing.value.length > 0) return;
    saved.value = await send(open);
    end();
  });

  async function submit(event: Event): Promise<void> {
    const { currentTarget: form } = event;
    await submitForm(event);
    await nextTick();
    if (missing.value.length > 0 && form instanceof HTMLFormElement) focusFirstInvalidField(form);
  }

  function end(): void {
    session.value = undefined;
    target = undefined;
    input.value = { note: "", localTime: "" };
  }

  function hideSource(): void {
    const { value: open } = session;
    if (!open?.source) return;
    session.value = { ...open, source: { kind: open.source.kind, isAvailable: false } };
  }

  /** Asks whether the user can still see what the open form names. */
  async function checkSource({ item, page }: ReminderSource): Promise<void> {
    try {
      if (item) {
        const params = { path: { workspaceId, itemId: item.id } };
        await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", { params }));
      } else if (page) {
        const params = { path: { workspaceId, pageId: page.id } };
        await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}", { params }));
      }
    } catch (failure) {
      const isStillOpen = findSourceId() === (item ?? page)?.id;
      if (isUnavailableAddress(failure) && isStillOpen) hideSource();
    }
  }

  function findSourceId(): string | undefined {
    const { item, page } = session.value?.source ?? {};
    return (item ?? page)?.id;
  }

  useLiveUpdates(
    () => (findSourceId() ? workspaceId : undefined),
    (message) => {
      const source = session.value?.source;
      const id = findSourceId();
      if (!source || !id) return;
      const hasRemoved = message.type === "work_items" || message.type === "pages";
      if (hasRemoved && message.removed.includes(id)) hideSource();
      const isAnythingChanged =
        message.type === "refresh" || (message.type === "subscribed" && !message.isFirst);
      if (isAnythingChanged) void checkSource(source);
    },
  );

  const problems = computed((): ReminderProblems => {
    const { problems: texts } = messages.value;
    const { value: failure } = error;
    const rejected = rejectedFields(failure);
    const found: ReminderProblems = {};
    if ([...missing.value, ...rejected].includes("localTime")) found.localTime = texts.moment;
    if (missing.value.includes("note")) found.note = texts.noteMissing;
    else if (rejected.includes("note")) found.note = texts.noteTooLong;
    const isExplained = found.localTime !== undefined || found.note !== undefined;
    if (failure && !isExplained) found.general = describeRefusal(failure, rejected);
    return found;
  });

  function describeRefusal(failure: unknown, rejected: readonly string[]): string {
    const { problems: texts } = messages.value;
    if (rejected.some((field) => field.startsWith("source"))) return texts.sourceGone;
    if (rejected.includes("timeZone")) return texts.timeZone;
    if (isRefusal(failure, "REMINDER_DELIVERED")) return texts.delivered;
    if (session.value?.reminder && isRefusal(failure, "NOT_FOUND")) return texts.gone;
    return describeApiError(failure);
  }

  return { session, input, hasInput, isSending, problems, begin, submit, end };
}
