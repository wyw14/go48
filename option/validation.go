package option

import "errors"

var ErrInvalid = errors.New("invalid configmerge value")

func Validate(e ConfigEntry) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
