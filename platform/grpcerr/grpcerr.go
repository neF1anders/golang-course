package grpcerr

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Rule struct {
	Err  error
	Code codes.Code
}

func ToStatus(err error, rules ...Rule) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	}
	for _, rule := range rules {
		if errors.Is(err, rule.Err) {
			return status.Error(rule.Code, rule.Err.Error())
		}
	}
	return status.Error(codes.Internal, "internal error")
}

func FromStatus(err error, mapping map[codes.Code]error, fallback error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%w: %w", fallback, err)
	}
	switch st.Code() {
	case codes.Canceled:
		return fmt.Errorf("%w: %s", context.Canceled, st.Message())
	case codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", context.DeadlineExceeded, st.Message())
	}
	if target, ok := mapping[st.Code()]; ok {
		return fmt.Errorf("%w: %s", target, st.Message())
	}
	return fmt.Errorf("%w: %s", fallback, st.Message())
}

func LogFailure(log *slog.Logger, operation string, err, st error) {
	if status.Code(st) == codes.Internal {
		log.Error(operation+" failed", "error", err)
		return
	}
	log.Debug(operation+" failed", "error", err)
}
