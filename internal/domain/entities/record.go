package entities

import "errors"

var ErrOffsetNotFound = errors.New("offset not found")

type Record struct {
	Value  []byte
	Offset uint64
}
