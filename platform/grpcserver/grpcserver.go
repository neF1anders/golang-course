package grpcserver

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

const shutdownTimeout = 10 * time.Second

type Config struct {
	Address string `yaml:"address" env:"LISTEN_ADDRESS" env-default:"localhost:8081"`
}

type Server struct {
	srv *grpc.Server
	lis net.Listener
}

func New(address string, opts ...grpc.ServerOption) (*Server, error) {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", address, err)
	}
	srv := grpc.NewServer(opts...)
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return &Server{srv: srv, lis: lis}, nil
}

func (s *Server) GRPC() *grpc.Server {
	return s.srv
}

func (s *Server) Run(ctx context.Context) error {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		s.shutdown()
	}()
	if err := s.srv.Serve(s.lis); err != nil {
		return fmt.Errorf("serve grpc: %w", err)
	}
	<-stopped
	return nil
}

func (s *Server) shutdown() {
	done := make(chan struct{})
	go func() {
		s.srv.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(shutdownTimeout):
		s.srv.Stop()
	}
}
