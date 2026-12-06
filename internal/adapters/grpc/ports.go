package grpc

import "github.com/DmitryVesenniy/proglog/internal/domain/entities"

type CommitLog interface {
	Append(entities.Record) (uint64, error)
	Read(uint64) (entities.Record, error)
}
