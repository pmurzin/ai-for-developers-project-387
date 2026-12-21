package app_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
)

func createTypeForSlots(t *testing.T, client *api.Client, duration int32) api.MeetingType {
	t.Helper()
	res, err := client.CreateMeetingType(context.Background(), &api.CreateMeetingTypeRequest{
		Title:           "Консультация",
		Description:     "Разбор задачи",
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

func listSlots(t *testing.T, client *api.Client, params api.ListAvailableSlotsParams) *api.SlotList {
	t.Helper()
	res, err := client.ListAvailableSlots(context.Background(), params)
	if err != nil {
		t.Fatalf("ListAvailableSlots: %v", err)
	}
	list, ok := res.(*api.SlotList)
	if !ok {
		t.Fatalf("response = %T, want *api.SlotList", res)
	}
	return list
}

func TestListAvailableSlots(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	created := createTypeForSlots(t, client, 30)

	res := listSlots(t, client, api.ListAvailableSlotsParams{MeetingTypeId: created.ID})
	if res.Items == nil {
		t.Fatal("items = nil, want slice")
	}
	// Window 2026-12-09..2026-12-22 has 10 working days. Today at fixedNow
	// 10:00 has 13 starts left; each other working day has 16 starts.
	if len(res.Items) != 157 {
		t.Fatalf("len(items) = %d, want 157", len(res.Items))
	}
	first := res.Items[0]
	if !first.Start.Equal(time.Date(2026, time.December, 9, 10, 30, 0, 0, time.UTC)) {
		t.Fatalf("first start = %v, want 2026-12-09T10:30:00Z", first.Start)
	}
	if !first.End.Equal(first.Start.Add(30 * time.Minute)) {
		t.Fatalf("first end = %v, want start + 30m", first.End)
	}
	last := res.Items[len(res.Items)-1]
	if !last.Start.Equal(time.Date(2026, time.December, 22, 16, 30, 0, 0, time.UTC)) {
		t.Fatalf("last start = %v, want 2026-12-22T16:30:00Z", last.Start)
	}
	for i, slot := range res.Items {
		if slot.Start.Location() != time.UTC || slot.End.Location() != time.UTC {
			t.Fatalf("slot %d location = %v/%v, want UTC", i, slot.Start.Location(), slot.End.Location())
		}
		if !slot.End.Equal(slot.Start.Add(30 * time.Minute)) {
			t.Fatalf("slot %d duration = %v, want 30m", i, slot.End.Sub(slot.Start))
		}
		weekday := slot.Start.Weekday()
		if weekday == time.Saturday || weekday == time.Sunday {
			t.Fatalf("slot %d starts on weekend: %v", i, slot.Start)
		}
		if i > 0 && !slot.Start.After(res.Items[i-1].Start) {
			t.Fatalf("items not sorted ascending at %d: %v after %v", i, slot.Start, res.Items[i-1].Start)
		}
	}
}

func TestListAvailableSlotsDurations(t *testing.T) {
	tests := []struct {
		name      string
		duration  int32
		wantCount int
		wantFirst time.Time
		wantLast  time.Time
	}{
		{
			name:      "15 minutes",
			duration:  15,
			wantCount: 16,
			wantFirst: time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC),
			wantLast:  time.Date(2026, time.December, 10, 16, 30, 0, 0, time.UTC),
		},
		{
			name:      "30 minutes",
			duration:  30,
			wantCount: 16,
			wantFirst: time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC),
			wantLast:  time.Date(2026, time.December, 10, 16, 30, 0, 0, time.UTC),
		},
		{
			name:      "240 minutes",
			duration:  240,
			wantCount: 9,
			wantFirst: time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC),
			wantLast:  time.Date(2026, time.December, 10, 13, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newRealServer(t)
			client := newClient(t, server)
			created := createTypeForSlots(t, client, tt.duration)

			res := listSlots(t, client, api.ListAvailableSlotsParams{
				MeetingTypeId: created.ID,
				From:          api.NewOptString("2026-12-10"),
				To:            api.NewOptString("2026-12-10"),
			})
			if len(res.Items) != tt.wantCount {
				t.Fatalf("len(items) = %d, want %d", len(res.Items), tt.wantCount)
			}
			if !res.Items[0].Start.Equal(tt.wantFirst) {
				t.Fatalf("first start = %v, want %v", res.Items[0].Start, tt.wantFirst)
			}
			if !res.Items[len(res.Items)-1].Start.Equal(tt.wantLast) {
				t.Fatalf("last start = %v, want %v", res.Items[len(res.Items)-1].Start, tt.wantLast)
			}
			for i, slot := range res.Items {
				if !slot.End.Equal(slot.Start.Add(time.Duration(tt.duration) * time.Minute)) {
					t.Fatalf("slot %d end = %v, want start + %dm", i, slot.End, tt.duration)
				}
				if slot.End.After(time.Date(2026, time.December, 10, 17, 0, 0, 0, time.UTC)) {
					t.Fatalf("slot %d ends after 17:00: %v", i, slot.End)
				}
			}
		})
	}
}

func TestListAvailableSlotsFromToClamping(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	created := createTypeForSlots(t, client, 30)

	tests := []struct {
		name      string
		from      *string
		to        *string
		wantCount int
		wantFirst time.Time
	}{
		{
			name:      "explicit single day",
			from:      stringPtr("2026-12-10"),
			to:        stringPtr("2026-12-10"),
			wantCount: 16,
			wantFirst: time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC),
		},
		{
			name:      "from before window clamped to today",
			from:      stringPtr("2026-12-01"),
			to:        stringPtr("2026-12-10"),
			wantCount: 29,
			wantFirst: time.Date(2026, time.December, 9, 10, 30, 0, 0, time.UTC),
		},
		{
			name:      "to after window clamped to today+13",
			from:      stringPtr("2026-12-22"),
			to:        stringPtr("2027-01-05"),
			wantCount: 16,
			wantFirst: time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC),
		},
		{
			name:      "range entirely after window is empty",
			from:      stringPtr("2027-01-01"),
			to:        stringPtr("2027-01-02"),
			wantCount: 0,
		},
		{
			name:      "to before window is empty",
			to:        stringPtr("2026-12-01"),
			wantCount: 0,
		},
		{
			name:      "from after window without to is empty",
			from:      stringPtr("2027-01-01"),
			wantCount: 0,
		},
		{
			name:      "weekend-only range is empty",
			from:      stringPtr("2026-12-12"),
			to:        stringPtr("2026-12-13"),
			wantCount: 0,
		},
		{
			name:      "only from provided",
			from:      stringPtr("2026-12-21"),
			wantCount: 32,
			wantFirst: time.Date(2026, time.December, 21, 9, 0, 0, 0, time.UTC),
		},
		{
			name:      "only to provided",
			to:        stringPtr("2026-12-09"),
			wantCount: 13,
			wantFirst: time.Date(2026, time.December, 9, 10, 30, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := api.ListAvailableSlotsParams{MeetingTypeId: created.ID}
			if tt.from != nil {
				params.From = api.NewOptString(*tt.from)
			}
			if tt.to != nil {
				params.To = api.NewOptString(*tt.to)
			}
			res := listSlots(t, client, params)
			if len(res.Items) != tt.wantCount {
				t.Fatalf("len(items) = %d, want %d", len(res.Items), tt.wantCount)
			}
			if tt.wantCount > 0 && !res.Items[0].Start.Equal(tt.wantFirst) {
				t.Fatalf("first start = %v, want %v", res.Items[0].Start, tt.wantFirst)
			}
		})
	}

	t.Run("empty intersection returns 200 with empty items envelope", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/meeting-types/" + created.ID.String() + "/slots?from=2027-01-01&to=2027-01-02")
		if err != nil {
			t.Fatalf("GET slots: %v", err)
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
		if got := strings.TrimSpace(string(body)); got != `{"items":[]}` {
			t.Fatalf("body = %q, want %q", got, `{"items":[]}`)
		}
	})
}

func stringPtr(value string) *string { return &value }

func TestListAvailableSlotsErrors(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)
	created := createTypeForSlots(t, client, 30)

	t.Run("invalid from format returns validation error", func(t *testing.T) {
		res, err := client.ListAvailableSlots(context.Background(), api.ListAvailableSlotsParams{
			MeetingTypeId: created.ID,
			From:          api.NewOptString("09.12.2026"),
		})
		if err != nil {
			t.Fatalf("ListAvailableSlots: %v", err)
		}
		assertAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, "Некорректные параметры запроса")
	})

	t.Run("invalid to format returns validation error", func(t *testing.T) {
		res, err := client.ListAvailableSlots(context.Background(), api.ListAvailableSlotsParams{
			MeetingTypeId: created.ID,
			To:            api.NewOptString("2026-12"),
		})
		if err != nil {
			t.Fatalf("ListAvailableSlots: %v", err)
		}
		assertAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, "Некорректные параметры запроса")
	})

	t.Run("invalid calendar date returns validation error", func(t *testing.T) {
		res, err := client.ListAvailableSlots(context.Background(), api.ListAvailableSlotsParams{
			MeetingTypeId: created.ID,
			From:          api.NewOptString("2026-02-30"),
		})
		if err != nil {
			t.Fatalf("ListAvailableSlots: %v", err)
		}
		assertAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, "Укажите корректную дату в формате YYYY-MM-DD")
	})

	t.Run("from after to returns validation error", func(t *testing.T) {
		res, err := client.ListAvailableSlots(context.Background(), api.ListAvailableSlotsParams{
			MeetingTypeId: created.ID,
			From:          api.NewOptString("2026-12-12"),
			To:            api.NewOptString("2026-12-10"),
		})
		if err != nil {
			t.Fatalf("ListAvailableSlots: %v", err)
		}
		assertAPIError(t, res, http.StatusBadRequest, api.ErrorCodeVALIDATIONERROR, "Дата начала диапазона не может быть позже даты окончания")
	})

	t.Run("unknown meeting type returns not found", func(t *testing.T) {
		res, err := client.ListAvailableSlots(context.Background(), api.ListAvailableSlotsParams{
			MeetingTypeId: uuid.New(),
		})
		if err != nil {
			t.Fatalf("ListAvailableSlots: %v", err)
		}
		assertAPIError(t, res, http.StatusNotFound, api.ErrorCodeMEETINGTYPENOTFOUND, "Тип встречи не найден")
	})

	t.Run("non-uuid meeting type id returns validation error", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/meeting-types/not-a-uuid/slots")
		if err != nil {
			t.Fatalf("GET slots: %v", err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				t.Errorf("close body: %v", err)
			}
		}()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		var body api.ApiError
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Code != api.ErrorCodeVALIDATIONERROR {
			t.Fatalf("code = %q, want %q", body.Code, api.ErrorCodeVALIDATIONERROR)
		}
		if body.Message == "" {
			t.Fatal("message is empty, want Russian validation message")
		}
	})
}

func assertAPIError(t *testing.T, res api.ListAvailableSlotsRes, wantStatus int, wantCode api.ErrorCode, wantMessage string) {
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
