package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Error struct {
	Status  int    `json:"-"`
	Message string `json:"error"`
}

func (e *Error) Error() string { return e.Message }

func Err(status int, msg string) *Error { return &Error{Status: status, Message: msg} }

var (
	ErrNotFound     = Err(404, "পাওয়া যায়নি")
	ErrUnauthorized = Err(401, "লগইন প্রয়োজন")
	ErrForbidden    = Err(403, "এই কাজের অনুমতি নেই")
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func OK(w http.ResponseWriter, v any) { JSON(w, 200, v) }

func Fail(w http.ResponseWriter, err error) {
	var he *Error
	if errors.As(err, &he) {
		JSON(w, he.Status, he)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		JSON(w, 404, ErrNotFound)
		return
	}
	slog.Error("request failed", "err", err)
	JSON(w, 500, Err(500, "সার্ভারে সমস্যা হয়েছে"))
}

// H adapts a handler that returns an error.
func H(fn func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			Fail(w, err)
		}
	}
}

func Decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 8<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return Err(400, "অবৈধ অনুরোধ: "+err.Error())
	}
	return nil
}

func ParamInt(r *http.Request, name string) int64 {
	n, _ := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	return n
}

func QueryInt(r *http.Request, name string, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || n <= 0 {
		return def
	}
	return n
}
