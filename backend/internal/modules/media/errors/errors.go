// Package errors defines the single, stable error contract of the Media
// Engine. Every Media HTTP response that fails carries one of the codes below
// in `error.code`; SDKs switch on the code, never on the message.
//
// Services return *Error values (or plain errors, which are treated as
// internal). Handlers call Respond, which maps the error to its HTTP status,
// hides internal details of 5xx errors, and logs them.
package errors

import (
	stderrors "errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/pkg/response"
)

// Code is a stable, machine-readable Media error code.
type Code string

// Canonical Media error codes — see docs/internal/MEDIA_CANONICAL_CONTRACT.md §8.
const (
	CodeInvalidRequest       Code = "MEDIA_INVALID_REQUEST"
	CodeValidationFailed     Code = "MEDIA_VALIDATION_FAILED"
	CodeUnauthorized         Code = "MEDIA_UNAUTHORIZED"
	CodeForbidden            Code = "MEDIA_FORBIDDEN"
	CodeProjectAccessDenied  Code = "MEDIA_PROJECT_ACCESS_DENIED"
	CodeNotHost              Code = "MEDIA_NOT_HOST"
	CodeInsufficientRank     Code = "MEDIA_INSUFFICIENT_RANK"
	CodeParticipantMismatch  Code = "MEDIA_PARTICIPANT_MISMATCH"
	CodeDisabled             Code = "MEDIA_DISABLED"
	CodeModerationDisabled   Code = "MEDIA_MODERATION_DISABLED"
	CodeGuestsNotAllowed     Code = "MEDIA_GUESTS_NOT_ALLOWED"
	CodeRoomLocked           Code = "MEDIA_ROOM_LOCKED"
	CodeKicked               Code = "MEDIA_KICKED"
	CodeBanned               Code = "MEDIA_BANNED"
	CodePublishNotAllowed    Code = "MEDIA_PUBLISH_NOT_ALLOWED"
	CodeWaitingRoomRequired  Code = "MEDIA_WAITING_ROOM_REQUIRED"
	CodeNotAdmitted          Code = "MEDIA_NOT_ADMITTED"
	CodeInvalidPassword      Code = "MEDIA_INVALID_PASSWORD"
	CodeInBreakout           Code = "MEDIA_IN_BREAKOUT"
	CodeSessionNotFound      Code = "MEDIA_SESSION_NOT_FOUND"
	CodeParticipantNotFound  Code = "MEDIA_PARTICIPANT_NOT_FOUND"
	CodeBreakoutNotFound     Code = "MEDIA_BREAKOUT_NOT_FOUND"
	CodeWaitingEntryNotFound Code = "MEDIA_WAITING_ENTRY_NOT_FOUND"
	CodeSpeakerEntryNotFound Code = "MEDIA_SPEAKER_ENTRY_NOT_FOUND"
	CodeRequestNotFound      Code = "MEDIA_REQUEST_NOT_FOUND"
	CodeNotFound             Code = "MEDIA_NOT_FOUND"
	CodeSessionEnded         Code = "MEDIA_SESSION_ENDED"
	CodeInvalidState         Code = "MEDIA_INVALID_STATE"
	CodeConflict             Code = "MEDIA_CONFLICT"
	CodeSessionFull          Code = "MEDIA_SESSION_FULL"
	CodeSessionLimitReached  Code = "MEDIA_SESSION_LIMIT_REACHED"
	CodeBudgetExhausted      Code = "MEDIA_BUDGET_EXHAUSTED"
	CodeInternal             Code = "MEDIA_INTERNAL"
)

// status maps each code to its HTTP status.
var status = map[Code]int{
	CodeInvalidRequest:       fiber.StatusBadRequest,
	CodeValidationFailed:     fiber.StatusUnprocessableEntity,
	CodeUnauthorized:         fiber.StatusUnauthorized,
	CodeForbidden:            fiber.StatusForbidden,
	CodeProjectAccessDenied:  fiber.StatusForbidden,
	CodeNotHost:              fiber.StatusForbidden,
	CodeInsufficientRank:     fiber.StatusForbidden,
	CodeParticipantMismatch:  fiber.StatusForbidden,
	CodeDisabled:             fiber.StatusForbidden,
	CodeModerationDisabled:   fiber.StatusForbidden,
	CodeGuestsNotAllowed:     fiber.StatusForbidden,
	CodeRoomLocked:           fiber.StatusForbidden,
	CodeKicked:               fiber.StatusForbidden,
	CodeBanned:               fiber.StatusForbidden,
	CodePublishNotAllowed:    fiber.StatusForbidden,
	CodeWaitingRoomRequired:  fiber.StatusForbidden,
	CodeNotAdmitted:          fiber.StatusForbidden,
	CodeInvalidPassword:      fiber.StatusForbidden,
	CodeInBreakout:           fiber.StatusConflict,
	CodeSessionNotFound:      fiber.StatusNotFound,
	CodeParticipantNotFound:  fiber.StatusNotFound,
	CodeBreakoutNotFound:     fiber.StatusNotFound,
	CodeWaitingEntryNotFound: fiber.StatusNotFound,
	CodeSpeakerEntryNotFound: fiber.StatusNotFound,
	CodeRequestNotFound:      fiber.StatusNotFound,
	CodeNotFound:             fiber.StatusNotFound,
	CodeSessionEnded:         fiber.StatusConflict,
	CodeInvalidState:         fiber.StatusConflict,
	CodeConflict:             fiber.StatusConflict,
	CodeSessionFull:          fiber.StatusConflict,
	CodeBudgetExhausted:      fiber.StatusPaymentRequired,
	CodeSessionLimitReached:  fiber.StatusConflict,
	CodeInternal:             fiber.StatusInternalServerError,
}

// HTTPStatus returns the HTTP status for a code (500 for unknown codes).
func (c Code) HTTPStatus() int {
	if s, ok := status[c]; ok {
		return s
	}
	return fiber.StatusInternalServerError
}

// Error is a Media domain error: a stable code plus a client-safe message.
// Cause (optional) is logged but never serialized.
type Error struct {
	Code    Code
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return string(e.Code) + ": " + e.Message + ": " + e.Cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

// Unwrap exposes the cause to errors.Is/As.
func (e *Error) Unwrap() error { return e.Cause }

// New constructs a domain error.
func New(code Code, message string) *Error { return &Error{Code: code, Message: message} }

// Wrap constructs an internal error carrying a cause. The cause is logged,
// never returned to clients.
func Wrap(cause error, message string) *Error {
	return &Error{Code: CodeInternal, Message: message, Cause: cause}
}

// Sentinel-style constructors for the most common domain errors.
var (
	ErrSessionNotFound     = New(CodeSessionNotFound, "session not found")
	ErrParticipantNotFound = New(CodeParticipantNotFound, "participant not found")
	ErrBreakoutNotFound    = New(CodeBreakoutNotFound, "breakout room not found")
	ErrWaitingNotFound     = New(CodeWaitingEntryNotFound, "waiting room entry not found")
	ErrSpeakerNotFound     = New(CodeSpeakerEntryNotFound, "speaker queue entry not found")
	ErrSessionEnded        = New(CodeSessionEnded, "session has ended")
)

// CodeOf returns the Media code of err (CodeInternal for non-Media errors).
func CodeOf(err error) Code {
	var me *Error
	if stderrors.As(err, &me) {
		return me.Code
	}
	return CodeInternal
}

// PublicMessage returns the client-safe message of err: the domain message
// for 4xx codes, a generic message for internal errors (causes never leak).
func PublicMessage(err error) string {
	var me *Error
	if !stderrors.As(err, &me) || me.Code.HTTPStatus() >= 500 {
		return "internal server error"
	}
	return me.Message
}

// Is reports whether err carries the given code.
func Is(err error, code Code) bool { return err != nil && CodeOf(err) == code }

// Respond writes err as a Media error response. Internal errors are logged
// with their cause and returned with a generic message only.
func Respond(c *fiber.Ctx, err error) error {
	var me *Error
	if !stderrors.As(err, &me) {
		me = Wrap(err, "internal error")
	}
	st := me.Code.HTTPStatus()
	msg := me.Message
	if st >= 500 {
		slog.Error("media: internal error",
			"method", c.Method(), "path", c.Path(), "code", me.Code, "error", err)
		msg = "internal server error"
	}
	return response.CodedError(c, st, string(me.Code), msg)
}

// Fail writes a Media error response for an explicit code and message.
func Fail(c *fiber.Ctx, code Code, message string) error {
	return Respond(c, New(code, message))
}
