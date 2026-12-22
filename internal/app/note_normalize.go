package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

// normalizeGuestNoteRequest normalizes a string guestNote before the generated
// decoder checks @maxLength, so the limit applies to the normalized value.
func normalizeGuestNoteRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/bookings" || r.Body == nil {
			next.ServeHTTP(w, r)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		normalized, changed := normalizeGuestNoteBody(body)
		if !changed {
			normalized = body
		}
		r.Body = io.NopCloser(bytes.NewReader(normalized))
		r.ContentLength = int64(len(normalized))
		next.ServeHTTP(w, r)
	})
}

func normalizeGuestNoteBody(body []byte) ([]byte, bool) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, false
	}
	rawNote, ok := payload["guestNote"]
	if !ok {
		return body, false
	}
	var note string
	if err := json.Unmarshal(rawNote, &note); err != nil {
		return body, false
	}
	normalized := domain.NormalizeGuestNote(note)
	if normalized == note {
		return body, false
	}
	encodedNote, err := json.Marshal(normalized)
	if err != nil {
		return body, false
	}
	payload["guestNote"] = encodedNote
	rewritten, err := json.Marshal(payload)
	if err != nil {
		return body, false
	}
	return rewritten, true
}
