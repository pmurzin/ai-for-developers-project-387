import { expect, test, type Page } from "@playwright/test";

const SLOT_BUTTON_NAME = /^\d{2}:\d{2} UTC$/;

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function addMinutes(time: string, minutes: number): string {
  const [hours, mins] = time.split(":").map(Number);
  const total = hours * 60 + mins + minutes;
  const nextHours = Math.floor(total / 60) % 24;
  const nextMinutes = total % 60;
  return `${String(nextHours).padStart(2, "0")}:${String(nextMinutes).padStart(2, "0")}`;
}

async function nextPaint(page: Page): Promise<void> {
  await page.evaluate(
    () =>
      new Promise<void>((resolve) => {
        requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
      }),
  );
}

async function createMeetingType(
  page: Page,
  title: string,
  description: string,
  durationMinutes: number,
): Promise<void> {
  await page.goto("/organizer");
  await expect(page.getByRole("heading", { name: "Кабинет организатора" })).toBeVisible();
  await page.getByRole("button", { name: "Создать тип встречи" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await dialog.getByLabel("Название").fill(title);
  await dialog.getByLabel("Описание").fill(description);
  await dialog.getByLabel("Длительность, минуты").fill(String(durationMinutes));
  await dialog.getByRole("button", { name: "Создать тип встречи" }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("alert").filter({ hasText: "Тип встречи создан" })).toBeVisible();
  await expect(page.locator("table").getByText(title, { exact: true })).toBeVisible();
}

async function chooseMeetingType(page: Page, title: string): Promise<void> {
  await page.goto("/book");
  await expect(page.getByRole("heading", { name: "Запись на звонок" })).toBeVisible();
  await page.getByLabel(new RegExp(escapeRegExp(title))).check();
  await page.getByRole("button", { name: "Далее" }).click();
  await expect(page.getByText("Дата (UTC)")).toBeVisible();
  await expect(page.getByText("Загрузка слотов…")).toHaveCount(0);
}

function dayChips(page: Page) {
  return page.locator(".mantine-Chip-root");
}

async function selectDayChip(page: Page, label: string): Promise<void> {
  const chip = dayChips(page).filter({
    has: page.locator("label", { hasText: new RegExp(`^${escapeRegExp(label)}$`) }),
  });
  await expect(chip).toHaveCount(1);
  await chip.locator("label").click();
  await expect(chip.locator("input")).toBeChecked();
  await nextPaint(page);
}

type SelectedDay = {
  label: string;
  value: string;
  slotTime: string;
};

async function selectDayWithSlot(page: Page, preferredSlotTime?: string): Promise<SelectedDay> {
  const chips = dayChips(page);
  await expect(chips.first()).toBeVisible();
  const count = await chips.count();
  for (let index = 0; index < count; index += 1) {
    const chip = chips.nth(index);
    const input = chip.locator("input");
    if (await input.isDisabled()) {
      continue;
    }
    const label = (await chip.locator("label").innerText()).trim();
    await chip.locator("label").click();
    await expect(input).toBeChecked();
    await nextPaint(page);

    if (preferredSlotTime) {
      const preferred = page.getByRole("button", {
        name: `${preferredSlotTime} UTC`,
        exact: true,
      });
      if ((await preferred.count()) > 0) {
        return { label, value: await input.inputValue(), slotTime: preferredSlotTime };
      }
      continue;
    }

    const slots = page.getByRole("button", { name: SLOT_BUTTON_NAME });
    if ((await slots.count()) > 0) {
      const slotLabel = await slots.first().innerText();
      return {
        label,
        value: await input.inputValue(),
        slotTime: slotLabel.replace(/ UTC$/, "").trim(),
      };
    }
  }
  const wanted = preferredSlotTime ? ` with slot ${preferredSlotTime}` : "";
  throw new Error(`No enabled day${wanted} found in the booking window`);
}

async function goToConfirmStep(
  page: Page,
  guestName: string,
  guestEmail: string,
  guestNote?: string,
): Promise<void> {
  await expect(page.getByRole("button", { name: /^\d{2}:\d{2} UTC$/ }).first()).toBeVisible();
  await page.getByRole("button", { name: "Далее" }).click();
  await expect(page.getByLabel("Имя гостя")).toBeVisible();
  await page.getByLabel("Имя гостя").fill(guestName);
  await page.getByLabel("Email гостя").fill(guestEmail);
  if (guestNote !== undefined) {
    await page.getByLabel("Заметка").fill(guestNote);
  }
  await page.getByRole("button", { name: "Далее" }).click();
  await expect(page.getByRole("button", { name: "Подтвердить запись" })).toBeVisible();
}

test("guest books a free slot and organizer sees the booking", async ({ page }) => {
  const typeTitle = "Консультация";
  const guestName = "Иван Петров";
  const guestEmail = "ivan@example.com";

  await createMeetingType(page, typeTitle, "Разбор задачи", 30);
  await chooseMeetingType(page, typeTitle);
  const day = await selectDayWithSlot(page);
  const endTime = addMinutes(day.slotTime, 30);

  await page.getByRole("button", { name: `${day.slotTime} UTC`, exact: true }).click();
  await goToConfirmStep(page, guestName, guestEmail);
  await page.getByRole("button", { name: "Подтвердить запись" }).click();

  const confirmation = page.getByRole("alert").filter({ hasText: "Бронь подтверждена" });
  await expect(confirmation).toBeVisible();
  await expect(confirmation).toHaveAttribute("style", /green/);
  await expect(confirmation).toContainText(typeTitle);
  const confirmationDate = `${day.label} ${day.value.slice(0, 4)}`;
  await expect(confirmation).toContainText(confirmationDate);
  await expect(confirmation).toContainText(`${day.slotTime} UTC – ${endTime} UTC`);
  await expect(confirmation).toContainText(guestName);
  await expect(confirmation).toContainText(guestEmail);

  await page.goto("/organizer");
  await expect(page.getByRole("heading", { name: "Кабинет организатора" })).toBeVisible();
  await page.getByRole("tab", { name: "Предстоящие встречи" }).click();
  const bookingRow = page.getByRole("row").filter({ hasText: guestEmail });
  await expect(bookingRow).toHaveCount(1);
  await expect(bookingRow).toBeVisible();
  await expect(bookingRow).toContainText(typeTitle);
  const datePart = day.label.split(", ")[1];
  await expect(bookingRow).toContainText(datePart);
  await expect(bookingRow).toContainText(day.value.slice(0, 4));
  await expect(bookingRow).toContainText(`${day.slotTime}–${endTime} UTC`);
  await expect(bookingRow).toContainText(guestName);
  await expect(bookingRow).toContainText(guestEmail);

  await chooseMeetingType(page, typeTitle);
  await selectDayChip(page, day.label);
  await expect(page.getByRole("button", { name: `${day.slotTime} UTC`, exact: true })).toHaveCount(
    0,
  );
  await expect(page.getByRole("button", { name: SLOT_BUTTON_NAME }).first()).toBeVisible();
});

test("guest adds a note and organizer sees it with line breaks", async ({ page }) => {
  const typeTitle = "Заметка";
  const guestName = "Анна Смирнова";
  const guestEmail = "anna@example.com";
  const guestNote = "Обсудить запуск проекта\nВторой вопрос";

  await createMeetingType(page, typeTitle, "Встреча с заметкой", 30);
  await chooseMeetingType(page, typeTitle);
  const day = await selectDayWithSlot(page);
  await page.getByRole("button", { name: `${day.slotTime} UTC`, exact: true }).click();
  await goToConfirmStep(page, guestName, guestEmail, guestNote);

  const previewNote = page.locator("p").filter({ hasText: "Обсудить запуск проекта" });
  await expect(previewNote).toHaveCount(1);
  expect(await previewNote.textContent()).toBe(guestNote);
  await page.getByRole("button", { name: "Подтвердить запись" }).click();

  const confirmation = page.getByRole("alert").filter({ hasText: "Бронь подтверждена" });
  await expect(confirmation).toBeVisible();
  const confirmationNote = confirmation.locator("p").filter({ hasText: "Обсудить запуск проекта" });
  await expect(confirmationNote).toHaveCount(1);
  expect(await confirmationNote.textContent()).toBe(guestNote);

  await page.goto("/organizer");
  await page.getByRole("tab", { name: "Предстоящие встречи" }).click();
  const bookingRow = page.getByRole("row").filter({ hasText: guestEmail });
  await expect(bookingRow).toHaveCount(1);
  await expect(bookingRow).toContainText(guestName);
  const noteElement = bookingRow.getByText("Обсудить запуск проекта\nВторой вопрос");
  await expect(noteElement).toBeVisible();
  expect(await noteElement.textContent()).toBe(guestNote);
});

test("partial overlap of different durations returns 409 and refreshes slots", async ({
  page,
  context,
}) => {
  const longTitle = "Час";
  const shortTitle = "Полчаса";
  const pageB = await context.newPage();

  try {
    await createMeetingType(page, longTitle, "Длительная встреча", 60);
    await createMeetingType(page, shortTitle, "Короткая встреча", 30);

    await chooseMeetingType(page, longTitle);
    const day = await selectDayWithSlot(page, "10:00");

    await chooseMeetingType(pageB, shortTitle);
    await selectDayChip(pageB, day.label);
    await expect(pageB.getByRole("button", { name: "10:30 UTC", exact: true })).toBeVisible();

    await page.getByRole("button", { name: "10:00 UTC", exact: true }).click();
    await goToConfirmStep(page, "Гость А", "guest-a@example.com");
    await page.getByRole("button", { name: "Подтвердить запись" }).click();
    await expect(page.getByRole("alert").filter({ hasText: "Бронь подтверждена" })).toBeVisible();

    await pageB.getByRole("button", { name: "10:30 UTC", exact: true }).click();
    await goToConfirmStep(pageB, "Гость Б", "guest-b@example.com", "Заметка второго гостя");
    const refreshedSlots = pageB.waitForResponse(
      (response) =>
        response.request().method() === "GET" &&
        response.url().includes("/api/v1/meeting-types/") &&
        response.url().endsWith("/slots"),
    );
    await pageB.getByRole("button", { name: "Подтвердить запись" }).click();

    const conflictAlert = pageB.getByRole("alert").filter({
      hasText: "Выбранное время уже занято",
    });
    await expect(conflictAlert).toBeVisible();
    await expect(conflictAlert).toHaveAttribute("style", /red/);
    await expect(pageB.getByText("Дата (UTC)")).toBeVisible();
    expect((await refreshedSlots).status()).toBe(200);

    await expect(pageB.getByRole("button", { name: "10:30 UTC", exact: true })).toHaveCount(0);
    await expect(pageB.getByRole("button", { name: "10:00 UTC", exact: true })).toHaveCount(0);
    await expect(pageB.getByRole("button", { name: "11:00 UTC", exact: true })).toBeVisible();

    await pageB.getByRole("button", { name: "11:00 UTC", exact: true }).click();
    await pageB.getByRole("button", { name: "Далее" }).click();
    await expect(pageB.getByLabel("Имя гостя")).toHaveValue("Гость Б");
    await expect(pageB.getByLabel("Email гостя")).toHaveValue("guest-b@example.com");
    await expect(pageB.getByLabel("Заметка")).toHaveValue("Заметка второго гостя");

    await pageB.goto("/organizer");
    await pageB.getByRole("tab", { name: "Предстоящие встречи" }).click();
    await expect(pageB.getByRole("row").filter({ hasText: "guest-a@example.com" })).toHaveCount(1);
    await expect(pageB.getByRole("row").filter({ hasText: "guest-b@example.com" })).toHaveCount(0);
    await expect(pageB.getByText("Заметка второго гостя")).toHaveCount(0);
  } finally {
    await pageB.close();
  }
});
