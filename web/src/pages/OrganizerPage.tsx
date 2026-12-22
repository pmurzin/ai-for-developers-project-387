import {
  Alert,
  Badge,
  Button,
  Group,
  Loader,
  Modal,
  NumberInput,
  Paper,
  Stack,
  Table,
  Tabs,
  Text,
  Textarea,
  TextInput,
  Title,
} from "@mantine/core";
import { useEffect, useState } from "react";

import {
  createMeetingType,
  getOrganizerProfile,
  listBookings,
  listMeetingTypes,
  type Booking,
  type MeetingType,
  type OrganizerProfile,
} from "../api/generated";
import { formatUtcClock, formatUtcDate } from "../format";
import { LoadErrorAlert } from "../LoadErrorAlert";
import { extractApiErrorMessage, LOAD_ERROR_MESSAGE } from "../messages";

export const ORGANIZER_LOAD_ERROR_MESSAGE = LOAD_ERROR_MESSAGE;
export const EMPTY_TYPES_MESSAGE =
  "Типов встреч пока нет — создайте первый, чтобы гости могли записаться";
export const EMPTY_BOOKINGS_MESSAGE =
  "Предстоящих встреч нет. Записи появятся, когда гости забронируют слоты";

type LoadState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; profile: OrganizerProfile; items: MeetingType[]; bookings: Booking[] };

type FieldErrors = {
  title?: string;
  description?: string;
  duration?: string;
};

const titleLimit = 100;
const descriptionLimit = 500;
const titleRequiredMessage = "Укажите название";
const titleTooLongMessage = "Название не должно превышать 100 символов";
const descriptionRequiredMessage = "Укажите описание";
const descriptionTooLongMessage = "Описание не должно превышать 500 символов";

const palette = ["blue", "green", "grape", "orange", "teal", "pink"];

function typeColor(title: string): string {
  let hash = 0;
  for (const char of title) {
    hash = (hash * 31 + char.codePointAt(0)!) >>> 0;
  }
  return palette[hash % palette.length];
}

function formatBookingRange(startIso: string, endIso: string): string {
  return `${formatUtcDate(startIso)}, ${formatUtcClock(startIso)}–${formatUtcClock(endIso)} UTC`;
}

function sortBookingsByStart(bookings: Booking[]): Booking[] {
  return bookings.toSorted((a, b) => new Date(a.start).getTime() - new Date(b.start).getTime());
}

function defaultDuration(profile: OrganizerProfile): number {
  const candidate = 30;
  if (
    candidate < profile.minDurationMinutes ||
    candidate > profile.maxDurationMinutes ||
    candidate % profile.durationStepMinutes !== 0
  ) {
    return profile.minDurationMinutes;
  }
  return candidate;
}

function durationError(profile: OrganizerProfile, duration: number | string): string | undefined {
  const value = typeof duration === "number" ? duration : Number(duration);
  const { minDurationMinutes, maxDurationMinutes, durationStepMinutes } = profile;
  if (
    !Number.isInteger(value) ||
    value < minDurationMinutes ||
    value > maxDurationMinutes ||
    value % durationStepMinutes !== 0
  ) {
    return `Длительность — от ${minDurationMinutes} до ${maxDurationMinutes} минут, кратно ${durationStepMinutes}`;
  }
  return undefined;
}

type MeetingTypeFormProps = {
  profile: OrganizerProfile;
  onCreated: (meetingType: MeetingType) => void;
};

function MeetingTypeForm({ profile, onCreated }: MeetingTypeFormProps) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [duration, setDuration] = useState<number | string>(() => defaultDuration(profile));
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  function clearError(field: keyof FieldErrors) {
    setErrors((previous) => ({ ...previous, [field]: undefined }));
    setFormError(null);
  }

  function showServerError(message: string) {
    const lower = message.toLowerCase();
    if (lower.includes("назван")) {
      setErrors({ title: message });
      return;
    }
    if (lower.includes("описан")) {
      setErrors({ description: message });
      return;
    }
    if (lower.includes("длительн")) {
      setErrors({ duration: message });
      return;
    }
    setFormError(message);
  }

  async function submit() {
    const trimmedTitle = title.trim();
    const trimmedDescription = description.trim();
    const nextErrors: FieldErrors = {};

    if (!trimmedTitle) {
      nextErrors.title = titleRequiredMessage;
    } else if ([...trimmedTitle].length > titleLimit) {
      nextErrors.title = titleTooLongMessage;
    }

    if (!trimmedDescription) {
      nextErrors.description = descriptionRequiredMessage;
    } else if ([...trimmedDescription].length > descriptionLimit) {
      nextErrors.description = descriptionTooLongMessage;
    }

    const nextDurationError = durationError(profile, duration);
    if (nextDurationError) {
      nextErrors.duration = nextDurationError;
    }

    setErrors(nextErrors);
    setFormError(null);
    if (Object.keys(nextErrors).length > 0) {
      return;
    }

    setSubmitting(true);
    try {
      const result = await createMeetingType({
        body: {
          title: trimmedTitle,
          description: trimmedDescription,
          durationMinutes: Number(duration),
        },
      });
      if (result.error || !result.data) {
        showServerError(extractApiErrorMessage(result.error));
        return;
      }
      onCreated(result.data);
    } catch {
      setFormError(LOAD_ERROR_MESSAGE);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Stack gap="sm">
      {formError ? (
        <Alert color="red" role="alert">
          {formError}
        </Alert>
      ) : null}
      <TextInput
        label="Название"
        placeholder="Консультация"
        value={title}
        error={errors.title}
        onChange={(event) => {
          setTitle(event.currentTarget.value);
          clearError("title");
        }}
      />
      <Textarea
        label="Описание"
        placeholder="Разбор задачи"
        value={description}
        error={errors.description}
        onChange={(event) => {
          setDescription(event.currentTarget.value);
          clearError("description");
        }}
      />
      <NumberInput
        label="Длительность, минуты"
        description={`От ${profile.minDurationMinutes} до ${profile.maxDurationMinutes}, кратно ${profile.durationStepMinutes}`}
        min={profile.minDurationMinutes}
        max={profile.maxDurationMinutes}
        step={profile.durationStepMinutes}
        value={duration}
        error={errors.duration}
        onChange={(value) => {
          setDuration(value);
          clearError("duration");
        }}
      />
      <Button onClick={() => void submit()} loading={submitting}>
        Создать тип встречи
      </Button>
    </Stack>
  );
}

export function OrganizerPage() {
  const [state, setState] = useState<LoadState>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);
  const [modalOpen, setModalOpen] = useState(false);
  const [createdTitle, setCreatedTitle] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function load(request: number) {
      try {
        const [profileResult, typesResult, bookingsResult] = await Promise.all([
          getOrganizerProfile(),
          listMeetingTypes(),
          listBookings({ query: { upcoming: true } }),
        ]);
        if (cancelled || request !== attempt) {
          return;
        }
        if (
          profileResult.error ||
          !profileResult.data ||
          typesResult.error ||
          !typesResult.data ||
          bookingsResult.error ||
          !bookingsResult.data
        ) {
          setState({ status: "error" });
          return;
        }
        setState({
          status: "ready",
          profile: profileResult.data,
          items: typesResult.data.items,
          bookings: bookingsResult.data.items,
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

  function handleCreated(meetingType: MeetingType) {
    setState((previous) =>
      previous.status === "ready"
        ? { ...previous, items: [...previous.items, meetingType] }
        : previous,
    );
    setModalOpen(false);
    setCreatedTitle(meetingType.title);
  }

  return (
    <Stack gap="lg">
      <Title order={1}>Кабинет организатора</Title>

      {state.status === "loading" ? (
        <Group component="output" gap="sm">
          <Loader size="sm" />
          <Text c="dimmed">Загрузка кабинета…</Text>
        </Group>
      ) : null}

      {state.status === "error" ? (
        <LoadErrorAlert message={ORGANIZER_LOAD_ERROR_MESSAGE} onRetry={retry} />
      ) : null}

      {state.status === "ready" ? (
        <>
          {createdTitle ? (
            <Alert
              color="green"
              title="Тип встречи создан"
              withCloseButton
              onClose={() => setCreatedTitle(null)}
            >
              «{createdTitle}» доступен гостям на странице записи.
            </Alert>
          ) : null}

          <Tabs defaultValue="types">
            <Tabs.List>
              <Tabs.Tab value="types">Типы встреч</Tabs.Tab>
              <Tabs.Tab value="bookings">Предстоящие встречи</Tabs.Tab>
            </Tabs.List>

            <Tabs.Panel value="types" pt="md">
              <Stack gap="md">
                <Group justify="flex-end">
                  <Button onClick={() => setModalOpen(true)}>Создать тип встречи</Button>
                </Group>
                {state.items.length === 0 ? (
                  <Paper withBorder p="lg" radius="md">
                    <Text c="dimmed">{EMPTY_TYPES_MESSAGE}</Text>
                  </Paper>
                ) : (
                  <Table striped highlightOnHover>
                    <Table.Thead>
                      <Table.Tr>
                        <Table.Th>Название</Table.Th>
                        <Table.Th>Описание</Table.Th>
                        <Table.Th>Длительность</Table.Th>
                        <Table.Th>Создан</Table.Th>
                      </Table.Tr>
                    </Table.Thead>
                    <Table.Tbody>
                      {state.items.map((item) => (
                        <Table.Tr key={item.id}>
                          <Table.Td>
                            <Badge color={typeColor(item.title)} variant="light">
                              {item.title}
                            </Badge>
                          </Table.Td>
                          <Table.Td>{item.description}</Table.Td>
                          <Table.Td>{item.durationMinutes} мин</Table.Td>
                          <Table.Td>{formatUtcDate(item.createdAt)}</Table.Td>
                        </Table.Tr>
                      ))}
                    </Table.Tbody>
                  </Table>
                )}
              </Stack>
            </Tabs.Panel>

            <Tabs.Panel value="bookings" pt="md">
              <Stack gap="md">
                {state.bookings.length === 0 ? (
                  <Paper withBorder p="lg" radius="md">
                    <Text c="dimmed">{EMPTY_BOOKINGS_MESSAGE}</Text>
                  </Paper>
                ) : (
                  <Table striped highlightOnHover>
                    <Table.Thead>
                      <Table.Tr>
                        <Table.Th>Начало–конец (UTC)</Table.Th>
                        <Table.Th>Тип встречи</Table.Th>
                        <Table.Th>Гость</Table.Th>
                        <Table.Th>Email</Table.Th>
                      </Table.Tr>
                    </Table.Thead>
                    <Table.Tbody>
                      {sortBookingsByStart(state.bookings).map((booking) => (
                        <Table.Tr key={booking.id}>
                          <Table.Td>{formatBookingRange(booking.start, booking.end)}</Table.Td>
                          <Table.Td>
                            <Badge color={typeColor(booking.meetingTypeTitle)} variant="light">
                              {booking.meetingTypeTitle}
                            </Badge>
                          </Table.Td>
                          <Table.Td>
                            <Stack gap={4}>
                              <Text>{booking.guestName}</Text>
                              {booking.guestNote ? (
                                <Text
                                  size="sm"
                                  c="dimmed"
                                  style={{
                                    whiteSpace: "pre-wrap",
                                    overflowWrap: "anywhere",
                                    maxWidth: "24rem",
                                  }}
                                >
                                  {booking.guestNote}
                                </Text>
                              ) : null}
                            </Stack>
                          </Table.Td>
                          <Table.Td>{booking.guestEmail}</Table.Td>
                        </Table.Tr>
                      ))}
                    </Table.Tbody>
                  </Table>
                )}
              </Stack>
            </Tabs.Panel>
          </Tabs>

          <Modal
            opened={modalOpen}
            onClose={() => setModalOpen(false)}
            title="Новый тип встречи"
            centered
          >
            {modalOpen ? (
              <MeetingTypeForm profile={state.profile} onCreated={handleCreated} />
            ) : null}
          </Modal>
        </>
      ) : null}
    </Stack>
  );
}
