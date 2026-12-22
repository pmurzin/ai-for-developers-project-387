package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func rawRequest(t *testing.T, method, url, body string) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("NewRequest(%s %s): %v", method, url, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s %s body: %v", method, url, err)
	}
	if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("%s %s Content-Type = %q, want application/json", method, url, contentType)
	}
	return resp.StatusCode, resp.Header, payload
}

func rawJSONObject(t *testing.T, payload []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(payload))
	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		t.Fatalf("decode JSON object %s: %v", payload, err)
	}
	return object
}

func assertExactKeys(t *testing.T, object map[string]any, wantKeys ...string) {
	t.Helper()
	if len(object) != len(wantKeys) {
		t.Fatalf("object keys = %v, want exactly %v", mapKeys(object), wantKeys)
	}
	for _, key := range wantKeys {
		if _, ok := object[key]; !ok {
			t.Fatalf("object keys = %v, missing %q", mapKeys(object), key)
		}
	}
}

func mapKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	return keys
}

func assertRawAPIError(t *testing.T, status, wantStatus int, payload []byte, wantCode, wantMessage string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status = %d, want %d", status, wantStatus)
	}
	object := rawJSONObject(t, payload)
	assertExactKeys(t, object, "code", "message")
	if object["code"] != wantCode || object["message"] != wantMessage {
		t.Fatalf("error body = %v, want code=%q message=%q", object, wantCode, wantMessage)
	}
}

func TestContractResponseCodesAndBodies(t *testing.T) {
	server := newRealServer(t)
	baseURL := server.URL

	status, _, payload := rawRequest(t, http.MethodGet, baseURL+"/healthz", "")
	if status != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", status)
	}
	health := rawJSONObject(t, payload)
	assertExactKeys(t, health, "status")
	if health["status"] != "ok" {
		t.Fatalf("health status = %v, want ok", health["status"])
	}

	status, _, payload = rawRequest(t, http.MethodGet, baseURL+"/api/v1/organizer", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/v1/organizer status = %d, want 200", status)
	}
	profile := rawJSONObject(t, payload)
	assertExactKeys(t, profile,
		"timezone",
		"workingDays",
		"workStart",
		"workEnd",
		"slotStepMinutes",
		"windowDays",
		"minDurationMinutes",
		"maxDurationMinutes",
		"durationStepMinutes",
	)

	status, _, payload = rawRequest(t, http.MethodGet, baseURL+"/api/v1/meeting-types", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/v1/meeting-types status = %d, want 200", status)
	}
	if got := strings.TrimSpace(string(payload)); got != `{"items":[]}` {
		t.Fatalf("meeting types body = %q, want %q", got, `{"items":[]}`)
	}

	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/meeting-types",
		`{"title":"Час","description":"Длительная встреча","durationMinutes":60}`)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/v1/meeting-types (long) status = %d, want 201", status)
	}
	longType := rawJSONObject(t, payload)
	assertExactKeys(t, longType, "id", "title", "description", "durationMinutes", "createdAt")
	longTypeID, ok := longType["id"].(string)
	if !ok || longTypeID == "" {
		t.Fatalf("meeting type id = %v, want non-empty string", longType["id"])
	}

	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/meeting-types",
		`{"title":"Полчаса","description":"Короткая встреча","durationMinutes":30}`)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/v1/meeting-types (short) status = %d, want 201", status)
	}
	shortType := rawJSONObject(t, payload)
	assertExactKeys(t, shortType, "id", "title", "description", "durationMinutes", "createdAt")
	shortTypeID, ok := shortType["id"].(string)
	if !ok || shortTypeID == "" {
		t.Fatalf("meeting type id = %v, want non-empty string", shortType["id"])
	}

	bookingBody := fmt.Sprintf(
		`{"meetingTypeId":%q,"start":"2026-12-10T10:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`,
		longTypeID,
	)
	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", bookingBody)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/v1/bookings status = %d, want 201: %s", status, payload)
	}
	booking := rawJSONObject(t, payload)
	assertExactKeys(t, booking,
		"id",
		"meetingTypeId",
		"meetingTypeTitle",
		"start",
		"end",
		"guestName",
		"guestEmail",
		"createdAt",
	)
	if booking["meetingTypeId"] != longTypeID ||
		booking["meetingTypeTitle"] != "Час" ||
		booking["start"] != "2026-12-10T10:00:00Z" ||
		booking["end"] != "2026-12-10T11:00:00Z" ||
		booking["guestName"] != "Иван" ||
		booking["guestEmail"] != "ivan@example.com" ||
		booking["createdAt"] != "2026-12-09T10:00:00Z" {
		t.Fatalf("booking body = %v, does not match contract fields and fixed clock", booking)
	}

	conflictBody := fmt.Sprintf(
		`{"meetingTypeId":%q,"start":"2026-12-10T10:30:00Z","guestName":"Гость 2","guestEmail":"guest2@example.com"}`,
		shortTypeID,
	)
	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", conflictBody)
	assertRawAPIError(t, status, http.StatusConflict, payload, "SLOT_TAKEN", "Выбранное время уже занято")

	status, _, payload = rawRequest(t, http.MethodGet,
		fmt.Sprintf("%s/api/v1/meeting-types/%s/slots?from=2026-12-10&to=2026-12-10", baseURL, shortTypeID), "")
	if status != http.StatusOK {
		t.Fatalf("GET slots status = %d, want 200", status)
	}
	slotList := rawJSONObject(t, payload)
	assertExactKeys(t, slotList, "items")
	slots, ok := slotList["items"].([]any)
	if !ok || len(slots) == 0 {
		t.Fatalf("slots items = %v, want non-empty array", slotList["items"])
	}
	starts := make(map[string]bool, len(slots))
	for _, rawSlot := range slots {
		slot, ok := rawSlot.(map[string]any)
		if !ok {
			t.Fatalf("slot = %T, want object", rawSlot)
		}
		assertExactKeys(t, slot, "start", "end")
		start, _ := slot["start"].(string)
		starts[start] = true
	}
	if starts["2026-12-10T10:00:00Z"] || starts["2026-12-10T10:30:00Z"] {
		t.Fatalf("overlapping slots still offered: %v", starts)
	}
	if !starts["2026-12-10T09:30:00Z"] || !starts["2026-12-10T11:00:00Z"] {
		t.Fatalf("adjacent slots missing: 09:30=%v 11:00=%v",
			starts["2026-12-10T09:30:00Z"], starts["2026-12-10T11:00:00Z"])
	}

	status, _, payload = rawRequest(t, http.MethodGet, baseURL+"/api/v1/bookings?upcoming=true", "")
	if status != http.StatusOK {
		t.Fatalf("GET bookings status = %d, want 200", status)
	}
	bookingList := rawJSONObject(t, payload)
	assertExactKeys(t, bookingList, "items")
	items, ok := bookingList["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("bookings items = %v, want one booking", bookingList["items"])
	}
	upcoming, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("booking = %T, want object", items[0])
	}
	assertExactKeys(t, upcoming,
		"id",
		"meetingTypeId",
		"meetingTypeTitle",
		"start",
		"end",
		"guestName",
		"guestEmail",
		"createdAt",
	)

	withNoteBody := fmt.Sprintf(
		`{"meetingTypeId":%q,"start":"2026-12-10T12:00:00Z","guestName":"Анна","guestEmail":"anna@example.com","guestNote":"  Тема\r\nВопрос  "}`,
		shortTypeID,
	)
	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", withNoteBody)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/v1/bookings with note status = %d, want 201: %s", status, payload)
	}
	bookingWithNote := rawJSONObject(t, payload)
	assertExactKeys(t, bookingWithNote,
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
	if bookingWithNote["guestNote"] != "Тема\nВопрос" {
		t.Fatalf("guestNote = %v, want normalized note", bookingWithNote["guestNote"])
	}

	blankNoteBody := fmt.Sprintf(
		`{"meetingTypeId":%q,"start":"2026-12-10T12:30:00Z","guestName":"Ольга","guestEmail":"olga@example.com","guestNote":"   "}`,
		shortTypeID,
	)
	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", blankNoteBody)
	if status != http.StatusCreated {
		t.Fatalf("POST /api/v1/bookings with blank note status = %d, want 201: %s", status, payload)
	}
	bookingWithBlankNote := rawJSONObject(t, payload)
	assertExactKeys(t, bookingWithBlankNote,
		"id",
		"meetingTypeId",
		"meetingTypeTitle",
		"start",
		"end",
		"guestName",
		"guestEmail",
		"createdAt",
	)

	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", `{`)
	assertRawAPIError(t, status, http.StatusBadRequest, payload, "VALIDATION_ERROR", "Некорректное тело запроса")

	missingGuestBody := fmt.Sprintf(
		`{"meetingTypeId":%q,"start":"2026-12-10T12:00:00Z","guestEmail":"ivan@example.com"}`,
		shortTypeID,
	)
	status, _, payload = rawRequest(t, http.MethodPost, baseURL+"/api/v1/bookings", missingGuestBody)
	assertRawAPIError(t, status, http.StatusBadRequest, payload, "VALIDATION_ERROR", "Укажите имя гостя")

	status, _, payload = rawRequest(t, http.MethodGet,
		baseURL+"/api/v1/meeting-types/00000000-0000-0000-0000-000000000000/slots", "")
	assertRawAPIError(t, status, http.StatusNotFound, payload, "MEETING_TYPE_NOT_FOUND", "Тип встречи не найден")
}
