// Package apierrors contains the centralized API error handler.
package apierrors

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

const (
	messageInvalidBody         = "Некорректное тело запроса"
	messageInvalidParams       = "Некорректные параметры запроса"
	messageDefaultValidation   = "Некорректный запрос"
	messageSlotOutOfWindow     = "Старт вне рабочих часов или 14-дневного окна"
	messageMeetingTypeNotFound = "Тип встречи не найден"
	messageSlotTaken           = "Выбранное время уже занято"
	messageNotFound            = "Ресурс не найден"
	messageInternalServerError = "Внутренняя ошибка сервера"
)

type mappedError struct {
	status  int
	code    api.ErrorCode
	message string
}

func mapRequestValidationError(err *ogenerrors.DecodeRequestError) (mappedError, bool) {
	var validationErr *validate.Error
	if !errors.As(err.Err, &validationErr) || len(validationErr.Fields) == 0 {
		return mappedError{}, false
	}

	field := validationErr.Fields[0]
	var message string
	switch field.Name {
	case "title":
		var maxLengthErr *validate.MaxLengthError
		if errors.As(field.Error, &maxLengthErr) {
			message = domain.MessageTitleTooLong
		} else {
			message = domain.MessageTitleRequired
		}
	case "description":
		var maxLengthErr *validate.MaxLengthError
		if errors.As(field.Error, &maxLengthErr) {
			message = domain.MessageDescriptionTooLong
		} else {
			message = domain.MessageDescriptionRequired
		}
	case "durationMinutes":
		message = domain.DurationValidationMessage()
	case "guestName":
		message = domain.MessageGuestNameRequired
	case "guestEmail":
		message = domain.MessageGuestEmailRequired
	case "guestNote":
		var maxLengthErr *validate.MaxLengthError
		if errors.As(field.Error, &maxLengthErr) {
			message = domain.MessageGuestNoteTooLong
		} else {
			message = domain.MessageGuestNoteInvalid
		}
	default:
		return mappedError{}, false
	}

	return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeVALIDATIONERROR, message: message}, true
}

func mapError(err error) mappedError {
	var validationErr *domain.ValidationError
	var decodeRequestErr *ogenerrors.DecodeRequestError
	var decodeParamsErr *ogenerrors.DecodeParamsError

	switch {
	case errors.As(err, &validationErr):
		message := validationErr.Message
		if message == "" {
			message = messageDefaultValidation
		}
		return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeVALIDATIONERROR, message: message}
	case errors.Is(err, domain.ErrValidation):
		return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeVALIDATIONERROR, message: messageDefaultValidation}
	case errors.Is(err, domain.ErrSlotOutOfWindow):
		return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeSLOTOUTOFWINDOW, message: messageSlotOutOfWindow}
	case errors.Is(err, domain.ErrMeetingTypeNotFound):
		return mappedError{status: http.StatusNotFound, code: api.ErrorCodeMEETINGTYPENOTFOUND, message: messageMeetingTypeNotFound}
	case errors.Is(err, domain.ErrSlotTaken):
		return mappedError{status: http.StatusConflict, code: api.ErrorCodeSLOTTAKEN, message: messageSlotTaken}
	case errors.As(err, &decodeRequestErr):
		if mapped, ok := mapRequestValidationError(decodeRequestErr); ok {
			return mapped
		}
		return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeVALIDATIONERROR, message: messageInvalidBody}
	case errors.As(err, &decodeParamsErr):
		return mappedError{status: http.StatusBadRequest, code: api.ErrorCodeVALIDATIONERROR, message: messageInvalidParams}
	default:
		return mappedError{
			status:  http.StatusInternalServerError,
			code:    api.ErrorCodeINTERNALERROR,
			message: messageInternalServerError,
		}
	}
}

func writePayload(w http.ResponseWriter, status int, payload []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

// Write writes a JSON ApiError response.
func Write(w http.ResponseWriter, status int, code api.ErrorCode, message string) {
	payload, err := json.Marshal(api.ApiError{Code: code, Message: message})
	if err != nil {
		fallback, _ := json.Marshal(api.ApiError{Code: api.ErrorCodeINTERNALERROR, Message: messageInternalServerError})
		writePayload(w, http.StatusInternalServerError, fallback)
		return
	}
	writePayload(w, status, payload)
}

// ErrorHandler maps domain, validation and unexpected errors to ApiError JSON.
func ErrorHandler(logger *slog.Logger) ogenerrors.ErrorHandler {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
		mapped := mapError(err)
		if mapped.status >= http.StatusInternalServerError && logger != nil {
			logger.ErrorContext(ctx, "unhandled API error",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		Write(w, mapped.status, mapped.code, mapped.message)
	}
}

// NotFound writes the standard JSON 404 response for unknown API routes.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	Write(w, http.StatusNotFound, api.ErrorCodeNOTFOUND, messageNotFound)
}

// MethodNotAllowed writes the standard JSON 404 response for unsupported methods.
func MethodNotAllowed(w http.ResponseWriter, _ *http.Request, _ string) {
	Write(w, http.StatusNotFound, api.ErrorCodeNOTFOUND, messageNotFound)
}
