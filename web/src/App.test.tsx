import { MantineProvider } from "@mantine/core";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  createBooking,
  createMeetingType,
  getOrganizerProfile,
  listAvailableSlots,
  listBookings,
  listMeetingTypes,
} from "./api/generated";
import type { Booking, MeetingType, OrganizerProfile, Slot } from "./api/generated";
import { App } from "./App";

vi.mock("./api/generated", () => ({
  listMeetingTypes: vi.fn<typeof import("./api/generated").listMeetingTypes>(),
  getOrganizerProfile: vi.fn<typeof import("./api/generated").getOrganizerProfile>(),
  createMeetingType: vi.fn<typeof import("./api/generated").createMeetingType>(),
  listAvailableSlots: vi.fn<typeof import("./api/generated").listAvailableSlots>(),
  createBooking: vi.fn<typeof import("./api/generated").createBooking>(),
  listBookings: vi.fn<typeof import("./api/generated").listBookings>(),
}));

const mockedListMeetingTypes = vi.mocked(listMeetingTypes);
const mockedGetOrganizerProfile = vi.mocked(getOrganizerProfile);
const mockedCreateMeetingType = vi.mocked(createMeetingType);
const mockedListAvailableSlots = vi.mocked(listAvailableSlots);
const mockedCreateBooking = vi.mocked(createBooking);
const mockedListBookings = vi.mocked(listBookings);

const EMPTY_RESPONSE = { data: { items: [] }, error: undefined };
const LOAD_ERROR_MESSAGE = "Не удалось выполнить запрос. Попробуйте ещё раз";
const EMPTY_STATE_MESSAGE = "Типов встреч пока нет — загляните позже";

const DEFAULT_PROFILE: OrganizerProfile = {
  timezone: "UTC",
  workingDays: [1, 2, 3, 4, 5],
  workStart: "09:00",
  workEnd: "17:00",
  slotStepMinutes: 30,
  windowDays: 14,
  minDurationMinutes: 15,
  maxDurationMinutes: 240,
  durationStepMinutes: 15,
};
const PROFILE_RESPONSE = { data: DEFAULT_PROFILE, error: undefined };

const CONSULTATION: MeetingType = {
  id: "8f14e45f-ea3d-4f3a-9c2b-1d2e3f4a5b6c",
  title: "Консультация",
  description: "Разбор задачи",
  durationMinutes: 30,
  createdAt: "2026-12-09T10:00:00Z",
};

function renderAt(path: string) {
  return render(
    <MantineProvider env="test">
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </MantineProvider>,
  );
}

function mockResolvedReady() {
  mockedGetOrganizerProfile.mockResolvedValueOnce(PROFILE_RESPONSE);
  mockedListMeetingTypes.mockResolvedValueOnce(EMPTY_RESPONSE);
}

beforeEach(() => {
  mockedListMeetingTypes.mockReset();
  mockedListMeetingTypes.mockResolvedValue(EMPTY_RESPONSE);
  mockedGetOrganizerProfile.mockReset();
  mockedGetOrganizerProfile.mockResolvedValue(PROFILE_RESPONSE);
  mockedCreateMeetingType.mockReset();
  mockedListAvailableSlots.mockReset();
  mockedListAvailableSlots.mockResolvedValue({ data: { items: [] }, error: undefined });
  mockedCreateBooking.mockReset();
  mockedListBookings.mockReset();
  mockedListBookings.mockResolvedValue({ data: { items: [] }, error: undefined });
});

afterEach(() => {
  document.title = "";
});

function expectHomeLink() {
  expect(screen.getByRole("link", { name: "На главную" })).toHaveAttribute("href", "/");
}

describe("App", () => {
  it("renders the landing page at /", () => {
    renderAt("/");

    expect(
      screen.getByRole("heading", { level: 1, name: "Календарь звонков" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText(
        "Опубликуйте свободное время и дайте гостям записаться на звонок без регистрации.",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 2, name: "Как это работает" })).toBeInTheDocument();
    expect(screen.getByText("Организатор создаёт тип встречи")).toBeInTheDocument();
    expect(screen.getByText("Гость выбирает свободный слот")).toBeInTheDocument();
    expect(screen.getByText("Бронь появляется в списке организатора")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Записаться на звонок" })).toHaveAttribute(
      "href",
      "/book",
    );
    expect(screen.getByRole("link", { name: "Я организатор" })).toHaveAttribute(
      "href",
      "/organizer",
    );
    expect(document.title).toBe("Календарь звонков");
  });

  it("shows a loader while meeting types are loading at /book", () => {
    mockedListMeetingTypes.mockReturnValue(new Promise<never>(() => {}));

    renderAt("/book");

    expect(screen.getByRole("heading", { level: 1, name: "Запись на звонок" })).toBeInTheDocument();
    expect(screen.getByText("Загрузка типов встреч…")).toBeInTheDocument();
    expect(screen.getByRole("status")).toBeInTheDocument();
    expect(document.title).toBe("Запись на звонок — Календарь звонков");
  });

  it("shows the empty state at /book when there are no meeting types", async () => {
    renderAt("/book");

    expect(await screen.findByText(EMPTY_STATE_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Организатор ещё не опубликовал доступное время")).toBeInTheDocument();
    expect(screen.queryByText("Дата и время")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Далее" })).not.toBeInTheDocument();
    expectHomeLink();
    expect(document.title).toBe("Запись на звонок — Календарь звонков");
  });

  it("shows the meeting types list at /book when meeting types exist", async () => {
    mockedListMeetingTypes.mockResolvedValue({
      data: {
        items: [
          {
            id: "8f14e45f-ea3d-4f3a-9c2b-1d2e3f4a5b6c",
            title: "Консультация",
            description: "Разбор задачи",
            durationMinutes: 30,
            createdAt: "2026-12-09T10:00:00Z",
          },
        ],
      },
      error: undefined,
    });

    renderAt("/book");

    expect(
      await screen.findByRole("heading", { level: 2, name: "Консультация" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Разбор задачи")).toBeInTheDocument();
    expect(screen.getByText("30 мин")).toBeInTheDocument();
  });

  it("shows a fallback error and retries at /book", async () => {
    const user = userEvent.setup();
    mockedListMeetingTypes.mockResolvedValueOnce({
      data: undefined,
      error: { code: "INTERNAL_ERROR", message: "Внутренняя ошибка сервера" },
    });

    renderAt("/book");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Ошибка загрузки")).toBeInTheDocument();

    mockedListMeetingTypes.mockResolvedValueOnce(EMPTY_RESPONSE);
    await user.click(screen.getByRole("button", { name: "Повторить" }));

    expect(await screen.findByText(EMPTY_STATE_MESSAGE)).toBeInTheDocument();
    expect(mockedListMeetingTypes).toHaveBeenCalledTimes(2);
  });

  it("shows a fallback error on a network failure at /book", async () => {
    mockedListMeetingTypes.mockRejectedValueOnce(new Error("network unavailable"));

    renderAt("/book");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Повторить" })).toBeInTheDocument();
  });

  it("shows the generic fallback for an unknown error code at /book and retries", async () => {
    const user = userEvent.setup();
    mockedListMeetingTypes.mockResolvedValueOnce({
      data: undefined,
      error: { code: "UNKNOWN_ERROR", message: "Секретная деталь" },
    } as never);

    renderAt("/book");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.queryByText("Секретная деталь")).not.toBeInTheDocument();

    mockedListMeetingTypes.mockResolvedValueOnce(EMPTY_RESPONSE);
    await user.click(screen.getByRole("button", { name: "Повторить" }));
    expect(await screen.findByText(EMPTY_STATE_MESSAGE)).toBeInTheDocument();
  });

  it("shows the generic fallback for a non-JSON response at /book", async () => {
    mockedListMeetingTypes.mockResolvedValueOnce({
      data: undefined,
      error: "<html>Bad Gateway</html>",
    } as never);

    renderAt("/book");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.queryByText("<html>Bad Gateway</html>")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Повторить" })).toBeInTheDocument();
  });

  it("navigates from the empty state to the home page without a reload", async () => {
    const user = userEvent.setup();
    renderAt("/book");

    await screen.findByText(EMPTY_STATE_MESSAGE);
    await user.click(screen.getByRole("link", { name: "На главную" }));

    await waitFor(() => {
      expect(
        screen.getByRole("heading", { level: 1, name: "Календарь звонков" }),
      ).toBeInTheDocument();
    });
    expect(document.title).toBe("Календарь звонков");
  });

  it("renders the organizer cabinet tabs and empty states at /organizer", async () => {
    const user = userEvent.setup();
    renderAt("/organizer");

    expect(
      screen.getByRole("heading", { level: 1, name: "Кабинет организатора" }),
    ).toBeInTheDocument();
    expect(document.title).toBe("Кабинет организатора — Календарь звонков");

    expect(
      await screen.findByText(
        "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
      ),
    ).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Типы встреч" })).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Предстоящие встречи" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Создать тип встречи" })).toBeInTheDocument();
    expect(mockedGetOrganizerProfile).toHaveBeenCalledTimes(1);
    expect(mockedListMeetingTypes).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole("tab", { name: "Предстоящие встречи" }));
    expect(
      screen.getByText("Предстоящих встреч нет. Записи появятся, когда гости забронируют слоты"),
    ).toBeInTheDocument();
  });

  it("shows meeting types in creation order at /organizer without ids", async () => {
    const items: MeetingType[] = [
      {
        id: "11111111-1111-4111-8111-111111111111",
        title: "Знакомство",
        description: "Короткий звонок",
        durationMinutes: 15,
        createdAt: "2026-12-10T09:00:00Z",
      },
      {
        id: "22222222-2222-4222-8222-222222222222",
        title: "Консультация",
        description: "Разбор задачи",
        durationMinutes: 30,
        createdAt: "2026-12-12T14:30:00Z",
      },
      {
        id: "33333333-3333-4333-8333-333333333333",
        title: "Глубокий разбор",
        description: "Архитектура и код-ревью",
        durationMinutes: 60,
        createdAt: "2026-12-15T11:45:00Z",
      },
    ];
    mockedListMeetingTypes.mockResolvedValue({ data: { items }, error: undefined });

    renderAt("/organizer");

    const table = await screen.findByRole("table");
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(items.length + 1);
    items.forEach((item, index) => {
      const row = rows[index + 1];
      expect(within(row).getByText(item.title)).toBeInTheDocument();
      expect(within(row).getByText(item.description)).toBeInTheDocument();
      expect(within(row).getByText(`${item.durationMinutes} мин`)).toBeInTheDocument();
      expect(row).not.toHaveTextContent(item.id);
    });
    expect(screen.queryByText(items[0].id)).not.toBeInTheDocument();
  });

  it("validates the meeting type form inline and keeps entered values", async () => {
    const user = userEvent.setup();
    renderAt("/organizer");

    await screen.findByText(
      "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
    );
    await user.click(screen.getByRole("button", { name: "Создать тип встречи" }));

    const dialog = await screen.findByRole("dialog");
    await user.click(within(dialog).getByRole("button", { name: "Создать тип встречи" }));
    expect(within(dialog).getByText("Укажите название")).toBeInTheDocument();
    expect(within(dialog).getByText("Укажите описание")).toBeInTheDocument();

    const titleInput = within(dialog).getByLabelText("Название");
    const descriptionInput = within(dialog).getByLabelText("Описание");
    const durationInput = within(dialog).getByLabelText("Длительность, минуты");
    await user.type(titleInput, "  Консультация  ");
    await user.type(descriptionInput, "Разбор задачи");
    await user.clear(durationInput);
    await user.type(durationInput, "20");
    await user.click(within(dialog).getByRole("button", { name: "Создать тип встречи" }));

    expect(
      within(dialog).getByText("Длительность — от 15 до 240 минут, кратно 15"),
    ).toBeInTheDocument();
    expect(titleInput).toHaveValue("  Консультация  ");
    expect(descriptionInput).toHaveValue("Разбор задачи");
    expect(durationInput).toHaveValue("20");
    expect(mockedCreateMeetingType).not.toHaveBeenCalled();
  });

  it("creates a meeting type, closes the modal and shows a success alert", async () => {
    const user = userEvent.setup();
    const created: MeetingType = {
      id: "44444444-4444-4444-8444-444444444444",
      title: "Стратегия",
      description: "План развития",
      durationMinutes: 60,
      createdAt: "2026-12-20T12:00:00Z",
    };
    mockedListMeetingTypes.mockResolvedValue({ data: { items: [CONSULTATION] }, error: undefined });
    mockedCreateMeetingType.mockResolvedValue({ data: created, error: undefined });

    renderAt("/organizer");

    await screen.findByText("Разбор задачи");
    await user.click(screen.getByRole("button", { name: "Создать тип встречи" }));

    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByLabelText("Название"), "  Стратегия  ");
    await user.type(within(dialog).getByLabelText("Описание"), "  План развития  ");
    const durationInput = within(dialog).getByLabelText("Длительность, минуты");
    await user.clear(durationInput);
    await user.type(durationInput, "60");
    await user.click(within(dialog).getByRole("button", { name: "Создать тип встречи" }));

    expect(mockedCreateMeetingType).toHaveBeenCalledWith({
      body: {
        title: "Стратегия",
        description: "План развития",
        durationMinutes: 60,
      },
    });
    expect(await screen.findByText("Тип встречи создан")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    const table = screen.getByRole("table");
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(3);
    expect(within(rows[1]).getByText("Консультация")).toBeInTheDocument();
    expect(within(rows[2]).getByText("Стратегия")).toBeInTheDocument();
  });

  it("keeps the form values and shows the server error when creation fails", async () => {
    const user = userEvent.setup();
    mockedCreateMeetingType.mockResolvedValue({
      data: undefined,
      error: { code: "VALIDATION_ERROR", message: "Укажите название" },
    });

    renderAt("/organizer");
    await screen.findByText(
      "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
    );
    await user.click(screen.getByRole("button", { name: "Создать тип встречи" }));

    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByLabelText("Название"), "Консультация");
    await user.type(within(dialog).getByLabelText("Описание"), "Разбор задачи");
    await user.click(within(dialog).getByRole("button", { name: "Создать тип встречи" }));

    expect(await within(dialog).findByText("Укажите название")).toBeInTheDocument();
    expect(within(dialog).getByLabelText("Название")).toHaveValue("Консультация");
    expect(within(dialog).getByLabelText("Описание")).toHaveValue("Разбор задачи");
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.queryByText("Тип встречи создан")).not.toBeInTheDocument();
  });

  it("uses calendar params from the organizer profile in the form", async () => {
    const user = userEvent.setup();
    const customProfile: OrganizerProfile = {
      ...DEFAULT_PROFILE,
      minDurationMinutes: 30,
      maxDurationMinutes: 120,
      durationStepMinutes: 30,
    };
    mockedGetOrganizerProfile.mockResolvedValue({ data: customProfile, error: undefined });

    renderAt("/organizer");
    await screen.findByText(
      "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
    );
    await user.click(screen.getByRole("button", { name: "Создать тип встречи" }));

    const dialog = await screen.findByRole("dialog");
    const durationInput = within(dialog).getByLabelText("Длительность, минуты");
    expect(within(dialog).getByText("От 30 до 120, кратно 30")).toBeInTheDocument();
    expect(durationInput).toHaveValue("30");

    await user.type(within(dialog).getByLabelText("Название"), "Консультация");
    await user.type(within(dialog).getByLabelText("Описание"), "Разбор задачи");
    await user.clear(durationInput);
    await user.type(durationInput, "45");
    await user.click(within(dialog).getByRole("button", { name: "Создать тип встречи" }));
    expect(
      within(dialog).getByText("Длительность — от 30 до 120 минут, кратно 30"),
    ).toBeInTheDocument();
  });

  it("shows a fallback error and retries loading the organizer cabinet", async () => {
    const user = userEvent.setup();
    mockedGetOrganizerProfile.mockResolvedValueOnce({ data: undefined, error: new Error("boom") });

    renderAt("/organizer");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Ошибка загрузки")).toBeInTheDocument();

    mockResolvedReady();
    await user.click(screen.getByRole("button", { name: "Повторить" }));

    expect(
      await screen.findByText(
        "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
      ),
    ).toBeInTheDocument();
    expect(mockedGetOrganizerProfile).toHaveBeenCalledTimes(2);
    expect(mockedListMeetingTypes).toHaveBeenCalledTimes(2);
  });

  it("renders the not found page for an unknown path", () => {
    renderAt("/unknown");

    expect(
      screen.getByRole("heading", { level: 1, name: "Страница не найдена" }),
    ).toBeInTheDocument();
    expectHomeLink();
    expect(document.title).toBe("Страница не найдена — Календарь звонков");
    expect(mockedListMeetingTypes).not.toHaveBeenCalled();
  });
});

const SLOT_1030: Slot = {
  start: "2026-12-09T10:30:00Z",
  end: "2026-12-09T11:00:00Z",
};
const SLOT_1100: Slot = {
  start: "2026-12-09T11:00:00Z",
  end: "2026-12-09T11:30:00Z",
};

function mockWizardReady() {
  mockedGetOrganizerProfile.mockResolvedValue(PROFILE_RESPONSE);
  mockedListMeetingTypes.mockResolvedValue({
    data: { items: [CONSULTATION] },
    error: undefined,
  });
}

async function openDateTimeStep(user: ReturnType<typeof userEvent.setup>) {
  renderAt("/book");
  await screen.findByRole("radio", { name: /Консультация/ });
  await user.click(screen.getByRole("radio", { name: /Консультация/ }));
  await user.click(screen.getByRole("button", { name: "Далее" }));
}

describe("Book wizard", () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T10:00:00Z"));
    mockWizardReady();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("shows the type step with radio details and disabled next until selection", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValue({
      data: { items: [SLOT_1030] },
      error: undefined,
    });
    renderAt("/book");

    expect(
      await screen.findByRole("heading", { level: 2, name: "Консультация" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Разбор задачи")).toBeInTheDocument();
    expect(screen.getByText("30 мин")).toBeInTheDocument();
    expect(screen.getByText("Тип встречи")).toBeInTheDocument();
    expect(screen.getByText("Дата и время")).toBeInTheDocument();
    expect(screen.getByText("Данные гостя")).toBeInTheDocument();
    expect(screen.getByText("Подтверждение")).toBeInTheDocument();
    expect(document.title).toBe("Запись на звонок — Календарь звонков");

    const nextButton = screen.getByRole("button", { name: "Далее" });
    expect(nextButton).toBeDisabled();

    await user.click(screen.getByRole("radio", { name: /Консультация/ }));
    expect(nextButton).toBeEnabled();

    await user.click(nextButton);
    expect(
      await screen.findByText("Выберите день, чтобы увидеть свободные слоты"),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Назад" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Далее" })).toBeDisabled();
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(1);
    expect(mockedListAvailableSlots).toHaveBeenCalledWith({
      path: { meetingTypeId: CONSULTATION.id },
    });
  });

  it("shows 14 days, disables weekends and goes back to type selection", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValue({
      data: { items: [SLOT_1030] },
      error: undefined,
    });
    await openDateTimeStep(user);

    expect(screen.getByRole("radio", { name: "ср, 9 дек" })).toBeEnabled();
    expect(screen.getByRole("radio", { name: "чт, 10 дек" })).toBeEnabled();
    expect(screen.getByRole("radio", { name: "пт, 11 дек" })).toBeEnabled();
    expect(screen.getByRole("radio", { name: "сб, 12 дек" })).toBeDisabled();
    expect(screen.getByRole("radio", { name: "вс, 13 дек" })).toBeDisabled();
    expect(screen.getByRole("radio", { name: "вт, 22 дек" })).toBeInTheDocument();
    expect(screen.queryByRole("radio", { name: "ср, 23 дек" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Назад" }));
    expect(screen.getByRole("radio", { name: /Консультация/ })).toBeInTheDocument();
    expect(
      screen.queryByText("Выберите день, чтобы увидеть свободные слоты"),
    ).not.toBeInTheDocument();
  });

  it("loads the whole window once, groups slots by day, applies selection and switches days", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValue({
      data: {
        items: [
          SLOT_1030,
          SLOT_1100,
          {
            start: "2026-12-10T09:00:00Z",
            end: "2026-12-10T09:30:00Z",
          },
        ],
      },
      error: undefined,
    });

    await openDateTimeStep(user);
    await screen.findByRole("radio", { name: "ср, 9 дек" });
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(1);
    expect(mockedListAvailableSlots).toHaveBeenCalledWith({
      path: { meetingTypeId: CONSULTATION.id },
    });

    await user.click(screen.getByRole("radio", { name: "ср, 9 дек" }));

    const slotButton = await screen.findByRole("button", { name: "10:30 UTC" });
    expect(screen.getByRole("button", { name: "11:00 UTC" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Далее" })).toBeDisabled();

    await user.click(slotButton);
    expect(slotButton).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Далее" })).toBeEnabled();

    await user.click(screen.getByRole("radio", { name: "чт, 10 дек" }));
    expect(await screen.findByRole("button", { name: "09:00 UTC" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "10:30 UTC" })).not.toBeInTheDocument();
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Далее" })).toBeDisabled();

    await user.click(screen.getByRole("button", { name: "09:00 UTC" }));
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByLabelText("Имя гостя")).toBeInTheDocument();
    expect(screen.getByLabelText("Email гостя")).toBeInTheDocument();
  });

  it("shows an info alert when no slots are available in the whole window", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValue({ data: { items: [] }, error: undefined });

    await openDateTimeStep(user);

    expect(
      await screen.findByText("На ближайшие 14 дней свободных слотов нет"),
    ).toBeInTheDocument();
    expect(screen.getByText("…или загляните позже")).toBeInTheDocument();
    expect(screen.queryByRole("radio", { name: "ср, 9 дек" })).not.toBeInTheDocument();
    expect(screen.queryByText("Дата (UTC)")).not.toBeInTheDocument();
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(1);
    expect(mockedListAvailableSlots).toHaveBeenCalledWith({
      path: { meetingTypeId: CONSULTATION.id },
    });

    await user.click(screen.getByRole("button", { name: "Выбрать другой тип встречи" }));
    expect(screen.getByRole("radio", { name: /Консультация/ })).not.toBeChecked();
    expect(screen.getByRole("button", { name: "Далее" })).toBeDisabled();
  });

  it("shows an empty day message while keeping day navigation", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValue({
      data: {
        items: [
          {
            start: "2026-12-10T09:00:00Z",
            end: "2026-12-10T09:30:00Z",
          },
        ],
      },
      error: undefined,
    });

    await openDateTimeStep(user);
    await user.click(await screen.findByRole("radio", { name: "ср, 9 дек" }));

    expect(
      screen.getByText("На этот день свободных слотов нет. Попробуйте другой"),
    ).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "чт, 10 дек" })).toBeEnabled();

    await user.click(screen.getByRole("radio", { name: "чт, 10 дек" }));
    expect(await screen.findByRole("button", { name: "09:00 UTC" })).toBeInTheDocument();
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(1);
  });

  it("shows a loader while slots are loading", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockReturnValue(new Promise<never>(() => {}));

    await openDateTimeStep(user);

    expect(await screen.findByText("Загрузка слотов…")).toBeInTheDocument();
    expect(screen.getByRole("status")).toBeInTheDocument();
  });

  it("shows a fallback error and retries loading slots", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValueOnce({
      data: undefined,
      error: { code: "INTERNAL_ERROR", message: "Внутренняя ошибка сервера" },
    });

    await openDateTimeStep(user);

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Ошибка загрузки")).toBeInTheDocument();

    mockedListAvailableSlots.mockResolvedValueOnce({
      data: { items: [SLOT_1030] },
      error: undefined,
    });
    await user.click(screen.getByRole("button", { name: "Повторить" }));

    await screen.findByRole("radio", { name: "ср, 9 дек" });
    await user.click(screen.getByRole("radio", { name: "ср, 9 дек" }));
    expect(await screen.findByRole("button", { name: "10:30 UTC" })).toBeInTheDocument();
    expect(mockedListAvailableSlots).toHaveBeenCalledTimes(2);
    expect(mockedListAvailableSlots).toHaveBeenLastCalledWith({
      path: { meetingTypeId: CONSULTATION.id },
    });
  });

  it.each([
    ["an unknown error code", { code: "UNKNOWN_ERROR", message: "Секретная деталь" }],
    ["a non-JSON response", "<html>Bad Gateway</html>"],
    ["a network failure", new Error("network unavailable")],
  ])("shows the generic fallback for slots on %s", async (_label, error) => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockResolvedValueOnce({ data: undefined, error } as never);

    await openDateTimeStep(user);

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.queryByText("Секретная деталь")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Повторить" })).toBeInTheDocument();
  });

  it("shows a fallback error when the organizer profile fails to load", async () => {
    mockedGetOrganizerProfile.mockResolvedValueOnce({
      data: undefined,
      error: new Error("boom"),
    });

    renderAt("/book");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Ошибка загрузки")).toBeInTheDocument();
    expect(screen.queryByRole("radio", { name: /Консультация/ })).not.toBeInTheDocument();
  });
});

const BOOKING_1030: Booking = {
  id: "c9f0f895-fb98-4b2f-8c1a-2b3c4d5e6f70",
  meetingTypeId: CONSULTATION.id,
  meetingTypeTitle: "Консультация",
  start: "2026-12-09T10:30:00Z",
  end: "2026-12-09T11:00:00Z",
  guestName: "Иван Петров",
  guestEmail: "ivan@example.com",
  createdAt: "2026-12-09T10:00:00Z",
};

async function openGuestStep(
  user: ReturnType<typeof userEvent.setup>,
  slots: Slot[] = [SLOT_1030, SLOT_1100],
) {
  mockedListAvailableSlots.mockResolvedValue({ data: { items: slots }, error: undefined });
  await openDateTimeStep(user);
  await user.click(screen.getByRole("radio", { name: "ср, 9 дек" }));
  await user.click(await screen.findByRole("button", { name: "10:30 UTC" }));
  await user.click(screen.getByRole("button", { name: "Далее" }));
}

describe("Book guest and confirmation steps", () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-12-09T10:00:00Z"));
    mockWizardReady();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("shows the selection summary and validates guest fields inline while keeping values", async () => {
    const user = userEvent.setup();
    await openGuestStep(user);

    expect(screen.getByText("Консультация")).toBeInTheDocument();
    expect(screen.getByText("ср, 9 дек 2026")).toBeInTheDocument();
    expect(screen.getByText("10:30 UTC – 11:00 UTC")).toBeInTheDocument();
    expect(screen.getByText("30 мин")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Укажите имя гостя")).toBeInTheDocument();
    expect(screen.getByText("Укажите email гостя")).toBeInTheDocument();
    expect(mockedCreateBooking).not.toHaveBeenCalled();

    const nameInput = screen.getByLabelText("Имя гостя");
    const emailInput = screen.getByLabelText("Email гостя");
    await user.type(nameInput, "  Иван Петров  ");
    await user.type(emailInput, "ivan@example");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Укажите корректный email")).toBeInTheDocument();
    expect(nameInput).toHaveValue("  Иван Петров  ");
    expect(emailInput).toHaveValue("ivan@example");
    expect(screen.getByText("Данные гостя")).toBeInTheDocument();

    fireEvent.change(nameInput, { target: { value: "Иван\tПетров" } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Имя гостя содержит недопустимые символы")).toBeInTheDocument();
    expect(nameInput).toHaveValue("Иван\tПетров");

    fireEvent.change(nameInput, { target: { value: "я".repeat(101) } });
    fireEvent.change(emailInput, { target: { value: "а".repeat(243) + "@example.com" } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Имя гостя не должно превышать 100 символов")).toBeInTheDocument();
    expect(screen.getByText("Email гостя не должен превышать 254 символа")).toBeInTheDocument();
    expect(mockedCreateBooking).not.toHaveBeenCalled();

    fireEvent.change(nameInput, { target: { value: "  Иван Петров  " } });
    fireEvent.change(emailInput, { target: { value: "  ivan@example.com  " } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByRole("button", { name: "Подтвердить запись" })).toBeInTheDocument();
    expect(screen.getByText("Иван Петров")).toBeInTheDocument();
    expect(screen.getByText("ivan@example.com")).toBeInTheDocument();
  });

  it("creates a booking, shows the confirmation alert and resets the wizard", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({ data: BOOKING_1030, error: undefined });
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "  Иван Петров  ");
    await user.type(screen.getByLabelText("Email гостя"), "  ivan@example.com  ");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(mockedCreateBooking).toHaveBeenCalledWith({
      body: {
        meetingTypeId: CONSULTATION.id,
        start: SLOT_1030.start,
        guestName: "Иван Петров",
        guestEmail: "ivan@example.com",
      },
    });
    expect(await screen.findByText("Бронь подтверждена")).toBeInTheDocument();
    expect(screen.getByText("Консультация")).toBeInTheDocument();
    expect(screen.getByText("ср, 9 дек 2026")).toBeInTheDocument();
    expect(screen.getByText("10:30 UTC – 11:00 UTC")).toBeInTheDocument();
    expect(screen.getByText("Иван Петров")).toBeInTheDocument();
    expect(screen.getByText("ivan@example.com")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Записаться ещё раз" }));
    expect(screen.getByRole("radio", { name: /Консультация/ })).not.toBeChecked();
    expect(screen.queryByText("Бронь подтверждена")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Имя гостя")).not.toBeInTheDocument();
  });

  it("returns to slot selection on 409 conflict, refetches slots and keeps guest values", async () => {
    const user = userEvent.setup();
    mockedListAvailableSlots.mockReset();
    mockedListAvailableSlots.mockResolvedValueOnce({
      data: { items: [SLOT_1030, SLOT_1100] },
      error: undefined,
    });
    mockedListAvailableSlots.mockResolvedValueOnce({
      data: { items: [SLOT_1100] },
      error: undefined,
    });
    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: { code: "SLOT_TAKEN", message: "Выбранное время уже занято" },
    });

    await openDateTimeStep(user);
    await user.click(screen.getByRole("radio", { name: "ср, 9 дек" }));
    await user.click(await screen.findByRole("button", { name: "10:30 UTC" }));
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    fireEvent.change(screen.getByLabelText("Заметка"), { target: { value: "Тема разговора" } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText("Выбранное время уже занято")).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "ср, 9 дек" })).toBeChecked();
    await waitFor(() => {
      expect(mockedListAvailableSlots).toHaveBeenCalledTimes(2);
    });
    expect(mockedListAvailableSlots).toHaveBeenLastCalledWith({
      path: { meetingTypeId: CONSULTATION.id },
    });
    await waitFor(() => {
      expect(screen.queryByRole("button", { name: "10:30 UTC" })).not.toBeInTheDocument();
    });
    expect(screen.getByRole("button", { name: "11:00 UTC" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Далее" })).toBeDisabled();

    await user.click(screen.getByRole("button", { name: "11:00 UTC" }));
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByLabelText("Имя гостя")).toHaveValue("Иван");
    expect(screen.getByLabelText("Email гостя")).toHaveValue("ivan@example.com");
    expect(screen.getByLabelText("Заметка")).toHaveValue("Тема разговора");
    expect(screen.getByText("11:00 UTC – 11:30 UTC")).toBeInTheDocument();
  });

  it("shows note preview, sends normalized guestNote and shows it in confirmation", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({
      data: { ...BOOKING_1030, guestNote: "Тема разговора\nВторой вопрос" },
      error: undefined,
    });
    await openGuestStep(user);

    const noteInput = screen.getByLabelText("Заметка");
    expect(noteInput.tagName).toBe("TEXTAREA");
    await user.type(screen.getByLabelText("Имя гостя"), "Иван Петров");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    fireEvent.change(noteInput, {
      target: { value: "  Тема разговора\r\nВторой вопрос  " },
    });
    await user.click(screen.getByRole("button", { name: "Далее" }));

    expect(
      screen.getByText(
        (_content, element) =>
          element?.tagName === "P" && element.textContent === "Тема разговора\nВторой вопрос",
      ),
    ).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(mockedCreateBooking).toHaveBeenCalledWith({
      body: {
        meetingTypeId: CONSULTATION.id,
        start: SLOT_1030.start,
        guestName: "Иван Петров",
        guestEmail: "ivan@example.com",
        guestNote: "Тема разговора\nВторой вопрос",
      },
    });
    expect(await screen.findByText("Бронь подтверждена")).toBeInTheDocument();
    expect(
      screen.getByText(
        (_content, element) =>
          element?.tagName === "P" && element.textContent === "Тема разговора\nВторой вопрос",
      ),
    ).toBeInTheDocument();
  });

  it("omits guestNote from the request and confirmation when the note is blank", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({ data: BOOKING_1030, error: undefined });
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "Иван Петров");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    fireEvent.change(screen.getByLabelText("Заметка"), { target: { value: "   \r\n  " } });
    await user.click(screen.getByRole("button", { name: "Далее" }));

    expect(screen.queryByText("   ")).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(mockedCreateBooking).toHaveBeenCalledWith({
      body: {
        meetingTypeId: CONSULTATION.id,
        start: SLOT_1030.start,
        guestName: "Иван Петров",
        guestEmail: "ivan@example.com",
      },
    });
  });

  it("validates the note inline and shows a server note validation error on the field", async () => {
    const user = userEvent.setup();
    await openGuestStep(user);

    const noteInput = screen.getByLabelText("Заметка");
    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");

    fireEvent.change(noteInput, { target: { value: "я".repeat(501) } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Заметка не должна превышать 500 символов")).toBeInTheDocument();
    expect(mockedCreateBooking).not.toHaveBeenCalled();

    fireEvent.change(noteInput, { target: { value: "Текст\tс табуляцией" } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    expect(screen.getByText("Заметка содержит недопустимые символы")).toBeInTheDocument();

    fireEvent.change(noteInput, { target: { value: "Корректная заметка" } });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: { code: "VALIDATION_ERROR", message: "Заметка содержит недопустимые символы" },
    });
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText("Заметка содержит недопустимые символы")).toBeInTheDocument();
    expect(screen.getByLabelText("Заметка")).toHaveValue("Корректная заметка");

    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: { code: "VALIDATION_ERROR", message: "Заметка не должна превышать 500 символов" },
    });
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));
    expect(await screen.findByText("Заметка не должна превышать 500 символов")).toBeInTheDocument();
    expect(screen.getByLabelText("Заметка")).toHaveValue("Корректная заметка");
  });

  it("treats a stale slot error as a conflict and refetches slots", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: {
        code: "SLOT_OUT_OF_WINDOW",
        message: "Старт вне рабочих часов или 14-дневного окна",
      },
    });
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText("Выбранное время уже занято")).toBeInTheDocument();
    await waitFor(() => {
      expect(mockedListAvailableSlots).toHaveBeenCalledTimes(2);
    });
    expect(screen.queryByText("Подтвердить запись")).not.toBeInTheDocument();
  });

  it("shows a fallback error when booking creation fails with 500", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: { code: "INTERNAL_ERROR", message: "Внутренняя ошибка сервера" },
    });
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Подтвердить запись" })).toBeInTheDocument();
    expect(screen.getByText("ivan@example.com")).toBeInTheDocument();
  });

  it.each([
    ["an unknown error code", { code: "UNKNOWN_ERROR", message: "Секретная деталь" }],
    ["a non-JSON response", "<html>Bad Gateway</html>"],
    ["a network failure", new Error("network unavailable")],
  ])("shows the generic fallback when booking creation fails with %s", async (_label, error) => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({ data: undefined, error } as never);
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.queryByText("Секретная деталь")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Подтвердить запись" })).toBeInTheDocument();
  });

  it("shows the server validation message for a known booking error", async () => {
    const user = userEvent.setup();
    mockedCreateBooking.mockResolvedValue({
      data: undefined,
      error: { code: "VALIDATION_ERROR", message: "Укажите имя гостя" },
    });
    await openGuestStep(user);

    await user.type(screen.getByLabelText("Имя гостя"), "Иван");
    await user.type(screen.getByLabelText("Email гостя"), "ivan@example.com");
    await user.click(screen.getByRole("button", { name: "Далее" }));
    await user.click(screen.getByRole("button", { name: "Подтвердить запись" }));

    expect(await screen.findByText("Укажите имя гостя")).toBeInTheDocument();
    expect(screen.getByLabelText("Имя гостя")).toBeInTheDocument();
  });
});

const SECOND_TYPE: MeetingType = {
  id: "22222222-2222-4222-8222-222222222222",
  title: "Разработка",
  description: "Обсуждение кода",
  durationMinutes: 60,
  createdAt: "2026-12-10T09:00:00Z",
};

const BOOKING_LATER: Booking = {
  id: "44444444-4444-4444-8444-444444444444",
  meetingTypeId: SECOND_TYPE.id,
  meetingTypeTitle: "Разработка",
  start: "2026-12-09T11:00:00Z",
  end: "2026-12-09T12:00:00Z",
  guestName: "Мария",
  guestEmail: "maria@example.com",
  createdAt: "2026-12-09T10:00:00Z",
};

function badgeRoot(element: HTMLElement): HTMLElement {
  return element.closest(".mantine-Badge-root") ?? element;
}

describe("Organizer upcoming meetings", () => {
  it("loads upcoming bookings, sorts them by start and shows badges and guest data without actions", async () => {
    const user = userEvent.setup();
    mockedListMeetingTypes.mockResolvedValue({
      data: { items: [CONSULTATION, SECOND_TYPE] },
      error: undefined,
    });
    mockedListBookings.mockResolvedValue({
      data: { items: [BOOKING_LATER, BOOKING_1030] },
      error: undefined,
    });

    renderAt("/organizer");
    await screen.findByText("Разбор задачи");
    expect(mockedListBookings).toHaveBeenCalledWith({ query: { upcoming: true } });

    const typesTable = screen.getByRole("table");
    const consultationBadgeBefore = badgeRoot(within(typesTable).getByText("Консультация"));
    const consultationSignature = `${consultationBadgeBefore.className}|${consultationBadgeBefore.getAttribute("style") ?? ""}`;

    await user.click(screen.getByRole("tab", { name: "Предстоящие встречи" }));
    const table = screen.getByRole("table");
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(3);

    const firstRow = rows[1];
    expect(within(firstRow).getByText("Консультация")).toBeInTheDocument();
    expect(firstRow).toHaveTextContent(/9 дек/);
    expect(firstRow).toHaveTextContent("10:30–11:00 UTC");
    expect(within(firstRow).getByText("Иван Петров")).toBeInTheDocument();
    expect(within(firstRow).getByText("ivan@example.com")).toBeInTheDocument();
    const consultationBadge = badgeRoot(within(firstRow).getByText("Консультация"));
    expect(`${consultationBadge.className}|${consultationBadge.getAttribute("style") ?? ""}`).toBe(
      consultationSignature,
    );

    const secondRow = rows[2];
    expect(within(secondRow).getByText("Разработка")).toBeInTheDocument();
    expect(secondRow).toHaveTextContent(/9 дек/);
    expect(secondRow).toHaveTextContent("11:00–12:00 UTC");
    expect(within(secondRow).getByText("Мария")).toBeInTheDocument();
    expect(within(secondRow).getByText("maria@example.com")).toBeInTheDocument();
    expect(within(table).queryAllByRole("button")).toHaveLength(0);
    expect(within(table).queryAllByRole("link")).toHaveLength(0);
  });

  it("shows the guest note as literal text with line breaks when present and nothing when absent", async () => {
    const user = userEvent.setup();
    const note = "Обсудить запуск\n<b>HTML</b> и *Markdown*";
    const bookingWithNote: Booking = { ...BOOKING_1030, guestNote: note };
    mockedListMeetingTypes.mockResolvedValue({
      data: { items: [CONSULTATION, SECOND_TYPE] },
      error: undefined,
    });
    mockedListBookings.mockResolvedValue({
      data: { items: [bookingWithNote, BOOKING_LATER] },
      error: undefined,
    });

    renderAt("/organizer");
    await screen.findByText("Разбор задачи");
    await user.click(screen.getByRole("tab", { name: "Предстоящие встречи" }));

    const table = screen.getByRole("table");
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(3);
    const noteElement = within(rows[1]).getByText(
      (_content, element) => element?.tagName === "P" && element.textContent === note,
    );
    expect(noteElement.textContent).toBe(note);
    expect(noteElement.tagName).not.toBe("B");
    expect(rows[1].querySelector("b")).toBeNull();
    expect(noteElement).toHaveStyle({ whiteSpace: "pre-wrap" });

    const secondRow = rows[2];
    expect(within(secondRow).getByText("Мария")).toBeInTheDocument();
    expect(within(secondRow).getAllByRole("cell")).toHaveLength(4);
    expect(within(secondRow).queryByText(note)).not.toBeInTheDocument();
  });

  it("shows the empty state and calls listBookings with upcoming=true", async () => {
    const user = userEvent.setup();
    renderAt("/organizer");

    expect(
      await screen.findByText(
        "Типов встреч пока нет — создайте первый, чтобы гости могли записаться",
      ),
    ).toBeInTheDocument();
    expect(mockedListBookings).toHaveBeenCalledWith({ query: { upcoming: true } });

    await user.click(screen.getByRole("tab", { name: "Предстоящие встречи" }));
    expect(
      screen.getByText("Предстоящих встреч нет. Записи появятся, когда гости забронируют слоты"),
    ).toBeInTheDocument();
  });

  it("shows a fallback error when upcoming bookings fail to load and retries", async () => {
    const user = userEvent.setup();
    mockedListBookings.mockReset();
    mockedListBookings.mockResolvedValueOnce({
      data: undefined,
      error: { code: "INTERNAL_ERROR", message: "Внутренняя ошибка сервера" },
    });
    mockedListBookings.mockResolvedValueOnce({
      data: { items: [BOOKING_1030] },
      error: undefined,
    });
    mockedListMeetingTypes.mockResolvedValue({
      data: { items: [CONSULTATION] },
      error: undefined,
    });

    renderAt("/organizer");

    expect(await screen.findByText(LOAD_ERROR_MESSAGE)).toBeInTheDocument();
    expect(screen.getByText("Ошибка загрузки")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Повторить" }));
    await waitFor(() => {
      expect(mockedListBookings).toHaveBeenCalledTimes(2);
    });
    await user.click(await screen.findByRole("tab", { name: "Предстоящие встречи" }));
    const table = await screen.findByRole("table");
    expect(within(table).getByText("Иван Петров")).toBeInTheDocument();
  });
});
