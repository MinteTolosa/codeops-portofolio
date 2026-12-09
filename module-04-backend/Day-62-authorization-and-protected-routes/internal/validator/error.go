package validator

import "fmt"

type Error struct {
	Fields map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf(
		"validation failed on %d field(s)",
		len(e.Fields),
	)
}
