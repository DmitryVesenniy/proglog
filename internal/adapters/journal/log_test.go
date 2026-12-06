package journal_test

import (
	"testing"

	v1 "github.com/DmitryVesenniy/proglog/gen/log/v1"
	"github.com/DmitryVesenniy/proglog/internal/adapters/journal"
	"github.com/DmitryVesenniy/proglog/internal/domain"
	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
	"github.com/DmitryVesenniy/proglog/internal/infrastructure/storage/filelog"
	"github.com/DmitryVesenniy/proglog/internal/infrastructure/storage/memorylog"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestLogPreservesProtobufRecords(t *testing.T) {
	dir := t.TempDir()
	var config filelog.Config
	config.Segment.InitialOffset = 100
	storage, err := filelog.NewLog(dir, config)
	require.NoError(t, err)
	legacy := &v1.Record{Offset: 100, Value: []byte("old")}
	_, err = storage.Append(func(uint64) ([]byte, error) { return proto.Marshal(legacy) })
	require.NoError(t, err)
	require.NoError(t, storage.Close())

	storage, err = filelog.NewLog(dir, config)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, storage.Close()) })
	log := journal.New(storage)
	record, err := log.Read(100)
	require.NoError(t, err)
	require.Equal(t, entities.Record{Offset: 100, Value: legacy.Value}, record)

	offset, err := log.Append(entities.Record{Offset: 500, Value: []byte("new")})
	require.NoError(t, err)
	require.Equal(t, uint64(101), offset)
	payload, err := storage.Read(offset)
	require.NoError(t, err)
	var stored v1.Record
	require.NoError(t, proto.Unmarshal(payload, &stored))
	require.Equal(t, offset, stored.Offset)
	require.Equal(t, []byte("new"), stored.Value)

	_, err = log.Read(102)
	require.ErrorIs(t, err, domain.ErrOffsetNotFound)
}

func TestLogWithMemoryStorage(t *testing.T) {
	log := journal.New(memorylog.NewLog())
	value := []byte("record")
	offset, err := log.Append(entities.Record{Value: value})
	require.NoError(t, err)
	require.Equal(t, uint64(0), offset)

	record, err := log.Read(offset)
	require.NoError(t, err)
	require.Equal(t, entities.Record{Value: value, Offset: offset}, record)

	_, err = log.Read(offset + 1)
	require.ErrorIs(t, err, domain.ErrOffsetNotFound)
}
