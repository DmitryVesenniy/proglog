package journal

import (
	"errors"

	v1 "github.com/DmitryVesenniy/proglog/gen/log/v1"
	"github.com/DmitryVesenniy/proglog/internal/domain"
	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
	"google.golang.org/protobuf/proto"
)

type Storage interface {
	// Append encodes the record with its assigned offset and stores the bytes.
	Append(encode func(offset uint64) ([]byte, error)) (uint64, error)
	// Read returns entities.ErrOffsetNotFound (possibly wrapped) for a missing offset.
	Read(offset uint64) ([]byte, error)
	// Remove deleting all files and dir
	Remove() error

	Close() error
}

type Log struct {
	storage Storage
}

func New(storage Storage) *Log {
	return &Log{storage: storage}
}

func (l *Log) Append(record entities.Record) (uint64, error) {
	return l.storage.Append(func(offset uint64) ([]byte, error) {
		return proto.Marshal(&v1.Record{Value: record.Value, Offset: offset})
	})
}

func (l *Log) Read(offset uint64) (entities.Record, error) {
	payload, err := l.storage.Read(offset)
	if errors.Is(err, domain.ErrOffsetNotFound) {
		return entities.Record{}, domain.ErrOffsetNotFound
	}
	if err != nil {
		return entities.Record{}, err
	}

	var record v1.Record
	if err := proto.Unmarshal(payload, &record); err != nil {
		return entities.Record{}, err
	}
	return entities.Record{Value: record.Value, Offset: record.Offset}, nil
}

func (l *Log) Remove() error {
	return l.storage.Remove()
}

func (l *Log) Close() error {
	return l.storage.Close()
}
