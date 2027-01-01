package replicator

import (
	"context"
	"io"
	"sync"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	api "github.com/DmitryVesenniy/proglog/gen/log/v1"
)

type Replicator struct {
	DialOptions []grpc.DialOption
	LocalServer api.LogServiceClient

	logger *zap.Logger

	mu      sync.Mutex
	servers map[string]*replicationTask
	closed  bool
}

type replicationTask struct {
	cancel context.CancelFunc
}

func (r *Replicator) Join(name, addr string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.init()

	if r.closed {
		return nil
	}

	if _, ok := r.servers[name]; ok {
		// already replicating so skip
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())

	job := &replicationTask{cancel: cancel}
	r.servers[name] = job

	go func() {
		defer cancel()
		defer func() {
			r.mu.Lock()
			defer r.mu.Unlock()

			if r.servers[name] == job {
				delete(r.servers, name)
			}
		}()

		r.replicate(ctx, addr)
	}()

	return nil
}

func (r *Replicator) init() {
	if r.logger == nil {
		r.logger = zap.L().Named("replicator")
	}

	if r.servers == nil {
		r.servers = make(map[string]*replicationTask)
	}
}

func (r *Replicator) logError(err error, msg, addr string) {
	r.logger.Error(
		msg,
		zap.String("addr", addr),
		zap.Error(err),
	)
}

func (r *Replicator) replicate(ctx context.Context, addr string) {
	cc, err := grpc.NewClient(addr, r.DialOptions...)
	if err != nil {
		r.logError(err, "failed to dial", addr)
		return
	}
	defer cc.Close()

	client := api.NewLogServiceClient(cc)

	stream, err := client.ConsumeStream(ctx,
		&api.ConsumeStreamRequest{
			Offset: 0,
		},
	)
	if err != nil {
		if ctx.Err() == nil {
			r.logError(err, "failed to consume stream", addr)
		}
		return
	}

	for {
		recv, err := stream.Recv()
		if err != nil {
			if ctx.Err() == nil && err != io.EOF {
				r.logError(err, "failed to receive", addr)
			}
			return
		}

		_, err = r.LocalServer.Produce(ctx,
			&api.ProduceRequest{
				Record: recv.Record,
			},
		)
		if err != nil {
			if ctx.Err() == nil {
				r.logError(err, "failed to produce", addr)
			}
			return
		}
	}
}

func (r *Replicator) Leave(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.init()

	if task, ok := r.servers[name]; ok {
		task.cancel()
		delete(r.servers, name)
	}

	return nil
}

func (r *Replicator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.init()

	if r.closed {
		return nil
	}

	r.closed = true

	for name, task := range r.servers {
		task.cancel()
		delete(r.servers, name)
	}

	return nil
}
