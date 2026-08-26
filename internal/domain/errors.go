package domain

import "fmt"

type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func NewError(code, message string, details map[string]any) *Error {
	return &Error{Code: code, Message: message, Details: details}
}

var (
	ErrNotFound = NewError("not_found", "未找到指定批次", nil)
	ErrSealed   = NewError("batch_sealed", "批次已经封存，禁止修改", nil)
)

func RevisionConflict(expected, actual int64) *Error {
	return NewError("revision_conflict", "expected_revision 与当前修订号不符", map[string]any{
		"expected_revision": expected,
		"current_revision":  actual,
	})
}

func Invalid(field, message string) *Error {
	return NewError("validation_error", message, map[string]any{"field": field})
}

func Conflict(code, message string) *Error {
	return NewError(code, message, nil)
}
