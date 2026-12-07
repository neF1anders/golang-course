package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"

	"repo-stat/platform/grpcerr"
	pb "repo-stat/proto/subscribe"
	"repo-stat/subscribe/internal/domain"
	"repo-stat/subscribe/internal/usecase"
)

var errorRules = []grpcerr.Rule{
	{Err: domain.ErrInvalidSlug, Code: codes.InvalidArgument},
	{Err: domain.ErrSubscriptionExists, Code: codes.AlreadyExists},
	{Err: domain.ErrSubscriptionNotFound, Code: codes.NotFound},
	{Err: domain.ErrRepositoryNotFound, Code: codes.NotFound},
	{Err: domain.ErrGitHubRateLimited, Code: codes.ResourceExhausted},
	{Err: domain.ErrGitHubUnavailable, Code: codes.Unavailable},
}

type SubscribeServer struct {
	pb.UnimplementedSubscribeServer
	log           *slog.Logger
	subscriptions *usecase.Subscriptions
}

func NewSubscribeServer(log *slog.Logger, subscriptions *usecase.Subscriptions) *SubscribeServer {
	return &SubscribeServer{log: log, subscriptions: subscriptions}
}

func (s *SubscribeServer) Subinfo(ctx context.Context, _ *pb.Empty) (*pb.InfoReply, error) {
	slugs, err := s.subscriptions.List(ctx)
	if err != nil {
		return nil, s.toStatus("list subscriptions", err)
	}
	data := make([]*pb.Data, 0, len(slugs))
	for _, slug := range slugs {
		data = append(data, &pb.Data{Owner: slug.Owner, Repo: slug.Repo})
	}
	return &pb.InfoReply{Subscriptions: data}, nil
}

func (s *SubscribeServer) Subscribe(ctx context.Context, req *pb.Data) (*pb.SubReply, error) {
	if err := s.subscriptions.Subscribe(ctx, toSlug(req)); err != nil {
		return nil, s.toStatus("subscribe", err)
	}
	return &pb.SubReply{Reply: "OK"}, nil
}

func (s *SubscribeServer) Unsubscribe(ctx context.Context, req *pb.Data) (*pb.SubReply, error) {
	if err := s.subscriptions.Unsubscribe(ctx, toSlug(req)); err != nil {
		return nil, s.toStatus("unsubscribe", err)
	}
	return &pb.SubReply{Reply: "OK"}, nil
}

func (s *SubscribeServer) toStatus(operation string, err error) error {
	st := grpcerr.ToStatus(err, errorRules...)
	grpcerr.LogFailure(s.log, operation, err, st)
	return st
}

func toSlug(req *pb.Data) domain.Slug {
	return domain.Slug{Owner: req.GetOwner(), Repo: req.GetRepo()}
}
