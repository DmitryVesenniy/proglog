package domain

import (
	"errors"
	"fmt"
)

var ErrOffsetNotFound = errors.New("offset not found")

type ErrOffsetOutOfRange struct {
	Offset uint64
}

func (e ErrOffsetOutOfRange) Error() string {
	return fmt.Sprintf("offset out of range: %d", e.Offset)
}
