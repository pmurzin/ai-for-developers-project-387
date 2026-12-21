package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"uuid"

	"github.com/ogen-go/ogen/ogenerrors"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/api/handlers"
	"github.com/pmurzin/ai-for-developers-project-387/internal/app"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
	"github.com/pmurzin/ai-for-developers-project-387/internal/store"
)

func newTestServer(t *testing.T, handler api.Handler) *httptest.Server {
	t.Helper()

	staticFS := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><div id=\"root\"></div>")},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	appHandler, err := app.New(handler, staticFS, logger)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	server := httptest.NewServer(appHandler)
	t.Cleanup(server.Close)
	return server
}

var fixedNow = time.Date(2026, time.December, 9, 10, 0, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}

func newRealServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServer(t, handlers.New(store.New(), fixedClock))
}

type stubHandler struct {
	api.UnimplementedHandler
	listMeetingTypes func(ctx context.Context) (api.ListMeetingTypesRes, error)
}

func (h stubHandler) ListMeetingTypes(ctx context.Context) (api.ListMeetingTypesRes, error) {
	return h.listMeetingTypes(ctx)
}

func newClient(t *testing.T, server *httptest.Server) *api.Client {
	t.Helper()
	client, err := api.NewClient(server.URL)
	if err != nil {
		t.Fatalf("api.NewClient: %v", err)
	}
	return client
}

func TestHealthz(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	health, err := client.Healthz(context.Background())
	if err != nil {
		t.Fatalf("Healthz: %v", err)
	}
	if health.Status != api.HealthStatusOk {
		t.Fatalf("status = %q, want %q", health.Status, api.HealthStatusOk)
	}
}

func TestListMeetingTypes(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	res, err := client.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("ListMeetingTypes: %v", err)
	}
	list, ok := res.(*api.MeetingTypeList)
	if !ok {
		t.Fatalf("response = %T, want *api.MeetingTypeList", res)
	}
	if list.Items == nil {
		t.Fatal("items = nil, want empty slice")
	}
	if len(list.Items) != 0 {
		t.Fatalf("len(items) = %d, want 0", len(list.Items))
	}

	resp, err := http.Get(server.URL + "/api/v1/meeting-types")
	if err != nil {
		t.Fatalf("GET /api/v1/meeting-types: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got := strings.TrimSpace(string(body)); got != `{"items":[]}` {
		t.Fatalf("body = %q, want %q", got, `{"items":[]}`)
	}
}

func TestErrorTaxonomy(t *testing.T) {
	tests := []struct {
		name        string
		handlerErr  error
		wantStatus  int
		wantCode    api.ErrorCode
		wantMessage string
	}{
		{
			name:        "validation error with message",
			handlerErr:  domain.NewValidationError("Укажите название"),
			wantStatus:  http.StatusBadRequest,
			wantCode:    api.ErrorCodeVALIDATIONERROR,
			wantMessage: "Укажите название",
		},
		{
			name:        "bare validation sentinel",
			handlerErr:  domain.ErrValidation,
			wantStatus:  http.StatusBadRequest,
			wantCode:    api.ErrorCodeVALIDATIONERROR,
			wantMessage: "Некорректный запрос",
		},
		{
			name: "ogen request decode error",
			handlerErr: &ogenerrors.DecodeRequestError{
				OperationContext: ogenerrors.OperationContext{
					Name: string(api.ListMeetingTypesOperation),
					ID:   "listMeetingTypes",
				},
				Err: errors.New("invalid json"),
			},
			wantStatus:  http.StatusBadRequest,
			wantCode:    api.ErrorCodeVALIDATIONERROR,
			wantMessage: "Некорректное тело запроса",
		},
		{
			name:        "slot out of window",
			handlerErr:  domain.ErrSlotOutOfWindow,
			wantStatus:  http.StatusBadRequest,
			wantCode:    api.ErrorCodeSLOTOUTOFWINDOW,
			wantMessage: "Старт вне рабочих часов или 14-дневного окна",
		},
		{
			name:        "meeting type not found wrapped",
			handlerErr:  fmt.Errorf("lookup meeting type: %w", domain.ErrMeetingTypeNotFound),
			wantStatus:  http.StatusNotFound,
			wantCode:    api.ErrorCodeMEETINGTYPENOTFOUND,
			wantMessage: "Тип встречи не найден",
		},
		{
			name:        "slot taken",
			handlerErr:  domain.ErrSlotTaken,
			wantStatus:  http.StatusConflict,
			wantCode:    api.ErrorCodeSLOTTAKEN,
			wantMessage: "Выбранное время уже занято",
		},
		{
			name:        "unexpected error",
			handlerErr:  errors.New("secret internal details"),
			wantStatus:  http.StatusInternalServerError,
			wantCode:    api.ErrorCodeINTERNALERROR,
			wantMessage: "Внутренняя ошибка сервера",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, stubHandler{
				listMeetingTypes: func(context.Context) (api.ListMeetingTypesRes, error) {
					return nil, tt.handlerErr
				},
			})
			client := newClient(t, server)

			res, err := client.ListMeetingTypes(context.Background())
			if err != nil {
				t.Fatalf("ListMeetingTypes: %v", err)
			}
			apiErr, ok := res.(*api.ApiErrorStatusCode)
			if !ok {
				t.Fatalf("response = %T, want *api.ApiErrorStatusCode", res)
			}
			if apiErr.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", apiErr.StatusCode, tt.wantStatus)
			}
			if apiErr.Response.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", apiErr.Response.Code, tt.wantCode)
			}
			if apiErr.Response.Message != tt.wantMessage {
				t.Fatalf("message = %q, want %q", apiErr.Response.Message, tt.wantMessage)
			}
		})
	}
}

func TestAPINotFoundJSON(t *testing.T) {
	server := newRealServer(t)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "unknown api route", method: http.MethodGet, path: "/api/v1/unknown"},
		{name: "unsupported method on contract route", method: http.MethodPatch, path: "/api/v1/meeting-types"},
		{name: "unsupported delete method", method: http.MethodDelete, path: "/api/v1/meeting-types"},
		{name: "api root", method: http.MethodGet, path: "/api"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, server.URL+tt.path, nil)
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("%s %s: %v", tt.method, tt.path, err)
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					t.Errorf("close body: %v", err)
				}
			}()

			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
			}
			if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
				t.Fatalf("Content-Type = %q, want application/json", contentType)
			}
			var body api.ApiError
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Code != api.ErrorCodeNOTFOUND {
				t.Fatalf("code = %q, want %q", body.Code, api.ErrorCodeNOTFOUND)
			}
			if body.Message != "Ресурс не найден" {
				t.Fatalf("message = %q, want %q", body.Message, "Ресурс не найден")
			}
		})
	}
}

func TestSPAFallback(t *testing.T) {
	server := newRealServer(t)

	for _, path := range []string{"/", "/book", "/organizer", "/unknown"} {
		t.Run(path, func(t *testing.T) {
			resp, err := http.Get(server.URL + path)
			if err != nil {
				t.Fatalf("GET %s: %v", path, err)
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					t.Errorf("close body: %v", err)
				}
			}()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if !strings.Contains(string(body), `<div id="root">`) {
				t.Fatalf("unexpected SPA body: %q", body)
			}
		})
	}
}

func TestDocsSwaggerUI(t *testing.T) {
	server := newRealServer(t)

	resp, err := http.Get(server.URL + "/docs")
	if err != nil {
		t.Fatalf("GET /docs: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", contentType)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	html := string(body)
	for _, want := range []string{
		"SwaggerUIBundle",
		"https://unpkg.com/swagger-ui-dist@5/",
		`url: "/openapi.yaml"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("/docs body does not contain %q", want)
		}
	}
}

func TestOpenAPISpecFromEmbedMatchesCommittedFile(t *testing.T) {
	server := newRealServer(t)

	resp, err := http.Get(server.URL + "/openapi.yaml")
	if err != nil {
		t.Fatalf("GET /openapi.yaml: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/yaml") {
		t.Fatalf("Content-Type = %q, want application/yaml", contentType)
	}
	served, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	committed, err := os.ReadFile("../../openapi/openapi.yaml")
	if err != nil {
		t.Fatalf("read committed spec: %v", err)
	}
	if !bytes.Equal(served, committed) {
		t.Fatalf("served /openapi.yaml (%d bytes) does not match committed openapi/openapi.yaml (%d bytes)",
			len(served), len(committed))
	}
}

func TestGetOrganizerProfile(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	profile, err := client.GetOrganizerProfile(context.Background())
	if err != nil {
		t.Fatalf("GetOrganizerProfile: %v", err)
	}

	params := domain.DefaultCalendarParams
	if profile.Timezone != params.Timezone {
		t.Fatalf("Timezone = %q, want %q", profile.Timezone, params.Timezone)
	}
	if len(profile.WorkingDays) != len(params.WorkingDays) {
		t.Fatalf("WorkingDays = %v, want %v", profile.WorkingDays, params.WorkingDays)
	}
	for i, day := range params.WorkingDays {
		if profile.WorkingDays[i] != int32(day) {
			t.Fatalf("WorkingDays = %v, want %v", profile.WorkingDays, params.WorkingDays)
		}
	}
	if profile.WorkStart != params.WorkStart || profile.WorkEnd != params.WorkEnd {
		t.Fatalf("work hours = %s-%s, want %s-%s",
			profile.WorkStart, profile.WorkEnd, params.WorkStart, params.WorkEnd)
	}
	if profile.SlotStepMinutes != int32(params.SlotStepMinutes) {
		t.Fatalf("SlotStepMinutes = %d, want %d", profile.SlotStepMinutes, params.SlotStepMinutes)
	}
	if profile.WindowDays != int32(params.WindowDays) {
		t.Fatalf("WindowDays = %d, want %d", profile.WindowDays, params.WindowDays)
	}
	if profile.MinDurationMinutes != int32(params.MinDurationMinutes) {
		t.Fatalf("MinDurationMinutes = %d, want %d", profile.MinDurationMinutes, params.MinDurationMinutes)
	}
	if profile.MaxDurationMinutes != int32(params.MaxDurationMinutes) {
		t.Fatalf("MaxDurationMinutes = %d, want %d", profile.MaxDurationMinutes, params.MaxDurationMinutes)
	}
	if profile.DurationStepMinutes != int32(params.DurationStepMinutes) {
		t.Fatalf("DurationStepMinutes = %d, want %d", profile.DurationStepMinutes, params.DurationStepMinutes)
	}
}

func TestCreateMeetingType(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	res, err := client.CreateMeetingType(context.Background(), &api.CreateMeetingTypeRequest{
		Title:           "  Консультация  ",
		Description:     "  Разбор задачи  ",
		DurationMinutes: 30,
	})
	if err != nil {
		t.Fatalf("CreateMeetingType: %v", err)
	}
	created, ok := res.(*api.MeetingType)
	if !ok {
		t.Fatalf("response = %T, want *api.MeetingType", res)
	}
	if created.ID == uuid.Nil() {
		t.Fatal("ID = nil UUID, want generated UUID")
	}
	if created.Title != "Консультация" {
		t.Fatalf("Title = %q, want %q", created.Title, "Консультация")
	}
	if created.Description != "Разбор задачи" {
		t.Fatalf("Description = %q, want %q", created.Description, "Разбор задачи")
	}
	if created.DurationMinutes != 30 {
		t.Fatalf("DurationMinutes = %d, want 30", created.DurationMinutes)
	}
	if !created.CreatedAt.Equal(fixedNow) {
		t.Fatalf("CreatedAt = %v, want %v", created.CreatedAt, fixedNow)
	}
	if created.CreatedAt.Location() != time.UTC {
		t.Fatalf("CreatedAt location = %v, want UTC", created.CreatedAt.Location())
	}

	resp, err := http.Post(server.URL+"/api/v1/meeting-types", "application/json",
		strings.NewReader(`{"title":"Знакомство","description":"Короткий звонок","durationMinutes":15}`))
	if err != nil {
		t.Fatalf("POST /api/v1/meeting-types: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
}

func TestCreateMeetingTypeValidation(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	tests := []struct {
		name        string
		req         *api.CreateMeetingTypeRequest
		wantMessage string
	}{
		{
			name: "whitespace title",
			req: &api.CreateMeetingTypeRequest{
				Title:           "   ",
				Description:     "Разбор задачи",
				DurationMinutes: 30,
			},
			wantMessage: "Укажите название",
		},
		{
			name: "title too long",
			req: &api.CreateMeetingTypeRequest{
				Title:           strings.Repeat("a", 101),
				Description:     "Разбор задачи",
				DurationMinutes: 30,
			},
			wantMessage: "Название не должно превышать 100 символов",
		},
		{
			name: "whitespace description",
			req: &api.CreateMeetingTypeRequest{
				Title:           "Консультация",
				Description:     "   ",
				DurationMinutes: 30,
			},
			wantMessage: "Укажите описание",
		},
		{
			name: "description too long",
			req: &api.CreateMeetingTypeRequest{
				Title:           "Консультация",
				Description:     strings.Repeat("a", 501),
				DurationMinutes: 30,
			},
			wantMessage: "Описание не должно превышать 500 символов",
		},
		{
			name: "duration below minimum",
			req: &api.CreateMeetingTypeRequest{
				Title:           "Консультация",
				Description:     "Разбор задачи",
				DurationMinutes: 10,
			},
			wantMessage: "Длительность — от 15 до 240 минут, кратно 15",
		},
		{
			name: "duration above maximum",
			req: &api.CreateMeetingTypeRequest{
				Title:           "Консультация",
				Description:     "Разбор задачи",
				DurationMinutes: 250,
			},
			wantMessage: "Длительность — от 15 до 240 минут, кратно 15",
		},
		{
			name: "duration not multiple of 15",
			req: &api.CreateMeetingTypeRequest{
				Title:           "Консультация",
				Description:     "Разбор задачи",
				DurationMinutes: 20,
			},
			wantMessage: "Длительность — от 15 до 240 минут, кратно 15",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := client.CreateMeetingType(context.Background(), tt.req)
			if err != nil {
				t.Fatalf("CreateMeetingType: %v", err)
			}
			apiErr, ok := res.(*api.ApiErrorStatusCode)
			if !ok {
				t.Fatalf("response = %T, want *api.ApiErrorStatusCode", res)
			}
			if apiErr.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
			}
			if apiErr.Response.Code != api.ErrorCodeVALIDATIONERROR {
				t.Fatalf("code = %q, want %q", apiErr.Response.Code, api.ErrorCodeVALIDATIONERROR)
			}
			if apiErr.Response.Message != tt.wantMessage {
				t.Fatalf("message = %q, want %q", apiErr.Response.Message, tt.wantMessage)
			}
		})
	}

	t.Run("invalid JSON body", func(t *testing.T) {
		resp, err := http.Post(server.URL+"/api/v1/meeting-types", "application/json", strings.NewReader(`{`))
		if err != nil {
			t.Fatalf("POST /api/v1/meeting-types: %v", err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				t.Errorf("close body: %v", err)
			}
		}()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
		}
		var body api.ApiError
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Code != api.ErrorCodeVALIDATIONERROR {
			t.Fatalf("code = %q, want %q", body.Code, api.ErrorCodeVALIDATIONERROR)
		}
		if body.Message != "Некорректное тело запроса" {
			t.Fatalf("message = %q, want %q", body.Message, "Некорректное тело запроса")
		}
	})

	listRes, err := client.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("ListMeetingTypes: %v", err)
	}
	list, ok := listRes.(*api.MeetingTypeList)
	if !ok {
		t.Fatalf("response = %T, want *api.MeetingTypeList", listRes)
	}
	if len(list.Items) != 0 {
		t.Fatalf("len(items) = %d, want 0 after failed creates", len(list.Items))
	}
}

func TestMeetingTypesCreationOrder(t *testing.T) {
	server := newRealServer(t)
	client := newClient(t, server)

	titles := []string{"Первая", "Вторая", "Третья"}
	for _, title := range titles {
		res, err := client.CreateMeetingType(context.Background(), &api.CreateMeetingTypeRequest{
			Title:           title,
			Description:     "Описание " + title,
			DurationMinutes: 30,
		})
		if err != nil {
			t.Fatalf("CreateMeetingType(%q): %v", title, err)
		}
		if _, ok := res.(*api.MeetingType); !ok {
			t.Fatalf("response = %T, want *api.MeetingType", res)
		}
	}

	res, err := client.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("ListMeetingTypes: %v", err)
	}
	list, ok := res.(*api.MeetingTypeList)
	if !ok {
		t.Fatalf("response = %T, want *api.MeetingTypeList", res)
	}
	if len(list.Items) != len(titles) {
		t.Fatalf("len(items) = %d, want %d", len(list.Items), len(titles))
	}
	for i, title := range titles {
		if list.Items[i].Title != title {
			t.Fatalf("items[%d].Title = %q, want %q", i, list.Items[i].Title, title)
		}
	}
}
