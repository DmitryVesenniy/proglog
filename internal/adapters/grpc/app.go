package grpc

import (
	"context"
	"errors"

	api "github.com/DmitryVesenniy/proglog/gen/log/v1"
	"github.com/DmitryVesenniy/proglog/internal/domain"
	"github.com/DmitryVesenniy/proglog/internal/domain/entities"
)

var _ api.LogServiceServer = (*grpcServer)(nil)

type grpcServer struct {
	api.LogServiceServer
	*Config
}

func newgrpcServer(config *Config) (srv *grpcServer, err error) {
	srv = &grpcServer{
		Config: config,
	}
	return srv, nil
}

func (s *grpcServer) Produce(ctx context.Context, req *api.ProduceRequest) (*api.ProduceResponse, error) {
	if err := s.Authorizer.Authorize(
		subjectFromContext(ctx),
		objectWildcard,
		produceAction,
	); err != nil {
		return nil, err
	}

	offset, err := s.CommitLog.Append(entities.Record{Value: req.Record.Value, Offset: req.Record.Offset})
	if err != nil {
		return nil, err
	}
	return &api.ProduceResponse{Offset: offset}, nil
}

func (s *grpcServer) Consume(ctx context.Context, req *api.ConsumeRequest) (*api.ConsumeResponse, error) {
	if err := s.Authorizer.Authorize(
		subjectFromContext(ctx),
		objectWildcard,
		consumeAction,
	); err != nil {
		return nil, err
	}

	record, err := s.CommitLog.Read(req.Offset)
	if err != nil {
		var errOffsetOutOfRange domain.ErrOffsetOutOfRange
		if errors.As(err, &errOffsetOutOfRange) {
			return nil, ErrOffsetOutOfRange{Offset: errOffsetOutOfRange.Offset}
		}
		return nil, err
	}

	return &api.ConsumeResponse{Record: &api.Record{
		Value:  record.Value,
		Offset: record.Offset,
	}}, nil
}

func (s *grpcServer) ProduceStream(
	stream api.LogService_ProduceStreamServer,
) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			return err
		}

		res, err := s.Produce(stream.Context(), &api.ProduceRequest{Record: req.Record})
		if err != nil {
			return err
		}
		if err = stream.Send(res); err != nil {
			return err
		}
	}
}

// ConsumeStream(*ConsumeStreamRequest, grpc.ServerStreamingServer[ConsumeResponse]) error
func (s *grpcServer) ConsumeStream(
	req *api.ConsumeStreamRequest,
	stream api.LogService_ConsumeStreamServer,
) error {
	for {
		select {
		case <-stream.Context().Done():
			return nil
		default:
			res, err := s.Consume(stream.Context(), &api.ConsumeRequest{Offset: req.Offset})
			switch err.(type) {
			case nil:
			case ErrOffsetOutOfRange:
				continue
			default:
				return err
			}
			if err = stream.Send(res); err != nil {
				return err
			}
			req.Offset++
		}
	}
}
