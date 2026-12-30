// Package apperror has the errors that users may read. Every other error stays internal.
package apperror

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// Error tells the user, in Indonesian, what went wrong or what to correct.
type Error struct {
	Status  int
	Message string
	cause   error
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Unwrap() error { return e.cause }

// With returns an error of the same kind with a more specific message.
func (e *Error) With(format string, args ...any) *Error {
	return &Error{Status: e.Status, Message: fmt.Sprintf(format, args...), cause: e}
}

func newError(status int, format string, args []any) *Error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}

// BadRequest means the submitted data must be corrected.
func BadRequest(format string, args ...any) *Error {
	return newError(http.StatusBadRequest, format, args)
}

func Unauthorized(format string, args ...any) *Error {
	return newError(http.StatusUnauthorized, format, args)
}

func Forbidden(format string, args ...any) *Error {
	return newError(http.StatusForbidden, format, args)
}

func NotFound(format string, args ...any) *Error {
	return newError(http.StatusNotFound, format, args)
}

// Conflict means the request does not fit the current state, such as a request that was already
// approved.
func Conflict(format string, args ...any) *Error {
	return newError(http.StatusConflict, format, args)
}

// Unprocessable means other data must be corrected before the request can work.
func Unprocessable(format string, args ...any) *Error {
	return newError(http.StatusUnprocessableEntity, format, args)
}

func TooManyRequests(format string, args ...any) *Error {
	return newError(http.StatusTooManyRequests, format, args)
}

// IfMissing replaces err with the message if the record does not exist. Other errors, such as a
// lost database connection, stay as they are.
func IfMissing(err error, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFound("%s", message)
	}
	return err
}

// IfDuplicate replaces err with the message if a unique value is already taken.
func IfDuplicate(err error, message string) error {
	if isDuplicate(err) {
		return Conflict("%s", message)
	}
	return err
}

// Prefix puts a subject, such as a name, before the message. It keeps internal errors internal.
func Prefix(subject string, err error) error {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr.With("%s: %s", subject, appErr.Message)
	}
	return fmt.Errorf("%s: %w", subject, err)
}

// From returns what the user may know about err, or nil if it is internal.
func From(err error) *Error {
	var appErr *Error
	switch {
	case errors.As(err, &appErr):
		return appErr
	case errors.Is(err, gorm.ErrRecordNotFound):
		return NotFound("Data tidak ditemukan")
	case isDuplicate(err):
		return Conflict("Data yang sama sudah ada")
	case isMySQL(err, mysqlRowIsReferenced):
		return Conflict("Data masih dipakai, jadi tidak bisa dihapus")
	default:
		return nil
	}
}

const (
	mysqlDuplicateEntry  = 1062
	mysqlRowIsReferenced = 1451
)

func isDuplicate(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey) || isMySQL(err, mysqlDuplicateEntry)
}

func isMySQL(err error, number uint16) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == number
}
