package httpx

import (
	"encoding/json"
	"net/http"
	"sync/atomic"

	"github.com/frauelster/errorx"
	"github.com/frauelster/logger"
)

type devAppError struct {
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	ApiMessage string         `json:"api_message,omitempty"`
	Origin     string         `json:"origin,omitempty"`
	StatusCode int            `json:"status_code"`
	Values     map[string]any `json:"values,omitempty"`
	Cause      string         `json:"cause,omitempty"`
}

var isDev atomic.Bool

func EnableDevMode() {
	isDev.Store(true)
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	if isDev.Load() {
		encoder.SetIndent("", "  ")
	}
	encoder.Encode(v)
}

func WriteError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*errorx.AppError)
	if !ok {
		appErr = errorx.Define("api:internal_error", "An internal error occurred").WithCause(err)
	}

	if appErr.StatusCode == 0 {
		logger.Error("Error without status code", "error", appErr)
		appErr.StatusCode = http.StatusInternalServerError
	}

	devErr := devAppError{
		Code:       appErr.Code,
		Message:    appErr.Message,
		ApiMessage: appErr.ApiMessage,
		Origin:     appErr.Origin,
		StatusCode: appErr.StatusCode,
		Values:     appErr.Values,
	}
	if appErr.Cause != nil {
		devErr.Cause = appErr.Cause.Error()
	}

	if appErr.StatusCode >= http.StatusInternalServerError {
		logger.Error("Unhandled error", "error", devErr)
	}

	if isDev.Load() {
		WriteJSON(w, appErr.StatusCode, devErr)
		return
	}

	WriteJSON(w, appErr.StatusCode, appErr)
}
