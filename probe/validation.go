package probe

import "errors"

var ErrInvalid = errors.New("invalid circuitprobe value")

func Validate(e CircuitProbe) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
