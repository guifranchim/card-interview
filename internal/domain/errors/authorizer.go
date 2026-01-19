package errors

import "fmt"

const (
	ErrTimestampNotValid    string = "timestamp not valid"
	ErrTimestampOnTheFuture string = "timestamp on the future"
	ErrInvalidPayload       string = "invalid payload"
)

type ErrorReturn struct {
	Status  string
	Warning string
}

func (e ErrorReturn) Error() string {
	if e.Warning == "" {
		return e.Status
	}
	return fmt.Sprintf("%s: %s", e.Status, e.Warning)
}

func New(status, warning string) error {
	return ErrorReturn{Status: status, Warning: warning}
}
