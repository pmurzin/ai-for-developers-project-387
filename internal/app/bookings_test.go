package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/api/handlers"
	"github.com/pmurzin/ai-for-developers-project-387/internal/store"
)

type mutableClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *mutableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *mutableClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

func newServerWithClock(t *testing.T, clock *mutableClock) *httptest.Server {
	t.Helper()
	return newTestServer(t, handlers.New(store.New(), clock.Now))
}

func createMeetingTypeForBooking(t *testing.T, client *api.Client, title string, duration int32) api.MeetingType {
	t.Helper()
	res, err := client.CreateMeetingType(context.Background(), &api.CreateMeetingTypeRequest{
		Title:           title,
		Description:     "Описание " + title,
		DurationMinutes: duration,
	})
	if err != nil {
		t.Fatalf("CreateMeetingType: %v", err)
	}
	created, ok := res.(*api.MeetingType)
	if !ok {
		t.Fatalf("response = %T, want *api.MeetingType", res)
	}
	return *created
}

func createBookingRequest(meetingTypeID uuid.UUID, start time.Time, name, email string) *api.CreateBookingRequest {
	return &api.CreateBookingRequest{
		MeetingTypeId: meetingTypeID,
		Start:         start,
		GuestName:     name,
		GuestEmail:    email,
	}
}

func createBookingRequestWithNote(meetingTypeID uuid.UUID, start time.Time, name, email, note string) *api.CreateBookingRequest {
	req := createBookingRequest(meetingTypeID, start, name, email)
	req.GuestNote = api.NewOptString(note)
	return req
}

func bookSlot(t *testing.T, client *api.Client, meetingTypeID uuid.UUID, start time.Time, name, email string) *api.Booking {
	t.Helper()
	res, err := client.CreateBooking(context.Background(), createBookingRequest(meetingTypeID, start, name, email))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	created, ok := res.(*api.Booking)
	if !ok {
		t.Fatalf("response = %T, want *api.Booking", res)
	}
	return created
}

func assertBookingAPIError(t *testing.T, res api.CreateBookingRes, wantStatus int, wantCode api.ErrorCode, wantMessage string) {
	t.Helper()
	apiErr, ok := res.(*api.ApiErrorStatusCode)
	if !ok {
		t.Fatalf("response = %T, want *api.ApiErrorStatusCode", res)
	}
	if apiErr.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d", apiErr.StatusCode, wantStatus)
	}
	if apiErr.Response.Code != wantCode {
		t.Fatalf("code = %q, want %q", apiErr.Response.Code, wantCode)
	}
	if apiErr.Response.Message != wantMessage {
		t.Fatalf("message = %q, want %q", apiErr.Response.Message, wantMessage)
	}
}

func listBookings(t *testing.T, client *api.Client, upcoming *bool) []api.Booking {
	t.Helper()
	params := api.ListBookingsParams{}
	if upcoming != nil {
		params.Upcoming = api.NewOptBool(*upcoming)
	}
	res, err := client.ListBookings(context.Background(), params)
	if err != nil {
		t.Fatalf("ListBookings: %v", err)
	}
	list, ok := res.(*api.BookingList)
	if !ok {
		t.Fatalf("response = %T, want *api.BookingList", res)
	}
	return list.Items
}

func boolPtr(value bool) *bool { return &value }

func TestCreateBookingFullScenario(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 60)
	start := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	before := listSlots(t, client, api.ListAvailableSlotsParams{
		MeetingTypeId: meetingType.ID,
		From:          api.NewOptString("2026-12-10"),
		To:            api.NewOptString("2026-12-10"),
	})
	foundStart := false
	for _, slot := range before.Items {
		if slot.Start.Equal(start) {
			foundStart = true
		}
	}
	if !foundStart {
		t.Fatalf("slot 10:00 missing before booking: %v", before.Items)
	}

	res, err := client.CreateBooking(context.Background(), createBookingRequest(
		meetingType.ID, start, "  Иван Петров  ", "  ivan@example.com  ",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	created, ok := res.(*api.Booking)
	if !ok {
		t.Fatalf("response = %T, want *api.Booking", res)
	}
	if created.ID == uuid.Nil() {
		t.Fatal("ID = nil UUID, want generated UUID")
	}
	if created.MeetingTypeId != meetingType.ID {
		t.Fatalf("MeetingTypeId = %v, want %v", created.MeetingTypeId, meetingType.ID)
	}
	if created.MeetingTypeTitle != "Консультация" {
		t.Fatalf("MeetingTypeTitle = %q, want Консультация", created.MeetingTypeTitle)
	}
	if !created.Start.Equal(start) {
		t.Fatalf("Start = %v, want %v", created.Start, start)
	}
	if !created.End.Equal(start.Add(60 * time.Minute)) {
		t.Fatalf("End = %v, want %v", created.End, start.Add(60*time.Minute))
	}
	if created.GuestName != "Иван Петров" {
		t.Fatalf("GuestName = %q, want Иван Петров", created.GuestName)
	}
	if created.GuestEmail != "ivan@example.com" {
		t.Fatalf("GuestEmail = %q, want ivan@example.com", created.GuestEmail)
	}
	if !created.CreatedAt.Equal(fixedNow) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("CreatedAt = %v, want %v UTC", created.CreatedAt, fixedNow)
	}

	after := listSlots(t, client, api.ListAvailableSlotsParams{
		MeetingTypeId: meetingType.ID,
		From:          api.NewOptString("2026-12-10"),
		To:            api.NewOptString("2026-12-10"),
	})
	for _, slot := range after.Items {
		if slot.Start.Equal(start) || slot.Start.Equal(start.Add(-30*time.Minute)) {
			t.Fatalf("occupied slot %v still offered", slot.Start)
		}
		if slot.Start.Equal(start.Add(30 * time.Minute)) {
			t.Fatalf("overlapping slot %v still offered", slot.Start)
		}
	}
	foundAdjacent := false
	for _, slot := range after.Items {
		if slot.Start.Equal(start.Add(60 * time.Minute)) {
			foundAdjacent = true
		}
	}
	if !foundAdjacent {
		t.Fatalf("adjacent slot 11:00 missing after booking: %v", after.Items)
	}

	upcoming := listBookings(t, client, boolPtr(true))
	if len(upcoming) != 1 {
		t.Fatalf("len(upcoming) = %d, want 1", len(upcoming))
	}
	if upcoming[0].ID != created.ID || upcoming[0].MeetingTypeTitle != "Консультация" {
		t.Fatalf("upcoming[0] = %+v, want created booking", upcoming[0])
	}

	resp, err := http.Get(server.URL + "/api/v1/bookings?upcoming=true")
	if err != nil {
		t.Fatalf("GET bookings: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), `"items":[`) || !strings.Contains(string(body), `"meetingTypeTitle":"Консультация"`) {
		t.Fatalf("unexpected bookings body: %s", body)
	}
}

func TestCreateBookingValidation(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 30)
	validStart := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	longEmail := strings.Repeat("a", 243) + "@example.com"

	guestTests := []struct {
		name    string
		guest   string
		email   string
		message string
	}{
		{name: "empty name", guest: "   ", email: "ivan@example.com", message: "Укажите имя гостя"},
		{name: "name too long", guest: strings.Repeat("я", 101), email: "ivan@example.com", message: "Имя гостя не должно превышать 100 символов"},
		{name: "name control char", guest: "Иван\tПетров", email: "ivan@example.com", message: "Имя гостя содержит недопустимые символы"},
		{name: "empty email", guest: "Иван", email: "   ", message: "Укажите email гостя"},
		{name: "email too long", guest: "Иван", email: longEmail, message: "Email гостя не должен превышать 254 символа"},
		{name: "email without dot", guest: "Иван", email: "ivan@example", message: "Укажите корректный email"},
		{name: "email with display name", guest: "Иван", email: "Иван <ivan@example.com>", message: "Укажите корректный email"},
		{name: "email malformed", guest: "Иван", email: "ivan@", message: "Укажите корректный email"},
	}
	for _, tt := range guestTests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := client.CreateBooking(context.Background(), createBookingRequest(meetingType.ID, validStart, tt.guest, tt.email))
			if err != nil {
				t.Fatalf("CreateBooking: %v", err)
			}
			assertBookingAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, tt.message)
		})
	}

	slotTests := []struct {
		name       string
		duration   int32
		start      time.Time
		wantStatus int
		wantCode   api.ErrorCode
		wantMsg    string
	}{
		{
			name:       "off grid start",
			duration:   30,
			start:      time.Date(2026, time.December, 10, 10, 15, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeVALIDATIONERROR,
			wantMsg:    "Старт вне сетки слотов",
		},
		{
			name:       "weekend start",
			duration:   30,
			start:      time.Date(2026, time.December, 12, 10, 0, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "before working hours",
			duration:   30,
			start:      time.Date(2026, time.December, 10, 8, 30, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "at working end",
			duration:   30,
			start:      time.Date(2026, time.December, 10, 17, 0, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "ends after work hours",
			duration:   60,
			start:      time.Date(2026, time.December, 10, 16, 30, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "outside window after",
			duration:   30,
			start:      time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "outside window before",
			duration:   30,
			start:      time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "start equals now",
			duration:   30,
			start:      time.Date(2026, time.December, 9, 10, 0, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:       "start in the past",
			duration:   30,
			start:      time.Date(2026, time.December, 9, 9, 30, 0, 0, time.UTC),
			wantStatus: http.StatusBadRequest,
			wantCode:   api.ErrorCodeSLOTOUTOFWINDOW,
			wantMsg:    "Старт вне рабочих часов или 14-дневного окна",
		},
	}
	for _, tt := range slotTests {
		t.Run(tt.name, func(t *testing.T) {
			mt := meetingType
			if tt.duration != 30 {
				mt = createMeetingTypeForBooking(t, client, fmt.Sprintf("Тип %d", tt.duration), tt.duration)
			}
			res, err := client.CreateBooking(context.Background(), createBookingRequest(mt.ID, tt.start, "Иван", "ivan@example.com"))
			if err != nil {
				t.Fatalf("CreateBooking: %v", err)
			}
			assertBookingAPIError(t, res, tt.wantStatus, tt.wantCode, tt.wantMsg)
		})
	}

	t.Run("unknown meeting type", func(t *testing.T) {
		res, err := client.CreateBooking(context.Background(), createBookingRequest(uuid.New(), validStart, "Иван", "ivan@example.com"))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		assertBookingAPIError(t, res, http.StatusNotFound, api.ErrorCodeMEETINGTYPENOTFOUND, "Тип встречи не найден")
	})

	t.Run("unknown fields are ignored", func(t *testing.T) {
		body := fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T10:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com","extra":"ignored"}`, meetingType.ID.String())
		resp, err := http.Post(server.URL+"/api/v1/bookings", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("POST booking: %v", err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				t.Errorf("close body: %v", err)
			}
		}()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status = %d, want 201", resp.StatusCode)
		}
	})

	t.Run("wrong types and null return invalid body", func(t *testing.T) {
		bodies := []string{
			fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T11:00:00Z","guestName":123,"guestEmail":"ivan@example.com"}`, meetingType.ID.String()),
			fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T11:00:00Z","guestName":null,"guestEmail":"ivan@example.com"}`, meetingType.ID.String()),
			fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T11:00:00Z","guestName":"Иван","guestEmail":null}`, meetingType.ID.String()),
			fmt.Sprintf(`{"meetingTypeId":%q,"start":"not-a-date","guestName":"Иван","guestEmail":"ivan@example.com"}`, meetingType.ID.String()),
			`{"meetingTypeId":"not-a-uuid","start":"2026-12-10T11:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`,
		}
		for _, body := range bodies {
			resp, err := http.Post(server.URL+"/api/v1/bookings", "application/json", strings.NewReader(body))
			if err != nil {
				t.Fatalf("POST booking: %v", err)
			}
			var apiErr api.ApiError
			decodeErr := json.NewDecoder(resp.Body).Decode(&apiErr)
			closeErr := resp.Body.Close()
			if decodeErr != nil {
				t.Fatalf("decode body: %v", decodeErr)
			}
			if closeErr != nil {
				t.Errorf("close body: %v", closeErr)
			}
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 for %s", resp.StatusCode, body)
			}
			if apiErr.Code != api.ErrorCodeVALIDATIONERROR {
				t.Fatalf("code = %q, want VALIDATION_ERROR for %s", apiErr.Code, body)
			}
			if apiErr.Message != "Некорректное тело запроса" {
				t.Fatalf("message = %q, want Некорректное тело запроса for %s", apiErr.Message, body)
			}
		}
	})

	t.Run("missing required fields", func(t *testing.T) {
		tests := []struct {
			body    string
			message string
		}{
			{
				body:    fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T11:00:00Z","guestEmail":"ivan@example.com"}`, meetingType.ID.String()),
				message: "Укажите имя гостя",
			},
			{
				body:    fmt.Sprintf(`{"meetingTypeId":%q,"start":"2026-12-10T11:00:00Z","guestName":"Иван"}`, meetingType.ID.String()),
				message: "Укажите email гостя",
			},
		}
		for _, tt := range tests {
			resp, err := http.Post(server.URL+"/api/v1/bookings", "application/json", strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("POST booking: %v", err)
			}
			var apiErr api.ApiError
			decodeErr := json.NewDecoder(resp.Body).Decode(&apiErr)
			closeErr := resp.Body.Close()
			if decodeErr != nil {
				t.Fatalf("decode body: %v", decodeErr)
			}
			if closeErr != nil {
				t.Errorf("close body: %v", closeErr)
			}
			if resp.StatusCode != http.StatusBadRequest || apiErr.Code != api.ErrorCodeVALIDATIONERROR {
				t.Fatalf("status/code = %d/%q, want 400/VALIDATION_ERROR", resp.StatusCode, apiErr.Code)
			}
			if apiErr.Message != tt.message {
				t.Fatalf("message = %q, want %q for %s", apiErr.Message, tt.message, tt.body)
			}
		}
	})

	if got := listBookings(t, client, boolPtr(true)); len(got) != 1 {
		t.Fatalf("len(bookings) = %d, want 1 (only the valid unknown-fields booking)", len(got))
	}
}

func TestCreateBookingWithinWindowErrorMessage(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 30)
	res, err := client.CreateBooking(context.Background(), createBookingRequest(
		meetingType.ID, fixedNow, "Иван", "ivan@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusBadRequest, api.ErrorCodeSLOTOUTOFWINDOW, "Старт вне рабочих часов или 14-дневного окна")
}

func TestCreateBookingConflicts(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	shortType := createMeetingTypeForBooking(t, client, "Короткая", 30)
	longType := createMeetingTypeForBooking(t, client, "Длинная", 60)
	base := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	// Adjacent bookings are allowed.
	first := bookSlot(t, client, shortType.ID, base, "Первый", "first@example.com")
	if !first.End.Equal(base.Add(30 * time.Minute)) {
		t.Fatalf("first end = %v, want 10:30", first.End)
	}
	second := bookSlot(t, client, longType.ID, base.Add(30*time.Minute), "Второй", "second@example.com")
	if !second.Start.Equal(base.Add(30 * time.Minute)) {
		t.Fatalf("second start = %v, want 10:30", second.Start)
	}

	// Same start same type is taken.
	res, err := client.CreateBooking(context.Background(), createBookingRequest(
		shortType.ID, base, "Третий", "third@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	// Same start different type is taken (direct API enforcement).
	res, err = client.CreateBooking(context.Background(), createBookingRequest(
		longType.ID, base, "Четвёртый", "fourth@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	// State unchanged: two bookings remain.
	if got := listBookings(t, client, boolPtr(true)); len(got) != 2 {
		t.Fatalf("len(bookings) = %d, want 2", len(got))
	}
}

func TestCreateBookingPartialOverlapDifferentTypes(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	longType := createMeetingTypeForBooking(t, client, "Час", 60)
	shortType := createMeetingTypeForBooking(t, client, "Полчаса", 30)
	base := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	booked := bookSlot(t, client, longType.ID, base, "Гость", "guest@example.com")
	if !booked.End.Equal(base.Add(60 * time.Minute)) {
		t.Fatalf("booked end = %v, want 11:00", booked.End)
	}

	// The 30-minute type must not offer any start overlapping 10:00-11:00.
	slotsRes := listSlots(t, client, api.ListAvailableSlotsParams{
		MeetingTypeId: shortType.ID,
		From:          api.NewOptString("2026-12-10"),
		To:            api.NewOptString("2026-12-10"),
	})
	found0930 := false
	found1100 := false
	for _, slot := range slotsRes.Items {
		switch slot.Start.Format("15:04") {
		case "10:00", "10:30":
			t.Fatalf("overlapping slot %s offered for another meeting type", slot.Start.Format("15:04"))
		case "09:30":
			found0930 = true
		case "11:00":
			found1100 = true
		}
	}
	if !found0930 || !found1100 {
		t.Fatalf("adjacent slots missing for another meeting type: 09:30=%v 11:00=%v", found0930, found1100)
	}

	// Partial overlap across different types is forbidden.
	res, err := client.CreateBooking(context.Background(), createBookingRequest(
		shortType.ID, time.Date(2026, time.December, 10, 10, 30, 0, 0, time.UTC), "Гость 2", "guest2@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	// Another long booking starting inside the existing interval is forbidden too.
	res, err = client.CreateBooking(context.Background(), createBookingRequest(
		longType.ID, time.Date(2026, time.December, 10, 10, 30, 0, 0, time.UTC), "Гость 3", "guest3@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	// Only the original booking exists.
	all := listBookings(t, client, boolPtr(true))
	if len(all) != 1 || all[0].ID != booked.ID {
		t.Fatalf("bookings = %+v, want only original booking", all)
	}

	// Adjacent booking of the other type still succeeds.
	adjacent := time.Date(2026, time.December, 10, 11, 0, 0, 0, time.UTC)
	created := bookSlot(t, client, shortType.ID, adjacent, "Гость 4", "guest4@example.com")
	if !created.Start.Equal(adjacent) {
		t.Fatalf("adjacent start = %v, want %v", created.Start, adjacent)
	}
}

func TestCreateBookingConcurrentSameSlot(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 30)
	start := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	const goroutines = 32
	results := make([]api.CreateBookingRes, goroutines)
	errs := make([]error, goroutines)
	ready := make(chan struct{})
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-ready
			results[index], errs[index] = client.CreateBooking(context.Background(), createBookingRequest(
				meetingType.ID,
				start,
				fmt.Sprintf("Гость %d", index),
				fmt.Sprintf("guest%d@example.com", index),
			))
		}(i)
	}
	close(ready)
	wg.Wait()

	successes := 0
	conflicts := 0
	for i := 0; i < goroutines; i++ {
		if errs[i] != nil {
			t.Fatalf("goroutine %d error: %v", i, errs[i])
		}
		switch res := results[i].(type) {
		case *api.Booking:
			successes++
			if !res.Start.Equal(start) || !res.End.Equal(start.Add(30*time.Minute)) {
				t.Fatalf("winner interval = %v-%v, want 10:00-10:30", res.Start, res.End)
			}
		case *api.ApiErrorStatusCode:
			if res.StatusCode != http.StatusConflict {
				t.Fatalf("loser status = %d, want 409", res.StatusCode)
			}
			if res.Response.Code != api.ErrorCodeSLOTTAKEN {
				t.Fatalf("loser code = %q, want SLOT_TAKEN", res.Response.Code)
			}
			if res.Response.Message != "Выбранное время уже занято" {
				t.Fatalf("loser message = %q, want Выбранное время уже занято", res.Response.Message)
			}
			conflicts++
		default:
			t.Fatalf("goroutine %d unexpected response %T", i, results[i])
		}
	}
	if successes != 1 {
		t.Fatalf("successes = %d, want 1", successes)
	}
	if conflicts != goroutines-1 {
		t.Fatalf("conflicts = %d, want %d", conflicts, goroutines-1)
	}

	bookings := listBookings(t, client, boolPtr(true))
	if len(bookings) != 1 {
		t.Fatalf("len(bookings) = %d, want 1", len(bookings))
	}
	if !bookings[0].Start.Equal(start) || !bookings[0].End.Equal(start.Add(30*time.Minute)) {
		t.Fatalf("stored interval = %v-%v, want 10:00-10:30", bookings[0].Start, bookings[0].End)
	}
}

func TestCreateBookingGuestNote(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 30)
	start := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	t.Run("note is normalized and persisted", func(t *testing.T) {
		res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, start, "Иван", "ivan@example.com", "  Обсудить запуск\r\nВопросы  ",
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		created, ok := res.(*api.Booking)
		if !ok {
			t.Fatalf("response = %T, want *api.Booking", res)
		}
		if !created.GuestNote.Set || created.GuestNote.Value != "Обсудить запуск\nВопросы" {
			t.Fatalf("GuestNote = %+v, want normalized note", created.GuestNote)
		}

		upcoming := listBookings(t, client, boolPtr(true))
		if len(upcoming) != 1 || !upcoming[0].GuestNote.Set || upcoming[0].GuestNote.Value != "Обсудить запуск\nВопросы" {
			t.Fatalf("upcoming = %+v, want booking with normalized note", upcoming)
		}
	})

	t.Run("blank note is absent", func(t *testing.T) {
		blankStart := time.Date(2026, time.December, 10, 11, 0, 0, 0, time.UTC)
		res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, blankStart, "Мария", "maria@example.com", "  \r\n  ",
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		created, ok := res.(*api.Booking)
		if !ok {
			t.Fatalf("response = %T, want *api.Booking", res)
		}
		if created.GuestNote.Set {
			t.Fatalf("GuestNote = %+v, want absent", created.GuestNote)
		}
	})

	t.Run("invalid note is rejected without booking", func(t *testing.T) {
		invalidStart := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
		tests := []struct {
			name    string
			note    string
			message string
		}{
			{name: "too long", note: strings.Repeat("я", 501), message: "Заметка не должна превышать 500 символов"},
			{name: "control character", note: "Первая\tВторая", message: "Заметка содержит недопустимые символы"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
					meetingType.ID, invalidStart, "Пётр", "petr@example.com", tt.note,
				))
				if err != nil {
					t.Fatalf("CreateBooking: %v", err)
				}
				assertBookingAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, tt.message)
			})
		}
	})

	t.Run("length limit applies after trimming and line ending normalization", func(t *testing.T) {
		boundaryStart := time.Date(2026, time.December, 10, 13, 0, 0, 0, time.UTC)
		res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, boundaryStart, "Ольга", "olga@example.com", "  "+strings.Repeat("я", 500)+"  ",
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		created, ok := res.(*api.Booking)
		if !ok {
			t.Fatalf("response = %T, want *api.Booking", res)
		}
		if !created.GuestNote.Set || created.GuestNote.Value != strings.Repeat("я", 500) {
			t.Fatalf("GuestNote = %+v, want trimmed 500-rune note", created.GuestNote)
		}

		crlfStart := time.Date(2026, time.December, 10, 13, 30, 0, 0, time.UTC)
		crlfNote := strings.Repeat("а\r\n", 250)
		wantCRLFNote := strings.TrimSpace(strings.ReplaceAll(crlfNote, "\r\n", "\n"))
		res, err = client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, crlfStart, "Павел", "pavel@example.com", crlfNote,
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		created, ok = res.(*api.Booking)
		if !ok {
			t.Fatalf("response = %T, want *api.Booking", res)
		}
		if !created.GuestNote.Set || created.GuestNote.Value != wantCRLFNote {
			t.Fatalf("GuestNote = %+v, want normalized CRLF note", created.GuestNote)
		}
	})

	t.Run("whitespace-only note longer than 500 is absent", func(t *testing.T) {
		blankStart := time.Date(2026, time.December, 10, 14, 0, 0, 0, time.UTC)
		res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, blankStart, "Светлана", "svetlana@example.com", strings.Repeat(" ", 600),
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		created, ok := res.(*api.Booking)
		if !ok {
			t.Fatalf("response = %T, want *api.Booking", res)
		}
		if created.GuestNote.Set {
			t.Fatalf("GuestNote = %+v, want absent", created.GuestNote)
		}
	})

	t.Run("conflict with note does not create second booking", func(t *testing.T) {
		before := len(listBookings(t, client, boolPtr(true)))
		res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
			meetingType.ID, start, "Второй", "second@example.com", "Вторая заметка",
		))
		if err != nil {
			t.Fatalf("CreateBooking: %v", err)
		}
		assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

		upcoming := listBookings(t, client, boolPtr(true))
		if len(upcoming) != before {
			t.Fatalf("len(upcoming) = %d, want %d (only valid bookings)", len(upcoming), before)
		}
		for _, booking := range upcoming {
			if booking.GuestNote.Set && booking.GuestNote.Value == "Вторая заметка" {
				t.Fatalf("conflicting note was stored: %+v", booking)
			}
		}
	})
}

func TestCreateBookingConflictWithNotePreservesFirstBooking(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 30)
	start := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)

	res, err := client.CreateBooking(context.Background(), createBookingRequestWithNote(
		meetingType.ID, start, "Первый гость", "first@example.com", "  Первая заметка\r\nВторая строка  ",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	first, ok := res.(*api.Booking)
	if !ok {
		t.Fatalf("response = %T, want *api.Booking", res)
	}
	if !first.GuestNote.Set || first.GuestNote.Value != "Первая заметка\nВторая строка" {
		t.Fatalf("first GuestNote = %+v, want normalized note", first.GuestNote)
	}

	res, err = client.CreateBooking(context.Background(), createBookingRequestWithNote(
		meetingType.ID, start, "Второй гость", "second@example.com", "Заметка второго гостя",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	status, _, payload := rawRequest(t, http.MethodGet, server.URL+"/api/v1/bookings?upcoming=true", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/v1/bookings?upcoming=true status = %d, want 200", status)
	}
	list := rawJSONObject(t, payload)
	assertExactKeys(t, list, "items")
	items, ok := list["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("upcoming items = %v, want only the first booking", list["items"])
	}
	booking, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("booking = %T, want object", items[0])
	}
	assertExactKeys(t, booking,
		"id",
		"meetingTypeId",
		"meetingTypeTitle",
		"start",
		"end",
		"guestName",
		"guestEmail",
		"guestNote",
		"createdAt",
	)
	if booking["id"] != first.ID.String() ||
		booking["meetingTypeId"] != meetingType.ID.String() ||
		booking["meetingTypeTitle"] != "Консультация" ||
		booking["start"] != "2026-12-10T10:00:00Z" ||
		booking["end"] != "2026-12-10T10:30:00Z" ||
		booking["guestName"] != "Первый гость" ||
		booking["guestEmail"] != "first@example.com" ||
		booking["guestNote"] != "Первая заметка\nВторая строка" ||
		booking["createdAt"] != "2026-12-09T10:00:00Z" {
		t.Fatalf("first booking changed after conflict: %v", booking)
	}
	if strings.Contains(string(payload), "Заметка второго гостя") {
		t.Fatalf("second guest note leaked into upcoming bookings: %s", payload)
	}
}

func TestListBookingsUpcomingAndSorting(t *testing.T) {
	clock := &mutableClock{now: fixedNow}
	server := newServerWithClock(t, clock)
	client := newClient(t, server)
	meetingType := createMeetingTypeForBooking(t, client, "Консультация", 60)

	later := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	earlier := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	laterBooking := bookSlot(t, client, meetingType.ID, later, "Позже", "later@example.com")
	earlierBooking := bookSlot(t, client, meetingType.ID, earlier, "Раньше", "earlier@example.com")

	clock.Set(time.Date(2026, time.December, 10, 10, 15, 0, 0, time.UTC))

	upcoming := listBookings(t, client, boolPtr(true))
	if len(upcoming) != 2 {
		t.Fatalf("len(upcoming) = %d, want 2 (in-progress + future)", len(upcoming))
	}
	if upcoming[0].ID != earlierBooking.ID || upcoming[1].ID != laterBooking.ID {
		t.Fatalf("upcoming order = [%v %v], want [%v %v] sorted by start",
			upcoming[0].Start, upcoming[1].Start, earlier, later)
	}

	// The in-progress booking blocks overlapping starts until its end.
	res, err := client.CreateBooking(context.Background(), createBookingRequest(
		meetingType.ID, time.Date(2026, time.December, 10, 10, 30, 0, 0, time.UTC), "Новый", "new@example.com",
	))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	assertBookingAPIError(t, res, http.StatusConflict, api.ErrorCodeSLOTTAKEN, "Выбранное время уже занято")

	clock.Set(time.Date(2026, time.December, 10, 12, 15, 0, 0, time.UTC))
	upcoming = listBookings(t, client, boolPtr(true))
	if len(upcoming) != 1 || upcoming[0].ID != laterBooking.ID {
		t.Fatalf("upcoming = %+v, want only in-progress later booking", upcoming)
	}

	all := listBookings(t, client, nil)
	if len(all) != 2 {
		t.Fatalf("len(all without upcoming) = %d, want 2", len(all))
	}
	if all[0].ID != earlierBooking.ID || all[1].ID != laterBooking.ID {
		t.Fatalf("all order = [%v %v], want ascending start", all[0].Start, all[1].Start)
	}

	clock.Set(time.Date(2026, time.December, 10, 12, 30, 0, 0, time.UTC))
	if got := listBookings(t, client, boolPtr(true)); len(got) != 1 || got[0].ID != laterBooking.ID {
		t.Fatalf("upcoming at 12:30 = %+v, want still in-progress later booking", got)
	}

	clock.Set(time.Date(2026, time.December, 10, 13, 0, 0, 0, time.UTC))
	if got := listBookings(t, client, boolPtr(true)); len(got) != 0 {
		t.Fatalf("len(upcoming at exactly end) = %d, want 0: end > now is strict", len(got))
	}
	all = listBookings(t, client, boolPtr(false))
	if len(all) != 2 {
		t.Fatalf("len(all with upcoming=false) = %d, want 2", len(all))
	}
}
