package memorylog

import (
	"bytes"
	"sync"

	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
)

type Log struct {
	mu      sync.Mutex
	records [][]byte
}

func NewLog() *Log {
	return &Log{}
}

func (c *Log) Append(encode func(offset uint64) ([]byte, error)) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	offset := uint64(len(c.records))
	payload, err := encode(offset)
	if err != nil {
		return 0, err
	}
	c.records = append(c.records, bytes.Clone(payload))
	return offset, nil
}

func (c *Log) Read(offset uint64) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if offset >= uint64(len(c.records)) {
		return nil, entities.ErrOffsetNotFound
	}
	return bytes.Clone(c.records[offset]), nil
}
