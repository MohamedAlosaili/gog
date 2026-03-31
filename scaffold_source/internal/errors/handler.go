package errors

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/nayla-finance/go-nayla/logger"
)

type (
	ErrorHandlerProvider interface {
		ErrorHandler() *Handler
	}

	Handler struct {
		log logger.Logger
	}

	ErrorResponse struct {
		StatusCode int       `json:"statusCode"`
		ErrorCode  ErrorCode `json:"errorCode"`
		Message    string    `json:"message"`
		Timestamp  string    `json:"timestamp"`
		Path       string    `json:"path"`
	}
)

func NewErrorHandler(log logger.Logger) *Handler {
	return &Handler{log: log}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request, err error) {
	go reportError(err)
	h.errorResponseJSON(w, r, err)
}

func (h *Handler) errorResponseJSON(w http.ResponseWriter, r *http.Request, err error) {
	er := &ErrorResponse{}

	if appErr, ok := err.(*AppError); ok {
		er.ErrorCode = appErr.Code
		er.Message = appErr.Message
	} else {
		er.ErrorCode = ErrInternal
		er.Message = err.Error()
	}

	er.Path = r.URL.Path
	er.Timestamp = time.Now().Format(time.RFC3339)
	er.StatusCode = er.HttpStatus()

	h.log.Errorw(r.Context(), "🔥🔥🔥 Error ",
		"path", r.URL.Path,
		"request_id", r.Header.Get("X-Request-ID"),
		"status_code", er.StatusCode,
		"error", err.Error(),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(er.StatusCode)
	json.NewEncoder(w).Encode(er)
}

// Map error codes to HTTP status codes
func (e *ErrorResponse) HttpStatus() int {
	switch e.ErrorCode {
	case ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrBadRequest, ErrAccountAlreadyExists, ErrDuplicateEntry, ErrInvalidInput, ErrMissingField:
		return http.StatusBadRequest
	case ErrResourceNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func reportError(err error) {
	switch err := err.(type) {
	case *AppError:
		er := &ErrorResponse{
			ErrorCode: err.Code,
		}

		if er.HttpStatus() < http.StatusInternalServerError {
			return
		}
	}

	sentry.CaptureException(err)
}
