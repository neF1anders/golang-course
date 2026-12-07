package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"

	"repo-stat/platform/grpcerr"
	"repo-stat/processor/internal/domain"
	"repo-stat/processor/internal/usecase"
	pb "repo-stat/proto/processor"
)

var errorRules = []grpcerr.Rule{
	{Err: domain.ErrCollectorUnavailable, Code: codes.Unavailable},
}

type ProcessorServer struct {
	pb.UnimplementedProcessorServer
	log   *slog.Logger
	stats *usecase.Stats
}

func NewProcessorServer(log *slog.Logger, stats *usecase.Stats) *ProcessorServer {
	return &ProcessorServer{log: log, stats: stats}
}

func (s *ProcessorServer) GetSubInfo(ctx context.Context, _ *pb.Empty) (*pb.Repos, error) {
	repos, err := s.stats.List(ctx)
	if err != nil {
		st := grpcerr.ToStatus(err, errorRules...)
		grpcerr.LogFailure(s.log, "list repositories", err, st)
		return nil, st
	}
	reply := &pb.Repos{Subscriptions: make([]*pb.Repo, 0, len(repos))}
	for _, repo := range repos {
		reply.Subscriptions = append(reply.Subscriptions, &pb.Repo{
			Name:        repo.Name,
			Description: repo.Description,
			Stars:       int32(repo.Stars),
			Forks:       int32(repo.Forks),
			Date:        timestamppb.New(repo.CreatedAt),
		})
	}
	return reply, nil
}

func (s *ProcessorServer) Ping(context.Context, *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{Reply: "pong"}, nil
}
