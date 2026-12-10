package grpc

import (
	v1 "github.com/DmitryVesenniy/proglog/gen/log/v1"
	"google.golang.org/grpc"
)

const grpcPort = 50051

func NewGRPCServer(config *Config, opts ...grpc.ServerOption) (*grpc.Server, error) {
	gsrv := grpc.NewServer(opts...)
	srv, err := newgrpcServer(config)
	if err != nil {
		return nil, err
	}

	v1.RegisterLogServiceServer(gsrv, srv)
	return gsrv, nil
}
