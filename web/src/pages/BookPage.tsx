import {
  Alert,
  Anchor,
  Button,
  Chip,
  Group,
  Loader,
  Paper,
  Radio,
  SimpleGrid,
  Stack,
  Stepper,
  Text,
  Textarea,
  TextInput,
  Title,
} from "@mantine/core";
import { type ReactNode, useEffect, useMemo, useState } from "react";
import { Link } from "react-router";

import {
  createBooking,
  getOrganizerProfile,
  listAvailableSlots,
  listMeetingTypes,
  type Booking,
  type MeetingType,
  type OrganizerProfile,
  type Slot,
} from "../api/generated";
import {
  addUtcDays,
  dayLabel,
  formatUtcDate,
  formatUtcRange,
  formatUtcTime,
  isoWeekday,
  startOfUtcDay,
  toDateValue,
} from "../format";
import { LoadErrorAlert } from "../LoadErrorAlert";
import { extractApiErrorMessage, LOAD_ERROR_MESSAGE } from "../messages";

export const BOOK_LOAD_ERROR_MESSAGE = LOAD_ERROR_MESSAGE;
export const SLOT_CONFLICT_MESSAGE = "Выбранное время уже занято";

type LoadState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; items: MeetingType[]; profile: OrganizerProfile };

type SlotsState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; items: Slot[] };

type GuestErrors = {
  name?: string;
  email?: string;
  note?: string;
};

const STEP_TYPE = 0;
const STEP_TIME = 1;
const STEP_GUEST = 2;
const STEP_CONFIRM = 3;

const GUEST_NAME_LIMIT = 100;
const GUEST_EMAIL_LIMIT = 254;
const GUEST_NOTE_LIMIT = 500;
const GUEST_NAME_REQUIRED_MESSAGE = "Укажите имя гостя";
const GUEST_NAME_TOO_LONG_MESSAGE = "Имя гостя не должно превышать 100 символов";
const GUEST_NAME_INVALID_MESSAGE = "Имя гостя содержит недопустимые символы";
const GUEST_EMAIL_REQUIRED_MESSAGE = "Укажите email гостя";
const GUEST_EMAIL_TOO_LONG_MESSAGE = "Email гостя не должен превышать 254 символа";
const GUEST_EMAIL_INVALID_MESSAGE = "Укажите корректный email";
const GUEST_NOTE_TOO_LONG_MESSAGE = "Заметка не должна превышать 500 символов";
const GUEST_NOTE_INVALID_MESSAGE = "Заметка содержит недопустимые символы";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function hasControlChar(value: string, allowNewline = false): boolean {
  for (const char of value) {
    const code = char.codePointAt(0)!;
    if (allowNewline && code === 0x0a) {
      continue;
    }
    if (code <= 0x1f || (code >= 0x7f && code <= 0x9f)) {
      return true;
    }
  }
  return false;
}

function normalizeGuestNote(value: string): string {
  return value.replace(/\r\n?/g, "\n").trim();
}

function validateGuestFields(name: string, email: string, note: string): GuestErrors {
  const errors: GuestErrors = {};
  const trimmedName = name.trim();
  if (!trimmedName) {
    errors.name = GUEST_NAME_REQUIRED_MESSAGE;
  } else if ([...trimmedName].length > GUEST_NAME_LIMIT) {
    errors.name = GUEST_NAME_TOO_LONG_MESSAGE;
  } else if (hasControlChar(trimmedName)) {
    errors.name = GUEST_NAME_INVALID_MESSAGE;
  }

  const trimmedEmail = email.trim();
  if (!trimmedEmail) {
    errors.email = GUEST_EMAIL_REQUIRED_MESSAGE;
  } else if ([...trimmedEmail].length > GUEST_EMAIL_LIMIT) {
    errors.email = GUEST_EMAIL_TOO_LONG_MESSAGE;
  } else if (!EMAIL_PATTERN.test(trimmedEmail)) {
    errors.email = GUEST_EMAIL_INVALID_MESSAGE;
  }

  const trimmedNote = normalizeGuestNote(note);
  if ([...trimmedNote].length > GUEST_NOTE_LIMIT) {
    errors.note = GUEST_NOTE_TOO_LONG_MESSAGE;
  } else if (hasControlChar(trimmedNote, true)) {
    errors.note = GUEST_NOTE_INVALID_MESSAGE;
  }
  return errors;
}

type DayOption = {
  value: string;
  label: string;
  disabled: boolean;
};

type SlotRequest = {
  meetingTypeId: string;
};

function groupSlotsByDay(items: Slot[]): Map<string, Slot[]> {
  const grouped = new Map<string, Slot[]>();
  for (const slot of items) {
    const key = toDateValue(new Date(slot.start));
    const daySlots = grouped.get(key);
    if (daySlots) {
      daySlots.push(slot);
    } else {
      grouped.set(key, [slot]);
    }
  }
  return grouped;
}

function buildDays(profile: OrganizerProfile): DayOption[] {
  const today = startOfUtcDay(new Date());
  return Array.from({ length: profile.windowDays }, (_, index) => {
    const date = addUtcDays(today, index);
    return {
      value: toDateValue(date),
      label: dayLabel(date),
      disabled: !profile.workingDays.includes(isoWeekday(date)),
    };
  });
}

type BookingWizardProps = {
  profile: OrganizerProfile;
  items: MeetingType[];
};

type BookingSummaryProps = {
  title: string;
  dateIso: string;
  timeRange: string;
  children?: ReactNode;
};

function BookingSummary({ title, dateIso, timeRange, children }: BookingSummaryProps) {
  return (
    <Paper withBorder p="md" radius="md">
      <Stack gap={4}>
        <Text fw={600}>{title}</Text>
        <Text>{formatUtcDate(dateIso)}</Text>
        <Text>{timeRange}</Text>
        {children}
      </Stack>
    </Paper>
  );
}

function BookingWizard({ profile, items }: BookingWizardProps) {
  const [step, setStep] = useState(STEP_TYPE);
  const [selectedTypeId, setSelectedTypeId] = useState<string | null>(null);
  const [selectedDay, setSelectedDay] = useState<string | null>(null);
  const [selectedSlot, setSelectedSlot] = useState<Slot | null>(null);
  const [slotsState, setSlotsState] = useState<SlotsState>({ status: "idle" });
  const [slotRequest, setSlotRequest] = useState<SlotRequest | null>(null);
  const [conflict, setConflict] = useState(false);
  const [guestName, setGuestName] = useState("");
  const [guestEmail, setGuestEmail] = useState("");
  const [guestNote, setGuestNote] = useState("");
  const [guestErrors, setGuestErrors] = useState<GuestErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [booking, setBooking] = useState<Booking | null>(null);

  const days = useMemo<DayOption[]>(() => buildDays(profile), [profile]);
  const selectedType = useMemo(
    () => items.find((item) => item.id === selectedTypeId) ?? null,
    [items, selectedTypeId],
  );
  const slotsByDay = useMemo(
    () => groupSlotsByDay(slotsState.status === "ready" ? slotsState.items : []),
    [slotsState],
  );

  useEffect(() => {
    const request = slotRequest;
    if (!request) {
      return;
    }

    let cancelled = false;

    async function load(meetingTypeId: string) {
      try {
        const result = await listAvailableSlots({ path: { meetingTypeId } });
        if (cancelled) {
          return;
        }
        if (result.error || !result.data) {
          setSlotsState({ status: "error" });
          return;
        }
        setSlotsState({ status: "ready", items: result.data.items });
      } catch {
        if (!cancelled) {
          setSlotsState({ status: "error" });
        }
      }
    }

    void load(request.meetingTypeId);
    return () => {
      cancelled = true;
    };
  }, [slotRequest]);

  function resetSlots() {
    setSelectedDay(null);
    setSelectedSlot(null);
    setSlotsState({ status: "idle" });
    setSlotRequest(null);
    setConflict(false);
  }

  function resetWizard() {
    setStep(STEP_TYPE);
    setSelectedTypeId(null);
    resetSlots();
    setGuestName("");
    setGuestEmail("");
    setGuestNote("");
    setGuestErrors({});
    setSubmitError(null);
    setSubmitting(false);
    setBooking(null);
  }

  function goToTimeStep() {
    if (!selectedTypeId) {
      return;
    }
    setSelectedDay(null);
    setSelectedSlot(null);
    setConflict(false);
    setSlotsState({ status: "loading" });
    setSlotRequest({ meetingTypeId: selectedTypeId });
    setStep(STEP_TIME);
  }

  function backToTypeStep() {
    resetSlots();
    setStep(STEP_TYPE);
  }

  function chooseAnotherType() {
    setSelectedTypeId(null);
    backToTypeStep();
  }

  function handleTypeChange(value: string) {
    setSelectedTypeId(value || null);
    resetSlots();
  }

  function handleDayChange(value: string) {
    if (!value || !selectedTypeId) {
      return;
    }
    setSelectedDay(value);
    setSelectedSlot(null);
    setConflict(false);
  }

  function retrySlots() {
    if (!slotRequest) {
      return;
    }
    setSlotsState({ status: "loading" });
    setSlotRequest({ ...slotRequest });
  }

  function goToGuestStep() {
    if (!selectedSlot) {
      return;
    }
    setConflict(false);
    setSubmitError(null);
    setStep(STEP_GUEST);
  }

  function goToConfirmStep() {
    const errors = validateGuestFields(guestName, guestEmail, guestNote);
    setGuestErrors(errors);
    setSubmitError(null);
    if (Object.keys(errors).length > 0) {
      return;
    }
    setStep(STEP_CONFIRM);
  }

  async function submitBooking() {
    if (!selectedTypeId || !selectedSlot) {
      return;
    }
    setSubmitting(true);
    setSubmitError(null);
    const normalizedNote = normalizeGuestNote(guestNote);
    try {
      const result = await createBooking({
        body: {
          meetingTypeId: selectedTypeId,
          start: selectedSlot.start,
          guestName: guestName.trim(),
          guestEmail: guestEmail.trim(),
          ...(normalizedNote ? { guestNote: normalizedNote } : {}),
        },
      });
      if (result.error || !result.data) {
        const code = result.error?.code;
        if (code === "SLOT_TAKEN" || code === "SLOT_OUT_OF_WINDOW") {
          handleSlotConflict();
          return;
        }
        if (code === "VALIDATION_ERROR") {
          const message = extractApiErrorMessage(result.error);
          if (message.toLowerCase().includes("имя")) {
            setGuestErrors((previous) => ({ ...previous, name: message }));
            setStep(STEP_GUEST);
            return;
          }
          if (message.toLowerCase().includes("email")) {
            setGuestErrors((previous) => ({ ...previous, email: message }));
            setStep(STEP_GUEST);
            return;
          }
          if (message.toLowerCase().includes("заметк")) {
            setGuestErrors((previous) => ({ ...previous, note: message }));
            setStep(STEP_GUEST);
            return;
          }
          setSubmitError(message);
          return;
        }
        setSubmitError(extractApiErrorMessage(result.error));
        return;
      }
      setBooking(result.data);
    } catch {
      setSubmitError(LOAD_ERROR_MESSAGE);
    } finally {
      setSubmitting(false);
    }
  }

  function handleSlotConflict() {
    setConflict(true);
    setBooking(null);
    setSubmitError(null);
    setSelectedSlot(null);
    setStep(STEP_TIME);
    if (slotRequest) {
      setSlotsState({ status: "loading" });
      setSlotRequest({ ...slotRequest });
    }
  }

  const selectedDayDate = selectedDay ? `${selectedDay}T00:00:00Z` : null;
  const summaryTimeRange = selectedSlot ? formatUtcRange(selectedSlot.start, selectedSlot.end) : "";
  const previewGuestNote = normalizeGuestNote(guestNote);

  return (
    <Stepper active={step} allowNextStepsSelect={false}>
      <Stepper.Step label="Тип встречи">
        <Stack gap="md" pt="md">
          <Radio.Group value={selectedTypeId} onChange={handleTypeChange}>
            <Stack gap="sm">
              {items.map((item) => (
                <Paper key={item.id} withBorder p="md" radius="md">
                  <Radio
                    value={item.id}
                    label={
                      <Stack gap={4}>
                        <Title order={2} size="h3">
                          {item.title}
                        </Title>
                        <Text>{item.description}</Text>
                        <Text size="sm" c="dimmed">
                          {item.durationMinutes} мин
                        </Text>
                      </Stack>
                    }
                  />
                </Paper>
              ))}
            </Stack>
          </Radio.Group>
          <Group justify="flex-end">
            <Button onClick={goToTimeStep} disabled={!selectedTypeId}>
              Далее
            </Button>
          </Group>
        </Stack>
      </Stepper.Step>

      <Stepper.Step label="Дата и время">
        <Stack gap="md" pt="md">
          {conflict ? (
            <Alert color="red" role="alert">
              {SLOT_CONFLICT_MESSAGE}
            </Alert>
          ) : null}

          {slotsState.status === "loading" ? (
            <Group component="output" gap="sm">
              <Loader size="sm" />
              <Text c="dimmed">Загрузка слотов…</Text>
            </Group>
          ) : null}

          {slotsState.status === "error" ? (
            <LoadErrorAlert message={LOAD_ERROR_MESSAGE} onRetry={retrySlots} />
          ) : null}

          {slotsState.status === "ready" && slotsState.items.length === 0 ? (
            <Alert color="blue" title="На ближайшие 14 дней свободных слотов нет">
              <Stack gap="sm" align="flex-start">
                <Button variant="light" onClick={chooseAnotherType}>
                  Выбрать другой тип встречи
                </Button>
                <Text>…или загляните позже</Text>
              </Stack>
            </Alert>
          ) : null}

          {slotsState.status === "ready" && slotsState.items.length > 0 ? (
            <>
              <Stack gap="xs">
                <Text fw={600}>Дата (UTC)</Text>
                <Chip.Group value={selectedDay} onChange={handleDayChange}>
                  <Group gap="xs" wrap="nowrap" style={{ overflowX: "auto", paddingBottom: 4 }}>
                    {days.map((day) => (
                      <Chip key={day.value} value={day.value} disabled={day.disabled}>
                        {day.label}
                      </Chip>
                    ))}
                  </Group>
                </Chip.Group>
              </Stack>

              {!selectedDay ? (
                <Text c="dimmed">Выберите день, чтобы увидеть свободные слоты</Text>
              ) : (
                <Stack gap="xs">
                  <Text fw={600}>Время (UTC)</Text>
                  {(slotsByDay.get(selectedDay) ?? []).length === 0 ? (
                    <Text c="dimmed">На этот день свободных слотов нет. Попробуйте другой</Text>
                  ) : (
                    <SimpleGrid cols={{ base: 2, sm: 4 }} spacing="xs">
                      {(slotsByDay.get(selectedDay) ?? []).map((slot) => {
                        const selected = selectedSlot?.start === slot.start;
                        return (
                          <Button
                            key={slot.start}
                            variant={selected ? "filled" : "light"}
                            aria-pressed={selected}
                            onClick={() => {
                              setSelectedSlot(slot);
                              setConflict(false);
                            }}
                          >
                            {formatUtcTime(slot.start)}
                          </Button>
                        );
                      })}
                    </SimpleGrid>
                  )}
                </Stack>
              )}
            </>
          ) : null}

          {slotsState.status === "ready" && slotsState.items.length === 0 ? null : (
            <Group justify="space-between">
              <Button variant="default" onClick={backToTypeStep}>
                Назад
              </Button>
              <Button onClick={goToGuestStep} disabled={!selectedSlot}>
                Далее
              </Button>
            </Group>
          )}
        </Stack>
      </Stepper.Step>

      <Stepper.Step label="Данные гостя">
        <Stack gap="md" pt="md">
          {selectedType && selectedSlot && selectedDayDate ? (
            <BookingSummary
              title={selectedType.title}
              dateIso={selectedDayDate}
              timeRange={summaryTimeRange}
            >
              <Text size="sm" c="dimmed">
                {selectedType.durationMinutes} мин
              </Text>
            </BookingSummary>
          ) : null}

          <TextInput
            label="Имя гостя"
            placeholder="Иван"
            value={guestName}
            error={guestErrors.name}
            onChange={(event) => {
              setGuestName(event.currentTarget.value);
              setGuestErrors((previous) => ({ ...previous, name: undefined }));
            }}
          />
          <TextInput
            label="Email гостя"
            placeholder="ivan@example.com"
            value={guestEmail}
            error={guestErrors.email}
            onChange={(event) => {
              setGuestEmail(event.currentTarget.value);
              setGuestErrors((previous) => ({ ...previous, email: undefined }));
            }}
          />
          <Textarea
            label="Заметка"
            placeholder="Тема разговора или вопрос"
            description="Необязательно, до 500 символов"
            autosize
            minRows={3}
            value={guestNote}
            error={guestErrors.note}
            onChange={(event) => {
              setGuestNote(event.currentTarget.value);
              setGuestErrors((previous) => ({ ...previous, note: undefined }));
            }}
          />

          <Group justify="space-between">
            <Button variant="default" onClick={() => setStep(STEP_TIME)}>
              Назад
            </Button>
            <Button onClick={goToConfirmStep}>Далее</Button>
          </Group>
        </Stack>
      </Stepper.Step>

      <Stepper.Step label="Подтверждение">
        <Stack gap="md" pt="md">
          {booking ? (
            <>
              <Alert component="output" color="green" title="Бронь подтверждена">
                <Stack gap={4}>
                  <Text fw={600}>{booking.meetingTypeTitle}</Text>
                  <Text>{formatUtcDate(booking.start)}</Text>
                  <Text>{formatUtcRange(booking.start, booking.end)}</Text>
                  <Text>{booking.guestName}</Text>
                  <Text>{booking.guestEmail}</Text>
                  {booking.guestNote ? (
                    <Text style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
                      {booking.guestNote}
                    </Text>
                  ) : null}
                </Stack>
              </Alert>
              <Group>
                <Button onClick={resetWizard}>Записаться ещё раз</Button>
              </Group>
            </>
          ) : (
            <>
              {selectedType && selectedSlot && selectedDayDate ? (
                <BookingSummary
                  title={selectedType.title}
                  dateIso={selectedDayDate}
                  timeRange={summaryTimeRange}
                >
                  <Text>{guestName.trim()}</Text>
                  <Text>{guestEmail.trim()}</Text>
                  {previewGuestNote ? (
                    <Text style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
                      {previewGuestNote}
                    </Text>
                  ) : null}
                </BookingSummary>
              ) : null}

              {submitError ? (
                <Alert color="red" role="alert">
                  {submitError}
                </Alert>
              ) : null}

              <Group justify="space-between">
                <Button variant="default" onClick={() => setStep(STEP_GUEST)}>
                  Назад
                </Button>
                <Button onClick={() => void submitBooking()} loading={submitting}>
                  Подтвердить запись
                </Button>
              </Group>
            </>
          )}
        </Stack>
      </Stepper.Step>
    </Stepper>
  );
}

export function BookPage() {
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;

    async function load(request: number) {
      try {
        const [profileResult, typesResult] = await Promise.all([
          getOrganizerProfile(),
          listMeetingTypes(),
        ]);
        if (cancelled || request !== attempt) {
          return;
        }
        if (profileResult.error || !profileResult.data || typesResult.error || !typesResult.data) {
          setState({ status: "error" });
          return;
        }
        setState({
          status: "ready",
          items: typesResult.data.items,
          profile: profileResult.data,
        });
      } catch {
        if (!cancelled && request === attempt) {
          setState({ status: "error" });
        }
      }
    }

    void load(attempt);
    return () => {
      cancelled = true;
    };
  }, [attempt]);

  function retry() {
    setState({ status: "loading" });
    setAttempt((value) => value + 1);
  }

  return (
    <Stack gap="lg">
      <Title order={1}>Запись на звонок</Title>

      {state.status === "loading" ? (
        <Group component="output" gap="sm">
          <Loader size="sm" />
          <Text c="dimmed">Загрузка типов встреч…</Text>
        </Group>
      ) : null}

      {state.status === "error" ? (
        <LoadErrorAlert message={BOOK_LOAD_ERROR_MESSAGE} onRetry={retry} />
      ) : null}

      {state.status === "ready" && state.items.length === 0 ? (
        <Paper withBorder p="lg" radius="md">
          <Stack gap="sm" align="flex-start">
            <Text fw={600}>Типов встреч пока нет — загляните позже</Text>
            <Text c="dimmed">Организатор ещё не опубликовал доступное время</Text>
            <Anchor component={Link} to="/">
              На главную
            </Anchor>
          </Stack>
        </Paper>
      ) : null}

      {state.status === "ready" && state.items.length > 0 ? (
        <BookingWizard profile={state.profile} items={state.items} />
      ) : null}
    </Stack>
  );
}
