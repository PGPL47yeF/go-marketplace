package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"marketplace/internal/domain"
)

const maxJSONBody = 1 << 20

type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeErrorBody(w http.ResponseWriter, status int, code, msg string, fields map[string]string) {
	writeJSON(w, status, errorBody{Error: errorPayload{Code: code, Message: msg, Fields: fields}})
}

// writeError переводит доменные ошибки в HTTP-ответы. Неожиданные ошибки логируются,
// а клиент получает обезличенное сообщение без деталей реализации.
func (h *handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var verr *domain.ValidationError
	var maxBytes *http.MaxBytesError
	var badReq *badRequestError

	switch {
	case errors.Is(err, domain.ErrConflict):
		var fields map[string]string
		if errors.As(err, &verr) {
			fields = verr.Fields
		}
		writeErrorBody(w, http.StatusConflict, "conflict", "конфликт данных", fields)
	case errors.As(err, &verr):
		writeErrorBody(w, http.StatusUnprocessableEntity, "validation_error", "некорректные данные", verr.Fields)
	case errors.As(err, &badReq):
		writeErrorBody(w, http.StatusBadRequest, "bad_request", badReq.msg, nil)
	case errors.As(err, &maxBytes):
		writeErrorBody(w, http.StatusRequestEntityTooLarge, "payload_too_large", "слишком большой запрос", nil)
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeErrorBody(w, http.StatusUnauthorized, "invalid_credentials", "неверный email или пароль", nil)
	case errors.Is(err, domain.ErrUnauthorized):
		writeErrorBody(w, http.StatusUnauthorized, "unauthorized", "требуется авторизация", nil)
	case errors.Is(err, domain.ErrForbidden):
		writeErrorBody(w, http.StatusForbidden, "forbidden", "недостаточно прав", nil)
	case errors.Is(err, domain.ErrNotFound):
		writeErrorBody(w, http.StatusNotFound, "not_found", "не найдено", nil)
	case errors.Is(err, context.DeadlineExceeded):
		h.log.WarnContext(r.Context(), "request timeout", "error", err)
		writeErrorBody(w, http.StatusGatewayTimeout, "timeout", "превышено время ожидания", nil)
	case errors.Is(err, context.Canceled):
		// Клиент закрыл соединение — отвечать некому.
	default:
		h.log.ErrorContext(r.Context(), "internal error", "error", err, "path", r.URL.Path)
		writeErrorBody(w, http.StatusInternalServerError, "internal_error", "внутренняя ошибка сервера", nil)
	}
}

type badRequestError struct{ msg string }

func (e *badRequestError) Error() string { return e.msg }

func badRequest(format string, args ...any) error {
	return &badRequestError{msg: fmt.Sprintf(format, args...)}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxBytes *http.MaxBytesError
		if errors.As(err, &maxBytes) {
			return err
		}
		return badRequest("некорректный JSON: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return badRequest("тело запроса должно содержать один JSON-объект")
	}
	return nil
}
