package apperror

import "net/http"

type Error struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *Error) Error() string { return e.Message }

// The repository returns these two directly.
var (
	ErrNotFound  = &Error{http.StatusNotFound, "02", "Fraud rule not found"}
	ErrDuplicate = &Error{http.StatusConflict, "03", "rule_code already exists"}
)

func InvalidInput(msg string) *Error {
	return &Error{http.StatusBadRequest, "01", msg}
}

// Internal is all a client ever sees for an unexpected failure: no details, no stack trace.
var Internal = &Error{http.StatusInternalServerError, "99", "Internal system error"}
